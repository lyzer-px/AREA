package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
)

// oneRow is a WorkflowRepository with one workflow, of one user.
type oneRow struct{ m *models.Workflow }

func (r oneRow) ByID(_ context.Context, userID, id uuid.UUID) (*models.Workflow, error) {
	if r.m.UserID != userID || r.m.ID != id {
		return nil, repositories.ErrNotFound
	}
	return r.m, nil
}
func (oneRow) Create(context.Context, *models.Workflow) error                          { return nil }
func (oneRow) Update(context.Context, *models.Workflow) error                          { return nil }
func (oneRow) ByUser(context.Context, uuid.UUID) ([]models.Workflow, error)            { return nil, nil }
func (oneRow) Delete(context.Context, uuid.UUID, uuid.UUID) error                      { return nil }
func (oneRow) SetEnabled(context.Context, uuid.UUID, uuid.UUID, bool, time.Time) error { return nil }
func (oneRow) UsingService(context.Context, uuid.UUID, string) ([]models.Workflow, error) {
	return nil, nil
}

// runCounter is an Arming that counts the runs started by hand, or refuses them with err.
type runCounter struct {
	runs int
	err  error
}

func (*runCounter) Arm(context.Context, *Workflow) (*models.TriggerState, error) { return nil, nil }
func (*runCounter) Disarm(context.Context, *Workflow) error                      { return nil }
func (r *runCounter) RunNow(context.Context, *Workflow) (uuid.UUID, error) {
	if r.err != nil {
		return uuid.Nil, r.err
	}
	r.runs++
	return uuid.New(), nil
}

// UC-W11: a complete workflow with usable services runs by hand, on or off; anything else is refused before a run.
func TestRunByHand(t *testing.T) {
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New("id", "secret", discord.BaseURL))
	if err != nil {
		t.Fatal(err)
	}
	def, _ := json.Marshal(graph.Graph{Version: 1, Name: "w", Nodes: []graph.Node{
		{ID: "clock", Type: graph.TypeTrigger, Service: "timeblock", Action: "every"},
		{ID: "ping", Type: graph.TypeReaction, Service: "discord", Reaction: "send_message"},
	}})
	on := fakeStates{"timeblock": {ID: "timeblock", Enabled: true}, "discord": {ID: "discord", Enabled: true}}
	connected := fakeSubs{"discord": {ServiceID: "discord", Status: models.SubscriptionActive}}
	owner := uuid.New()
	for _, c := range []struct {
		name     string
		status   string
		states   fakeStates
		subs     fakeSubs
		user     uuid.UUID
		busy     error
		wantCode string
	}{
		{"off but complete: runs", models.WorkflowComplete, on, connected, owner, nil, ""},
		{"a draft", models.WorkflowDraft, on, connected, owner, nil, "workflow_not_complete"},
		{"Discord disabled by an admin", models.WorkflowComplete, fakeStates{"timeblock": on["timeblock"], "discord": {ID: "discord"}}, connected, owner, nil, "service_disabled"},
		{"Discord revoked", models.WorkflowComplete, on, fakeSubs{"discord": {Status: models.SubscriptionRevoked}}, owner, nil, "service_revoked"},
		{"another user's", models.WorkflowComplete, on, connected, uuid.New(), nil, "not_found"},
		{"a run in flight", models.WorkflowComplete, on, connected, owner, Conflict("run_in_progress"), "run_in_progress"},
	} {
		m := &models.Workflow{ID: uuid.New(), UserID: owner, Definition: def, Status: c.status,
			Missing: json.RawMessage("[]"), Errors: json.RawMessage("[]")}
		runs := &runCounter{err: c.busy}
		u := NewWorkflows(oneRow{m}, nil, NewRunnable(reg, c.states, c.subs, fakeUser{models.StateActive}, fakeFinder{m}), nil, nil, runs)
		id, err := u.Run(context.Background(), c.user, m.ID)
		var refused *Error
		switch {
		case c.wantCode == "" && (err != nil || id == uuid.Nil || runs.runs != 1):
			t.Errorf("%s: %v %v, %d runs", c.name, id, err, runs.runs)
		case c.wantCode != "" && (!errors.As(err, &refused) || refused.Code != c.wantCode || runs.runs != 0):
			t.Errorf("%s: %v, %d runs, want %s", c.name, err, runs.runs, c.wantCode)
		}
	}
}
