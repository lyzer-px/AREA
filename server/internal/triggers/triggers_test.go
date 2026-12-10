package triggers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// fakeStates is TRIGGER_STATES and PROCESSED_EVENTS in memory.
type fakeStates struct {
	rows   map[uuid.UUID]models.TriggerState
	claims map[string]bool
}

func (f *fakeStates) Delete(_ context.Context, id uuid.UUID) error { delete(f.rows, id); return nil }
func (f *fakeStates) Due(_ context.Context, now time.Time, _ int) ([]models.TriggerState, error) {
	var due []models.TriggerState
	for _, s := range f.rows {
		if !s.NextCheckAt.After(now) {
			due = append(due, s)
		}
	}
	return due, nil
}
func (f *fakeStates) SetNext(_ context.Context, id uuid.UUID, next, now time.Time) error {
	s := f.rows[id]
	s.NextCheckAt, s.UpdatedAt = &next, now
	f.rows[id] = s
	return nil
}
func (f *fakeStates) Claim(_ context.Context, id uuid.UUID, event string, _ time.Time) (bool, error) {
	k := id.String() + event
	if f.claims[k] {
		return false, nil
	}
	f.claims[k] = true
	return true, nil
}

// fakeEngine records the submitted events; busy makes SubmitIdle refuse.
type fakeEngine struct {
	events []engine.Event
	busy   bool
}

func (f *fakeEngine) Submit(_ *usecases.Workflow, ev engine.Event) uuid.UUID {
	f.events = append(f.events, ev)
	return uuid.New()
}

func (f *fakeEngine) SubmitIdle(w *usecases.Workflow, ev engine.Event) (uuid.UUID, bool) {
	if f.busy {
		return uuid.Nil, false
	}
	return f.Submit(w, ev), true
}

// The repositories Runnable reads: one workflow of one active user; the time block has no account.
type fakeServiceStates struct{}

func (fakeServiceStates) States(context.Context) (map[string]models.ServiceState, error) {
	return map[string]models.ServiceState{"timeblock": {ID: "timeblock", Enabled: true}}, nil
}

type noSubs struct{}

func (noSubs) ByUser(context.Context, uuid.UUID) (map[string]models.Subscription, error) {
	return map[string]models.Subscription{}, nil
}

type activeUsers struct{ state string }

func (u activeUsers) ByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	return &models.User{ID: id, State: u.state}, nil
}

type oneWorkflow struct{ w *models.Workflow }

func (f oneWorkflow) Find(context.Context, uuid.UUID) (*models.Workflow, error) { return f.w, nil }

type fixture struct {
	t        *Triggers
	states   *fakeStates
	engine   *fakeEngine
	workflow *usecases.Workflow
}

// newFixture arms a workflow whose time block is every value unit, at armedAt.
func newFixture(t *testing.T, value int64, unit string, armedAt time.Time) *fixture {
	t.Helper()
	g := graph.Graph{Version: 1, Name: "w", Nodes: []graph.Node{{ID: "clock", Type: graph.TypeTrigger, Service: "timeblock",
		Action: "every", Fields: graph.Fields{"value": value, "unit": unit}}}}
	def, _ := json.Marshal(g)
	m := &models.Workflow{ID: uuid.New(), UserID: uuid.New(), Name: "w", Definition: def, Status: models.WorkflowComplete,
		Enabled: true, Missing: json.RawMessage("[]"), Errors: json.RawMessage("[]")}
	reg, err := catalog.NewRegistry(timeblock.New())
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{states: &fakeStates{rows: map[uuid.UUID]models.TriggerState{}, claims: map[string]bool{}}, engine: &fakeEngine{},
		workflow: &usecases.Workflow{ID: m.ID, UserID: m.UserID, Definition: g}}
	runnable := usecases.NewRunnable(reg, fakeServiceStates{}, noSubs{}, activeUsers{models.StateActive}, oneWorkflow{m})
	f.t = New(f.states, runnable, f.engine, slog.New(slog.DiscardHandler))
	f.t.now = func() time.Time { return armedAt }
	st, err := f.t.Arm(context.Background(), f.workflow)
	if err != nil {
		t.Fatal(err)
	}
	f.states.rows[m.ID] = *st
	return f
}

func (f *fixture) next() time.Time { return *f.states.rows[f.workflow.ID].NextCheckAt }

func at(clock string) time.Time {
	t, _ := time.Parse(time.RFC3339, "2026-12-10T"+clock+"Z")
	return t
}

