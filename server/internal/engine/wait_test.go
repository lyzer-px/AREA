package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

func nap(id, d string) graph.Node {
	return graph.Node{ID: id, Type: graph.TypeReaction, Service: "svc", Reaction: "nap", Fields: graph.Fields{"text": d}}
}

// gate is a REAction that says when it starts, then waits to be let go.
type gate struct {
	started chan string
	release chan struct{}
}

func newGate() gate { return gate{make(chan string, 10), make(chan struct{})} }

func (g gate) run(_ context.Context, _ string, in catalog.Values) (catalog.Values, error) {
	g.started <- in["text"].(string)
	<-g.release
	return catalog.Values{}, nil
}

func (g gate) quiet(t *testing.T, why string) {
	t.Helper()
	select {
	case id := <-g.started:
		t.Fatalf("%s started: %s", id, why)
	case <-time.After(60 * time.Millisecond):
	}
}

// text makes act say its own id.
func text(n graph.Node) graph.Node {
	n.Fields = graph.Fields{"text": n.ID}
	return n
}

// A wait longer than a REAction's deadline succeeds. The run leaves its place meanwhile, and goes on only once it has
// one again.
func TestWaitLeavesItsPlace(t *testing.T) {
	defer func(d time.Duration) { reactionTimeout = d }(reactionTimeout)
	reactionTimeout = 5 * time.Millisecond
	g := newGate()
	e, runs := newEngine(t, g.run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	slept := e.Submit(flow([]graph.Node{nap("n", "30ms"), text(act("after"))}, []string{"t", "n"}, []string{"n", "after"}), saturday)
	other := e.Submit(flow([]graph.Node{text(act("other"))}, []string{"t", "other"}), saturday)
	if got := <-g.started; got != "other" {
		t.Fatalf("%s started first", got)
	}
	g.quiet(t, "the only place is taken by the other run")
	g.release <- struct{}{}
	if got := <-runs.finished; got != other {
		t.Fatalf("%s finished first", got)
	}
	<-g.started
	g.release <- struct{}{}
	<-runs.finished
	runs.mu.Lock()
	defer runs.mu.Unlock()
	if o := runs.runs[slept].Outcome; o != models.RunSucceeded {
		t.Errorf("run %s, steps %+v", o, runs.steps[slept])
	}
}

// A run keeps its place while one of its branches works, and leaves it when only waits are left.
func TestWaitBesideWork(t *testing.T) {
	g := newGate()
	e, runs := newEngine(t, g.run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	first := e.Submit(flow([]graph.Node{nap("n1", "300ms"), nap("n2", "300ms"), text(act("a"))},
		[]string{"t", "n1"}, []string{"t", "n2"}, []string{"t", "a"}), saturday)
	e.Submit(flow([]graph.Node{text(act("other"))}, []string{"t", "other"}), saturday)
	if got := <-g.started; got != "a" {
		t.Fatalf("%s started first", got)
	}
	g.quiet(t, "a branch of the first run still works")
	g.release <- struct{}{}
	if got := <-g.started; got != "other" {
		t.Fatalf("%s started", got)
	}
	g.release <- struct{}{}
	<-runs.finished
	if got := <-runs.finished; got != first {
		t.Errorf("%s finished last, want the run that waits", got)
	}
	if len(e.places) > 1 {
		t.Errorf("%d places taken", len(e.places))
	}
}

// Many waits that end together do not run more at once than there are places.
func TestWakingTogether(t *testing.T) {
	var running, peak atomic.Int32
	run := func(context.Context, string, catalog.Values) (catalog.Values, error) {
		n := running.Add(1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		time.Sleep(2 * time.Millisecond)
		running.Add(-1)
		return catalog.Values{}, nil
	}
	e, runs := newEngine(t, run, fakeTokens{})
	if err := e.Start(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	for range 60 {
		e.Submit(flow([]graph.Node{nap("n", "50ms"), act("a")}, []string{"t", "n"}, []string{"n", "a"}), saturday)
	}
	for range 60 {
		<-runs.finished
	}
	e.Stop()
	if peak.Load() != 3 || len(e.places) != 0 {
		t.Errorf("peak %d, want 3; %d places still taken", peak.Load(), len(e.places))
	}
}

// Stop cuts a wait, as any REAction past stopTimeout.
func TestStopCutsWait(t *testing.T) {
	defer func(d time.Duration) { stopTimeout = d }(stopTimeout)
	stopTimeout = 20 * time.Millisecond
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	e.Submit(flow([]graph.Node{nap("n", "1h"), nap("m", "1h"), act("a")}, []string{"t", "n"}, []string{"t", "m"}, []string{"n", "a"}), saturday)
	for e.pending() {
		time.Sleep(time.Millisecond)
	}
	e.Stop()
	run, steps := runs.only(t)
	if run.Outcome != models.RunFailed || deref(steps["n"].Error) != errStopped {
		t.Errorf("run %s, n error %q", run.Outcome, deref(steps["n"].Error))
	}
	checkOutcomes(t, steps, map[string]string{"n": "failed", "m": "failed", "a": "not_run"})
}

// revokedLater gives the credential once, at the start of the run.
type revokedLater struct{ reads atomic.Int32 }

func (r *revokedLater) Token(context.Context, uuid.UUID, string) (string, error) {
	if r.reads.Add(1) > 1 {
		return "", usecases.Invalid("service_revoked")
	}
	return "tok", nil
}

// A service disconnected during a wait is not called after it.
func TestAccessLostDuringWait(t *testing.T) {
	rec := &recorder{}
	e, runs := newEngine(t, rec.run, fakeTokens{})
	e.tokens = &revokedLater{}
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	defer e.Stop()
	e.Submit(flow([]graph.Node{nap("n", "1ms"), act("a")}, []string{"t", "n"}, []string{"n", "a"}), saturday)
	<-runs.finished
	run, steps := runs.only(t)
	if run.Outcome != models.RunFailed || len(rec.calls) != 0 || deref(steps["a"].Error) != "the access to Svc was revoked" {
		t.Errorf("run %s, %d calls, a error %q", run.Outcome, len(rec.calls), deref(steps["a"].Error))
	}
}
