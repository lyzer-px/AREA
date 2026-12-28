package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// WorkflowRepository is WORKFLOWS. Each query names the user: another user's workflow is not found (RG19).
type WorkflowRepository interface {
	Create(ctx context.Context, w *models.Workflow) error
	Update(ctx context.Context, w *models.Workflow) error
	ByID(ctx context.Context, userID, id uuid.UUID) (*models.Workflow, error)
	ByUser(ctx context.Context, userID uuid.UUID) ([]models.Workflow, error)
	UsingService(ctx context.Context, userID uuid.UUID, serviceID string) ([]models.Workflow, error)
	SetEnabled(ctx context.Context, userID, id uuid.UUID, enabled bool, now time.Time) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

// Arming starts and stops watching for a workflow's trigger: triggers.Triggers (3.5, Enabling a workflow). Arm
// gives the state to store; Disarm drops it, joining a transaction carried in ctx. RunNow starts a run by hand
// and answers its id (UC-W11).
type Arming interface {
	Arm(ctx context.Context, w *Workflow) (*models.TriggerState, error)
	Disarm(ctx context.Context, w *Workflow) error
	RunNow(ctx context.Context, w *Workflow) (uuid.UUID, error)
}

// TriggerStates stores a trigger's state, in the same transaction as the workflow.
type TriggerStates interface {
	Save(ctx context.Context, s *models.TriggerState) error
}

// Workflow is a stored workflow, its document and lists read.
type Workflow struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	Definition graph.Graph
	Status     string
	Enabled    bool
	Missing    []graph.Issue // never nil
	Errors     []graph.Issue // never nil
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// readWorkflow reads a row's JSON columns.
func readWorkflow(m *models.Workflow) (*Workflow, error) {
	w := &Workflow{ID: m.ID, UserID: m.UserID, Name: m.Name, Status: m.Status, Enabled: m.Enabled,
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
	for _, col := range []struct {
		raw  json.RawMessage
		into any
	}{{m.Definition, &w.Definition}, {m.Missing, &w.Missing}, {m.Errors, &w.Errors}} {
		if err := json.Unmarshal(col.raw, col.into); err != nil {
			return nil, fmt.Errorf("workflow %s: %w", m.ID, err)
		}
	}
	return w, nil
}

// row writes w as a row.
func (w *Workflow) row() (*models.Workflow, error) {
	m := &models.Workflow{ID: w.ID, UserID: w.UserID, Name: w.Name, Status: w.Status, Enabled: w.Enabled,
		CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt}
	var err error
	if m.Definition, err = json.Marshal(w.Definition); err != nil {
		return nil, err
	}
	if m.Missing, err = json.Marshal(w.Missing); err != nil {
		return nil, err
	}
	m.Errors, err = json.Marshal(w.Errors)
	return m, err
}

// Workflows creates, reads, saves, enables and deletes a user's workflows (UC-W1, W3 to W7).
type Workflows struct {
	repo     WorkflowRepository
	checker  *Checker
	runnable *Runnable
	tx       Transactor
	states   TriggerStates
	triggers Arming
	now      func() time.Time
}

// NewWorkflows returns the workflow use cases.
func NewWorkflows(repo WorkflowRepository, checker *Checker, runnable *Runnable, tx Transactor, states TriggerStates,
	triggers Arming) *Workflows {
	return &Workflows{repo: repo, checker: checker, runnable: runnable, tx: tx, states: states, triggers: triggers,
		now: time.Now}
}

// Create checks g and stores it as a new workflow, disabled, whatever its status (UC-W3).
func (u *Workflows) Create(ctx context.Context, userID uuid.UUID, g *graph.Graph) (*Workflow, error) {
	now := u.now()
	w := &Workflow{ID: uuid.New(), UserID: userID, CreatedAt: now}
	if err := u.apply(ctx, w, g, now); err != nil {
		return nil, err
	}
	m, err := w.row()
	if err != nil {
		return nil, err
	}
	return w, u.repo.Create(ctx, m)
}

// Save replaces the user's workflow id with g. A workflow that is no longer complete is switched off and disarmed
// (RG21, 4b); an enabled one whose trigger changed is armed again, its new state replacing the old one in the
// same transaction (RG24).
func (u *Workflows) Save(ctx context.Context, userID, id uuid.UUID, g *graph.Graph) (*Workflow, error) {
	w, err := u.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	wasEnabled, oldTrigger := w.Enabled, triggerOf(&w.Definition)
	if err := u.apply(ctx, w, g, u.now()); err != nil {
		return nil, err
	}
	m, err := w.row()
	if err != nil {
		return nil, err
	}
	var state *models.TriggerState
	if w.Enabled && !reflect.DeepEqual(oldTrigger, triggerOf(&w.Definition)) {
		if state, err = u.triggers.Arm(ctx, w); err != nil {
			return nil, err
		}
	}
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.repo.Update(ctx, m); err != nil {
			return notFound(err)
		}
		if state != nil {
			return u.states.Save(ctx, state)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if wasEnabled && !w.Enabled {
		return w, u.triggers.Disarm(ctx, w)
	}
	return w, nil
}

// triggerOf is a copy of g's trigger node, to tell whether a save changed it.
func triggerOf(g *graph.Graph) graph.Node {
	if t := g.Trigger(); t != nil {
		return *t
	}
	return graph.Node{}
}

// Enable switches the user's workflow id on, and arms its trigger: it watches from now (UC-W6). Refusals: NotFound,
// Invalid workflow_not_complete with the missing items and errors (2a), service_disabled or service_revoked (2b).
// An enabled workflow is answered unchanged.
func (u *Workflows) Enable(ctx context.Context, userID, id uuid.UUID) (*Workflow, error) {
	w, err := u.Get(ctx, userID, id)
	if err != nil || w.Enabled {
		return w, err
	}
	if w.Status != models.WorkflowComplete {
		return nil, Invalid("workflow_not_complete", issueFields(&w.Definition, w.Missing, w.Errors)...)
	}
	if err := u.runnable.Usable(ctx, userID, &w.Definition); err != nil {
		return nil, err
	}
	state, err := u.triggers.Arm(ctx, w)
	if err != nil {
		return nil, err
	}
	now := u.now()
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.repo.SetEnabled(ctx, userID, id, true, now); err != nil {
			return notFound(err)
		}
		return u.states.Save(ctx, state)
	})
	if err != nil {
		return nil, errors.Join(err, u.triggers.Disarm(context.WithoutCancel(ctx), w))
	}
	w.Enabled, w.UpdatedAt = true, now
	return w, nil
}

// Run starts a run of the user's workflow id now, on or off, and answers the run's id (UC-W11). Refused, as an
// enable is, unless it is complete and its services usable; and while a run of it is queued or running.
func (u *Workflows) Run(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	w, err := u.Get(ctx, userID, id)
	if err != nil {
		return uuid.Nil, err
	}
	if w.Status != models.WorkflowComplete {
		return uuid.Nil, Invalid("workflow_not_complete", issueFields(&w.Definition, w.Missing, w.Errors)...)
	}
	if err := u.runnable.Usable(ctx, userID, &w.Definition); err != nil {
		return uuid.Nil, err
	}
	return u.triggers.RunNow(ctx, w)
}

// Disable switches the user's workflow id off and disarms it (UC-W6, 1a). A run in progress finishes. A disabled
// workflow is answered unchanged.
func (u *Workflows) Disable(ctx context.Context, userID, id uuid.UUID) (*Workflow, error) {
	w, err := u.Get(ctx, userID, id)
	if err != nil || !w.Enabled {
		return w, err
	}
	now := u.now()
	if err := u.repo.SetEnabled(ctx, userID, id, false, now); err != nil {
		return nil, notFound(err)
	}
	w.Enabled, w.UpdatedAt = false, now
	return w, u.triggers.Disarm(ctx, w)
}

// issueFields turns a workflow's missing items and errors into the fields of a refusal (3.6, Errors).
func issueFields(g *graph.Graph, lists ...[]graph.Issue) []FieldError {
	var fields []FieldError
	for _, list := range lists {
		for _, is := range list {
			f := FieldError{Message: is.Error}
			switch {
			case is.Service != "":
				f.Location, f.Message = "services."+is.Service, is.Reason
			case is.Node != "":
				f.Location = "nodes[" + strconv.Itoa(slices.IndexFunc(g.Nodes, func(n graph.Node) bool { return n.ID == is.Node })) + "]"
				if is.Field != "" {
					f.Location += ".fields." + is.Field
				}
			}
			if f.Message == "" {
				f.Message = "required"
			}
			fields = append(fields, f)
		}
	}
	return fields
}

// apply sets w's definition and what the checks find.
func (u *Workflows) apply(ctx context.Context, w *Workflow, g *graph.Graph, now time.Time) error {
	if err := g.Readable(); err != nil {
		return Invalid("invalid_input") // the API's schema refuses it first
	}
	r, err := u.checker.Check(ctx, w.UserID, g)
	if err != nil {
		return err
	}
	w.Name, w.Definition, w.Status, w.Missing, w.Errors, w.UpdatedAt = g.Name, *g, r.Status, r.Missing, r.Errors, now
	w.Enabled = w.Enabled && r.Status == models.WorkflowComplete
	return nil
}

// Get finds the user's workflow id.
func (u *Workflows) Get(ctx context.Context, userID, id uuid.UUID) (*Workflow, error) {
	m, err := u.repo.ByID(ctx, userID, id)
	if err != nil {
		return nil, notFound(err)
	}
	return readWorkflow(m)
}

// List gives the user's workflows, oldest first (UC-W5).
func (u *Workflows) List(ctx context.Context, userID uuid.UUID) ([]Workflow, error) {
	ms, err := u.repo.ByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	ws := make([]Workflow, 0, len(ms))
	for i := range ms {
		w, err := readWorkflow(&ms[i])
		if err != nil {
			return nil, err
		}
		ws = append(ws, *w)
	}
	return ws, nil
}

// Delete disarms and removes the user's workflow id (UC-W7). Its run records stay (RG26).
func (u *Workflows) Delete(ctx context.Context, userID, id uuid.UUID) error {
	w, err := u.Get(ctx, userID, id)
	if err != nil {
		return err
	}
	if err := u.triggers.Disarm(ctx, w); err != nil {
		return err
	}
	return notFound(u.repo.Delete(ctx, userID, id))
}

// notFound turns ErrNotFound into the 404 of the API.
func notFound(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return NotFound()
	}
	return err
}
