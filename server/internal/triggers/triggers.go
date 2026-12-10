// Package triggers notices that a workflow's Action happened and hands each new event to the engine (UC-X1): it
// arms and disarms the triggers of enabled workflows, and fires the time blocks that are due (3.5).
package triggers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// States is TRIGGER_STATES and PROCESSED_EVENTS.
type States interface {
	Delete(ctx context.Context, workflowID uuid.UUID) error
	Due(ctx context.Context, now time.Time, limit int) ([]models.TriggerState, error)
	SetNext(ctx context.Context, workflowID uuid.UUID, next, now time.Time) error
	Claim(ctx context.Context, workflowID uuid.UUID, eventID string, now time.Time) (bool, error)
}

// Engine runs a workflow for an event: engine.Engine.
type Engine interface {
	Submit(w *usecases.Workflow, ev engine.Event) uuid.UUID
	SubmitIdle(w *usecases.Workflow, ev engine.Event) (uuid.UUID, bool)
}

// Triggers watches the triggers of the enabled workflows.
type Triggers struct {
	states   States
	runnable *usecases.Runnable
	engine   Engine
	log      *slog.Logger
	now      func() time.Time
}

// New returns the triggers.
func New(states States, runnable *usecases.Runnable, eng Engine, log *slog.Logger) *Triggers {
	return &Triggers{states: states, runnable: runnable, engine: eng, log: log, now: time.Now}
}

// Arm gives the state that starts watching w's trigger from now (UC-W6, 3). The caller stores it with the
// workflow, in one transaction. A time block is due at its first due time after now.
func (t *Triggers) Arm(_ context.Context, w *usecases.Workflow) (*models.TriggerState, error) {
	iv, err := interval(w)
	if err != nil {
		return nil, err
	}
	now := t.now().Truncate(time.Second)
	anchor, next := now.UTC().Format(time.RFC3339), iv.Next(now, now)
	return &models.TriggerState{WorkflowID: w.ID, Cursor: &anchor, NextCheckAt: &next, UpdatedAt: now}, nil
}

// Disarm stops watching w's trigger: its state is dropped (RG24). It joins a transaction carried in ctx.
func (t *Triggers) Disarm(ctx context.Context, w *usecases.Workflow) error {
	return t.states.Delete(ctx, w.ID)
}

// RunNow starts a run of w by hand, with what its trigger publishes at this moment, and answers the run's id
// (UC-W11). It is no event: nothing is claimed (RG25). The caller has checked that w may run. Refused while a run
// of w is queued or running.
func (t *Triggers) RunNow(_ context.Context, w *usecases.Workflow) (uuid.UUID, error) {
	iv, err := interval(w)
	if err != nil {
		return uuid.Nil, err
	}
	id, ok := t.engine.SubmitIdle(w, engine.Event{TriggeredBy: "Run by hand", Values: iv.Publishes(t.now())})
	if !ok {
		return uuid.Nil, usecases.Conflict("run_in_progress")
	}
	return id, nil
}

// interval reads w's time block. Every Action of the catalogue is a time block for now: another one is an error
// until its detection is built.
func interval(w *usecases.Workflow) (timeblock.Interval, error) {
	n := w.Definition.Trigger()
	if n == nil || n.Service != "timeblock" || n.Action != "every" {
		return timeblock.Interval{}, fmt.Errorf("triggers: workflow %s: this trigger cannot be watched", w.ID)
	}
	return timeblock.Parse(catalog.Values(n.Fields))
}

// deliver claims the event for w, then submits it. A claim already made drops the event: it ran once (RG25). The
// caller has checked that w may run (RG22).
func (t *Triggers) deliver(ctx context.Context, w *usecases.Workflow, eventID string, ev engine.Event) error {
	claimed, err := t.states.Claim(ctx, w.ID, eventID, t.now())
	if err != nil || !claimed {
		return err
	}
	t.engine.Submit(w, ev)
	return nil
}
