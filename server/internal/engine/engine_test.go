package engine

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// fakeService has two REActions: act, whose Run each test sets, and nap, which waits for its text, such as 20ms.
type fakeService struct{ run catalog.ReactionFunc }

func (fakeService) ID() string                    { return "svc" }
func (fakeService) Name() string                  { return "Svc" }
func (fakeService) Description() string           { return "" }
func (fakeService) OAuth() *catalog.OAuthSettings { return &catalog.OAuthSettings{} }
func (fakeService) Actions() []catalog.ActionSpec {
	return []catalog.ActionSpec{{ID: "tick", Publishes: []catalog.KeySpec{{Key: "weekday"}}}}
}
func (s fakeService) Reactions() []catalog.ReactionSpec {
	return []catalog.ReactionSpec{{ID: "act", Run: s.run, Fields: []catalog.FieldSpec{
		{Name: "text", Type: catalog.String, Required: true},
		{Name: "note", Type: catalog.String},
		{Name: "mode", Type: catalog.String},
	}}, {ID: "nap", Fields: []catalog.FieldSpec{{Name: "text", Type: catalog.String, Required: true}},
		Wait: func(v catalog.Values) (time.Duration, error) { return time.ParseDuration(v["text"].(string)) },
	}}
}

type fakeTokens map[string]error

func (f fakeTokens) Token(_ context.Context, _ uuid.UUID, service string) (string, error) {
	if err := f[service]; err != nil {
		return "", err
	}
	return "tok-" + service, nil
}

// fakeRuns keeps the records in memory, and signals each finished run.
type fakeRuns struct {
	mu       sync.Mutex
	runs     map[uuid.UUID]*models.Run
	steps    map[uuid.UUID][]models.RunStep
	finished chan uuid.UUID
}

func newFakeRuns() *fakeRuns {
	return &fakeRuns{runs: map[uuid.UUID]*models.Run{}, steps: map[uuid.UUID][]models.RunStep{},
		finished: make(chan uuid.UUID, 100)}
}

func (f *fakeRuns) Create(_ context.Context, r *models.Run) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := *r
	f.runs[r.ID] = &c
	return nil
}

func (f *fakeRuns) AddStep(_ context.Context, s *models.RunStep) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.steps[s.RunID] = append(f.steps[s.RunID], *s)
	return nil
}

func (f *fakeRuns) Finish(_ context.Context, r *models.Run) error {
	f.mu.Lock()
	c := *r
	f.runs[r.ID] = &c
	f.mu.Unlock()
	f.finished <- r.ID
	return nil
}

func (f *fakeRuns) FailRunning(context.Context, time.Time) (int64, error) { return 0, nil }

func (f *fakeRuns) only(t *testing.T) (*models.Run, map[string]models.RunStep) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.runs) != 1 {
		t.Fatalf("%d runs, want 1", len(f.runs))
	}
	for id, r := range f.runs {
		byNode := map[string]models.RunStep{}
		for i, s := range f.steps[id] {
			if s.Position != i {
				t.Errorf("step %s at position %d, want %d", s.NodeID, s.Position, i)
			}
			byNode[s.NodeID] = s
		}
		return r, byNode
	}
	return nil, nil
}

// call is one Run the fake service received.
type call struct {
	token string
	in    catalog.Values
}

type recorder struct {
	mu    sync.Mutex
	calls []call
}

