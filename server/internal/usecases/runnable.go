package usecases

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// UserReader reads an account by id.
type UserReader interface {
	ByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

// WorkflowFinder finds a workflow whoever owns it: for triggers, never for a request.
type WorkflowFinder interface {
	Find(ctx context.Context, id uuid.UUID) (*models.Workflow, error)
}

// Runnable says whether a workflow may run (RG22). It is computed at each event, never stored: a revoked
// subscription or a disabled service pauses a workflow until it is usable again.
type Runnable struct {
	registry  *catalog.Registry
	states    ServiceStates
	subs      UserSubscriptions
	users     UserReader
	workflows WorkflowFinder
}

// NewRunnable returns the RG22 checks.
func NewRunnable(registry *catalog.Registry, states ServiceStates, subs UserSubscriptions, users UserReader,
	workflows WorkflowFinder) *Runnable {
	return &Runnable{registry: registry, states: states, subs: subs, users: users, workflows: workflows}
}

// Usable checks each service g uses: enabled by the admins, and connected with an active subscription when it has
// an account. Refusals: Invalid service_disabled, service_revoked, or workflow_not_complete for a service no longer
// connected (UC-W6, 2b).
func (r *Runnable) Usable(ctx context.Context, userID uuid.UUID, g *graph.Graph) error {
	states, err := r.states.States(ctx)
	if err != nil {
		return err
	}
	var subs map[string]models.Subscription
	seen := map[string]bool{}
	for _, n := range g.Nodes {
		if n.Service == "" || seen[n.Service] {
			continue
		}
		seen[n.Service] = true
		at := FieldError{Location: "services." + n.Service}
		if st, ok := states[n.Service]; ok && !st.Enabled {
			at.Message = "Disabled by an admin"
			return Invalid("service_disabled", at)
		}
		s, ok := r.registry.Service(n.Service)
		if !ok || s.OAuth() == nil {
			continue
		}
		if subs == nil {
			if subs, err = r.subs.ByUser(ctx, userID); err != nil {
				return err
			}
		}
		switch sub, ok := subs[n.Service]; {
		case !ok:
			at.Message = "Not connected"
			return Invalid("workflow_not_complete", at)
		case sub.Status == models.SubscriptionRevoked:
			at.Message = "Access revoked: connect it again"
			return Invalid("service_revoked", at)
		}
	}
	return nil
}

// Workflow finds the workflow id and says whether it may run now: enabled, complete, its services usable, and its
// owner's account active (RG22). A workflow deleted meanwhile may not.
func (r *Runnable) Workflow(ctx context.Context, id uuid.UUID) (*Workflow, bool, error) {
	m, err := r.workflows.Find(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	w, err := readWorkflow(m)
	if err != nil || !w.Enabled || w.Status != models.WorkflowComplete {
		return w, false, err
	}
	u, err := r.users.ByID(ctx, w.UserID)
	if err != nil {
		return w, false, err
	}
	if u.State != models.StateActive {
		return w, false, nil
	}
	var refused *Error
	if err := r.Usable(ctx, w.UserID, &w.Definition); errors.As(err, &refused) {
		return w, false, nil
	} else if err != nil {
		return w, false, err
	}
	return w, true, nil
}