// Cases 4 and 5: armed at 10:00:20, every minute: due 10:01:20, one run with that event, next 10:02:20; the same
// due time fired twice (a restart in the middle) runs once.
func TestFireClocks(t *testing.T) {
	f := newFixture(t, 1, "minutes", at("10:00:20"))
	if f.next() != at("10:01:20") {
		t.Fatalf("armed: next %s", f.next())
	}
	if err := f.t.FireClocks(context.Background(), at("10:01:10")); err != nil || len(f.engine.events) != 0 {
		t.Fatalf("before due: %v, %d runs", err, len(f.engine.events))
	}
	_ = f.t.FireClocks(context.Background(), at("10:01:25"))
	if len(f.engine.events) != 1 || f.next() != at("10:02:20") {
		t.Fatalf("%d runs, next %s", len(f.engine.events), f.next())
	}
	ev := f.engine.events[0]
	if ev.ID != "" || ev.Values["time"] != "2026-12-10T10:01:20Z" || ev.Values["weekday"] != "thursday" || ev.TriggeredBy != "Due at 2026-12-10 10:01 UTC" {
		t.Errorf("event = %+v", ev)
	}
	if !f.states.claims[f.workflow.ID.String()+"timeblock:"+f.workflow.ID.String()+":2026-12-10T10:01:20Z"] {
		t.Errorf("claims = %v", f.states.claims)
	}

	// The next check was not stored (the server stopped): the same due time comes back.
	_ = f.t.states.SetNext(context.Background(), f.workflow.ID, at("10:01:20"), at("10:01:25"))
	_ = f.t.FireClocks(context.Background(), at("10:01:30"))
	if len(f.engine.events) != 1 {
		t.Errorf("fired twice: %d runs", len(f.engine.events))
	}
}

// Case 6: down from 10:01 to 10:10: the missed due times are skipped, and the next one is in the future.
func TestMissedDueTimesSkipped(t *testing.T) {
	f := newFixture(t, 1, "minutes", at("10:00:20"))
	_ = f.t.FireClocks(context.Background(), at("10:10:05"))
	if len(f.engine.events) != 0 || f.next() != at("10:10:20") {
		t.Errorf("%d runs, next %s", len(f.engine.events), f.next())
	}
}

// Case 7: disarmed, nothing fires. A paused workflow (RG22) moves on without a run.
func TestDisarmedAndPaused(t *testing.T) {
	f := newFixture(t, 1, "minutes", at("10:00:20"))
	if err := f.t.Disarm(context.Background(), f.workflow); err != nil || len(f.states.rows) != 0 {
		t.Fatalf("disarm: %v, %d rows", err, len(f.states.rows))
	}
	_ = f.t.FireClocks(context.Background(), at("10:01:25"))

	p := newFixture(t, 1, "minutes", at("10:00:20"))
	reg, _ := catalog.NewRegistry(timeblock.New())
	p.t.runnable = usecases.NewRunnable(reg, fakeServiceStates{}, noSubs{}, activeUsers{models.StateDisabled}, oneWorkflowOf(p))
	_ = p.t.FireClocks(context.Background(), at("10:01:25"))
	if len(f.engine.events)+len(p.engine.events) != 0 || p.next() != at("10:02:20") {
		t.Errorf("%d runs, paused next %s", len(f.engine.events)+len(p.engine.events), p.next())
	}
}

func oneWorkflowOf(f *fixture) oneWorkflow {
	def, _ := json.Marshal(f.workflow.Definition)
	return oneWorkflow{&models.Workflow{ID: f.workflow.ID, UserID: f.workflow.UserID, Name: "w", Definition: def,
		Status: models.WorkflowComplete, Enabled: true, Missing: json.RawMessage("[]"), Errors: json.RawMessage("[]")}}
}

// Due times count from the anchor, never drift: every month from 31 January is due 28 February, then 31 March.
func TestMonthlyAnchor(t *testing.T) {
	jan31 := time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC)
	f := newFixture(t, 1, "months", jan31)
	for _, want := range []time.Time{time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC), time.Date(2027, 3, 31, 9, 0, 0, 0, time.UTC)} {
		if f.next() != want {
			t.Fatalf("next %s, want %s", f.next(), want)
		}
		_ = f.t.FireClocks(context.Background(), want.Add(time.Second))
	}
	if len(f.engine.events) != 2 {
		t.Errorf("%d runs", len(f.engine.events))
	}
}

// UC-W11: a run by hand has the keys of this moment, claims nothing, and is refused while a run is in flight.
func TestRunNow(t *testing.T) {
	f := newFixture(t, 1, "days", at("10:00:20"))
	f.t.now = func() time.Time { return at("15:30:00") }
	id, err := f.t.RunNow(context.Background(), f.workflow)
	if err != nil || id == uuid.Nil || len(f.engine.events) != 1 {
		t.Fatalf("RunNow: %v %v, %d runs", id, err, len(f.engine.events))
	}
	ev := f.engine.events[0]
	if ev.ID != "" || ev.TriggeredBy != "Run by hand" || ev.Values["time"] != "2026-12-10T15:30:00Z" || ev.Values["weekday"] != "thursday" {
		t.Errorf("event = %+v", ev)
	}
	if len(f.states.claims) != 0 {
		t.Errorf("claimed %v", f.states.claims)
	}

	f.engine.busy = true
	var e *usecases.Error
	if _, err := f.t.RunNow(context.Background(), f.workflow); !errors.As(err, &e) || e.Code != "run_in_progress" || e.Kind != usecases.KindConflict {
		t.Errorf("busy: %v", err)
	}
}