// run answers out = "out:" + text. mode fail returns an error, panic panics, slow waits for the deadline.
func (r *recorder) run(ctx context.Context, token string, in catalog.Values) (catalog.Values, error) {
	r.mu.Lock()
	r.calls = append(r.calls, call{token, in})
	r.mu.Unlock()
	switch in["mode"] {
	case "fail":
		return nil, errors.New("svc refused the call for tok-svc")
	case "panic":
		panic("boom")
	case "slow":
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return catalog.Values{"out": "out:" + in["text"].(string), "nothing": nil}, nil
}

func newEngine(t *testing.T, run catalog.ReactionFunc, tokens fakeTokens) (*Engine, *fakeRuns) {
	t.Helper()
	reg, err := catalog.NewRegistry(fakeService{run: run})
	if err != nil {
		t.Fatal(err)
	}
	runs := newFakeRuns()
	return New(reg, tokens, runs, slog.New(slog.NewTextHandler(io.Discard, nil))), runs
}

// demo is trigger t → a → condition c (then b), as the ticket's cases describe it.
func demo() *usecases.Workflow {
	return &usecases.Workflow{ID: uuid.New(), UserID: uuid.New(), Name: "Demo", Definition: graph.Graph{
		Version: 1, Name: "Demo",
		Nodes: []graph.Node{
			{ID: "t", Type: graph.TypeTrigger, Service: "svc", Action: "tick"},
			{ID: "a", Type: graph.TypeReaction, Service: "svc", Reaction: "act",
				Fields: graph.Fields{"text": "hello {{ t.weekday }}"}},
			{ID: "c", Type: graph.TypeCondition, Match: "all",
				Tests: []graph.Test{{Value: "{{ t.weekday }}", Operator: "is", CompareTo: "saturday"}}},
			{ID: "b", Type: graph.TypeReaction, Service: "svc", Reaction: "act",
				Fields: graph.Fields{"text": "{{ a.out }} on {{ t.weekday }}"}},
		},
		Connections: []graph.Connection{{From: "t", To: "a"}, {From: "a", To: "c"}, {From: "c", To: "b", Output: "then"}},
	}}
}

var saturday = Event{TriggeredBy: "Every day", Values: catalog.Values{"weekday": "saturday"}}

func node(w *usecases.Workflow, id string) *graph.Node {
	n, _ := w.Definition.Node(id)
	return n
}

func execute(e *Engine, w *usecases.Workflow, ev Event) {
	e.newExecution(job{runID: uuid.New(), workflow: w, event: ev}).Execute(context.Background())
}

func checkOutcomes(t *testing.T, steps map[string]models.RunStep, want map[string]string) {
	t.Helper()
	for id, outcome := range want {
		if steps[id].Outcome != outcome {
			t.Errorf("step %s: %q, want %q (error %v)", id, steps[id].Outcome, outcome, deref(steps[id].Error))
		}
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Case 1: every step succeeds, the condition goes then, and b gets a's and the trigger's values, and the token.
func TestRunSucceeds(t *testing.T) {
	rec := &recorder{}
	e, runs := newEngine(t, rec.run, fakeTokens{})
	w := demo()
	execute(e, w, Event{ID: "ev1", TriggeredBy: "Every day", Values: saturday.Values})

	run, steps := runs.only(t)
	if run.Outcome != models.RunSucceeded || run.FinishedAt == nil || deref(run.EventID) != "ev1" || run.WorkflowName != "Demo" {
		t.Errorf("run = %+v", run)
	}
	checkOutcomes(t, steps, map[string]string{"t": "succeeded", "a": "succeeded", "c": "succeeded", "b": "succeeded"})
	if deref(steps["c"].Branch) != "then" || steps["c"].ServiceID != nil || steps["c"].Operation != nil {
		t.Errorf("condition step = %+v", steps["c"])
	}
	if steps["t"].Position != 0 || deref(steps["t"].Operation) != "tick" || deref(steps["b"].Operation) != "act" {
		t.Errorf("trigger %+v, b %+v", steps["t"], steps["b"])
	}
	if len(rec.calls) != 2 || rec.calls[1].in["text"] != "out:hello saturday on saturday" || rec.calls[1].token != "tok-svc" {
		t.Errorf("calls = %+v", rec.calls)
	}
}

// Case 2: the condition fails with no else node: b is not run, and the run succeeds.
func TestConditionElseWithoutNode(t *testing.T) {
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	execute(e, demo(), Event{Values: catalog.Values{"weekday": "monday"}})
	run, steps := runs.only(t)
	if run.Outcome != models.RunSucceeded || deref(steps["c"].Branch) != "else" {
		t.Errorf("run %s, branch %s", run.Outcome, deref(steps["c"].Branch))
	}
	checkOutcomes(t, steps, map[string]string{"b": "not_run"})
	if steps["b"].StartedAt != nil || steps["b"].Position != 3 {
		t.Errorf("b = %+v", steps["b"])
	}
}

// Cases 3 and 4: a fails; with continue_on_failure the run goes on and ends partial. The error hides the token.
func TestReactionFails(t *testing.T) {
	for _, cont := range []bool{false, true} {
		e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
		w := demo()
		node(w, "a").Fields["mode"] = "fail"
		node(w, "a").ContinueOnFailure = cont
		node(w, "b").Fields["text"] = "{{ t.weekday }}" // a publishes nothing once failed
		execute(e, w, saturday)
		run, steps := runs.only(t)
		if msg := deref(steps["a"].Error); steps["a"].Outcome != "failed" || msg != "svc refused the call for [hidden]" {
			t.Errorf("continue %v: a = %s %q", cont, steps["a"].Outcome, msg)
		}
		want := map[string]string{"c": "not_run", "b": "not_run"}
		outcome := models.RunFailed
		if cont {
			want = map[string]string{"c": "succeeded", "b": "succeeded"}
			outcome = models.RunPartial
		}
		checkOutcomes(t, steps, want)
		if run.Outcome != outcome {
			t.Errorf("continue %v: run %s, want %s", cont, run.Outcome, outcome)
		}
	}
}

// Case 5: the missing value rules.
func TestMissingValues(t *testing.T) {
	rec := &recorder{}
	e, runs := newEngine(t, rec.run, fakeTokens{})
	w := demo()
	node(w, "a").Fields = graph.Fields{"text": `{{ t.gone ?? "nobody" }}`, "note": "[{{ t.gone }}][{{ a.x.nothing }}]"}
	node(w, "b").Fields = graph.Fields{"text": "{{ a.nothing }}"} // published, but null
	execute(e, w, saturday)
	run, steps := runs.only(t)
	if rec.calls[0].in["text"] != "nobody" || rec.calls[0].in["note"] != "[][]" {
		t.Errorf("a got %v", rec.calls[0].in)
	}
	if msg := deref(steps["b"].Error); run.Outcome != models.RunFailed || !strings.Contains(msg, "a.nothing") || !strings.Contains(msg, "text") {
		t.Errorf("run %s, b error %q", run.Outcome, msg)
	}
}

// Case 6: a Run slower than its deadline fails its step.
func TestReactionDeadline(t *testing.T) {
	defer func(d time.Duration) { reactionTimeout = d }(reactionTimeout)
	reactionTimeout = 20 * time.Millisecond
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	w := demo()
	node(w, "a").Fields["mode"] = "slow"
	execute(e, w, saturday)
	run, steps := runs.only(t)
	if run.Outcome != models.RunFailed || deref(steps["a"].Error) != "Svc did not answer within 20ms" {
		t.Errorf("run %s, a error %q", run.Outcome, deref(steps["a"].Error))
	}
}

// Case 7: 25 jobs, exactly 20 at once; the other 5 start as workers free up, in order.
func TestTwentyAtOnce(t *testing.T) {
	var running, peak atomic.Int32
	started := make(chan string, 25)
	release := make(chan struct{})
	run := func(_ context.Context, _ string, in catalog.Values) (catalog.Values, error) {
		n := running.Add(1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		started <- in["text"].(string)
		<-release
		running.Add(-1)
		return catalog.Values{}, nil
	}
	e, runs := newEngine(t, run, fakeTokens{})
	if err := e.Start(context.Background(), Workers); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	for i := range 25 {
		w := demo()
		w.Definition.Nodes = w.Definition.Nodes[:2] // t → a
		node(w, "a").Fields = graph.Fields{"text": string(rune('A' + i))}
		e.Submit(w, saturday)
	}
	for range 20 {
		<-started
	}
	time.Sleep(50 * time.Millisecond)
	if n := running.Load(); n != 20 {
		t.Fatalf("%d runs at once, want 20", n)
	}
	for i := 20; i < 25; i++ {
		release <- struct{}{}
		if got, want := <-started, string(rune('A'+i)); got != want {
			t.Errorf("started %s, want %s", got, want)
		}
	}
	close(release)
	for range 25 {
		<-runs.finished
	}
	if peak.Load() != 20 {
		t.Errorf("peak %d, want 20", peak.Load())
	}
}

// Case 8: each operator and both match values on text, and the list rules.
func TestCondition(t *testing.T) {
	x := &Execution{values: map[string]catalog.Values{"t": {"title": "Login fails", "labels": []string{"bug", "ui"}, "none": []string{}}}}
	cases := []struct {
		value, op, to string
		want          bool
	}{
		{"{{ t.title }}", "is", "Login fails", true},
		{"{{ t.title }}", "is", "login fails", false},
		{"{{ t.title }}", "is_not", "Login fails", false},
		{"{{ t.title }}", "contains", "fail", true},
		{"{{ t.title }}", "does_not_contain", "fail", false},
		{"{{ t.title }}", "starts_with", "Login", true},
		{"{{ t.title }}", "ends_with", "Login", false},
		{"{{ t.title }}", "is_empty", "", false},
		{"{{ t.title }}", "is_not_empty", "", true},
		{"{{ t.gone }}", "is_empty", "", true},
		{" {{ t.labels }} ", "contains", "bug", true},
		{"{{ t.labels }}", "contains", "bu", false},
		{"{{ t.labels }}", "does_not_contain", "ui", false},
		{"{{ t.none }}", "is_empty", "", true},
		{"{{ t.labels }}", "is_not_empty", "", true},
		{"{{ t.labels }}", "is", "bug, ui", true}, // not a list operator: the joined text
	}
	for _, c := range cases {
		if got := x.test(graph.Test{Value: c.value, Operator: c.op, CompareTo: c.to}); got != c.want {
			t.Errorf("%s %s %q = %v, want %v", c.value, c.op, c.to, got, c.want)
		}
	}
	pass := graph.Test{Value: "{{ t.title }}", Operator: "is_not_empty"}
	fail := graph.Test{Value: "{{ t.title }}", Operator: "is_empty"}
	for _, c := range []struct {
		match string
		tests []graph.Test
		want  string
	}{
		{"all", []graph.Test{pass, pass}, "then"},
		{"all", []graph.Test{pass, fail}, "else"},
		{"any", []graph.Test{fail, pass}, "then"},
		{"any", []graph.Test{fail, fail}, "else"},
	} {
		if got := x.evaluate(&graph.Node{Match: c.match, Tests: c.tests}); got != c.want {
			t.Errorf("%s %v = %s, want %s", c.match, c.tests, got, c.want)
		}
	}
}

// Case 9: a value holding a key path is inserted as it is, not resolved again (B12).
func TestValueNotResolvedAgain(t *testing.T) {
	rec := &recorder{}
	e, _ := newEngine(t, rec.run, fakeTokens{})
	w := demo()
	node(w, "a").Fields["text"] = "{{ t.weekday }} and {{ t.weekday }}"
	execute(e, w, Event{Values: catalog.Values{"weekday": "{{ a.out }}"}})
	if got := rec.calls[0].in["text"]; got != "{{ a.out }} and {{ a.out }}" {
		t.Errorf("a got %q", got)
	}
}

// Case 10: a panic in Run fails the step, and the next job still runs.
func TestPanicFailsStep(t *testing.T) {
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	w := demo()
	node(w, "a").Fields["mode"] = "panic"
	e.Submit(w, saturday)
	e.Submit(demo(), saturday)
	first, second := <-runs.finished, <-runs.finished
	runs.mu.Lock()
	defer runs.mu.Unlock()
	if runs.runs[first].Outcome != models.RunFailed || deref(runs.steps[first][1].Error) != errPanic {
		t.Errorf("first run %s, step %+v", runs.runs[first].Outcome, runs.steps[first][1])
	}
	if runs.runs[second].Outcome != models.RunSucceeded {
		t.Errorf("second run %s", runs.runs[second].Outcome)
	}
}

// Case 12: Stop lets the running run finish, and no queued job starts. Past stopTimeout, the run is cut.
func TestStop(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 2)
	run := func(ctx context.Context, _ string, _ catalog.Values) (catalog.Values, error) {
		started <- struct{}{}
		select {
		case <-release:
			return catalog.Values{}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	for _, cut := range []bool{false, true} {
		e, runs := newEngine(t, run, fakeTokens{})
		if err := e.Start(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		w := demo()
		w.Definition.Nodes = w.Definition.Nodes[:2]
		e.Submit(w, saturday)
		e.Submit(w, saturday) // queued behind the first
		<-started
		stopped := make(chan struct{})
		if cut {
			defer func(d time.Duration) { stopTimeout = d }(stopTimeout)
			stopTimeout = 20 * time.Millisecond
		}
		go func() { e.Stop(); close(stopped) }()
		if !cut {
			time.Sleep(20 * time.Millisecond)
			release <- struct{}{}
		}
		<-stopped
		run, steps := runs.only(t)
		switch {
		case !cut && run.Outcome != models.RunSucceeded:
			t.Errorf("finished run: %s", run.Outcome)
		case cut && (run.Outcome != models.RunFailed || deref(steps["a"].Error) != errStopped):
			t.Errorf("cut run: %s, a error %q", run.Outcome, deref(steps["a"].Error))
		}
		e.Submit(w, saturday) // after Stop: dropped
		if len(started) != 0 {
			t.Error("a job started after Stop")
		}
		if len(e.inFlight) != 0 {
			t.Errorf("in flight after Stop: %v", e.inFlight)
		}
	}
}

// Tokens are read first: a revoked service stops the run, another error fails it on the service's first node.
func TestTokens(t *testing.T) {
	for _, c := range []struct {
		err             error
		outcome, reason string
		a, aError       string
	}{
		{usecases.Invalid("service_revoked"), models.RunStopped, models.StopAccessRevoked, "not_run", ""},
		{usecases.NotFound(), models.RunFailed, "", "not_run", ""},
		{errors.New("database down"), models.RunFailed, "", "not_run", ""},
	} {
		rec := &recorder{}
		e, runs := newEngine(t, rec.run, fakeTokens{"svc": c.err})
		execute(e, demo(), saturday)
		run, steps := runs.only(t)
		if run.Outcome != c.outcome || deref(run.StopReason) != c.reason || len(rec.calls) != 0 {
			t.Errorf("%v: run %s %q, %d calls", c.err, run.Outcome, deref(run.StopReason), len(rec.calls))
		}
		checkOutcomes(t, steps, map[string]string{"a": c.a, "c": "not_run", "b": "not_run"})
		if c.outcome == models.RunFailed && (steps["t"].Outcome != "failed" || deref(steps["t"].Error) == "") {
			t.Errorf("%v: trigger %+v", c.err, steps["t"])
		}
	}
}

// UC-W11: the id Submit answers is the run's; SubmitIdle refuses while a run of the workflow is queued or running.
func TestSubmitIdle(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 4)
	run := func(context.Context, string, catalog.Values) (catalog.Values, error) {
		started <- struct{}{}
		<-release
		return catalog.Values{}, nil
	}
	e, runs := newEngine(t, run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	w, other := demo(), demo()
	w.Definition.Nodes, other.Definition.Nodes = w.Definition.Nodes[:2], other.Definition.Nodes[:2]

	id, ok := e.SubmitIdle(w, saturday)
	if !ok || id == uuid.Nil {
		t.Fatalf("first: %v %v", id, ok)
	}
	<-started
	if _, ok := e.SubmitIdle(w, saturday); ok {
		t.Error("accepted while running")
	}
	queued := e.Submit(other, saturday) // the only worker is busy: other waits in the queue
	if _, ok := e.SubmitIdle(other, saturday); ok {
		t.Error("accepted while queued")
	}
	release <- struct{}{}
	if got := <-runs.finished; got != id {
		t.Errorf("recorded run %s, answered %s", got, id)
	}
	<-started
	release <- struct{}{}
	if got := <-runs.finished; got != queued {
		t.Errorf("recorded run %s, answered %s", got, queued)
	}
	waitIdle(t, e, w)
	again, ok := e.SubmitIdle(w, saturday)
	if !ok {
		t.Fatal("refused once the run ended")
	}
	<-started
	release <- struct{}{}
	if got := <-runs.finished; got != again {
		t.Errorf("recorded run %s, answered %s", got, again)
	}
}

// waitIdle waits for the worker to count w's last job out: it does so just after the run is recorded.
func waitIdle(t *testing.T, e *Engine, ws ...*usecases.Workflow) {
	t.Helper()
	for range 100 {
		e.mu.Lock()
		n := 0
		for _, w := range ws {
			n += e.inFlight[w.ID]
		}
		e.mu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("still in flight")
}
