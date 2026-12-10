package triggers

import (
	"context"
	"time"

	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/models"
)

// ClockTick is how often the scheduler fires the due time blocks (3.5). A due time more than one tick late was
// missed while the server was down: it is skipped, not caught up.
const ClockTick = 15 * time.Second

// batch bounds the time blocks one tick handles; a backlog takes several ticks.
const batch = 100

// FireClocks fires the time blocks due at now, oldest first: each starts a run if its workflow may run (RG22), then
// moves to its next due time. An error is logged with the workflow, and that block is tried again next tick.
func (t *Triggers) FireClocks(ctx context.Context, now time.Time) error {
	due, err := t.states.Due(ctx, now, batch)
	if err != nil {
		return err
	}
	for i := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := t.fire(ctx, &due[i], now); err != nil {
			t.log.ErrorContext(ctx, "firing a time block failed", "workflow_id", due[i].WorkflowID, "err", err)
		}
	}
	return nil
}

func (t *Triggers) fire(ctx context.Context, st *models.TriggerState, now time.Time) error {
	w, runnable, err := t.runnable.Workflow(ctx, st.WorkflowID)
	if err != nil || w == nil { // nil: deleted meanwhile, and its state with it
		return err
	}
	iv, err := interval(w)
	if err != nil {
		return err
	}
	anchor, err := time.Parse(time.RFC3339, *st.Cursor)
	if err != nil {
		return err
	}
	at := *st.NextCheckAt
	if runnable && now.Sub(at) <= ClockTick {
		ev := engine.Event{TriggeredBy: "Due at " + at.In(iv.Zone).Format("2006-01-02 15:04 MST"), Values: iv.Publishes(at)}
		// The due time is the event's id: a restart in the middle cannot fire the same block twice (3.5).
		if err := t.deliver(ctx, w, "timeblock:"+w.ID.String()+":"+at.UTC().Format(time.RFC3339), ev); err != nil {
			return err
		}
	}
	return t.states.SetNext(ctx, w.ID, iv.Next(anchor, now), now)
}
