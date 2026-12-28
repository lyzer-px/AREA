package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// AREA-316: parallel branches and nested conditions.

func act(id string) graph.Node {
	return graph.Node{ID: id, Type: graph.TypeReaction, Service: "svc", Reaction: "act", Fields: graph.Fields{"text": id}}
}

// onDay is a condition that passes when the trigger's weekday is day.
func onDay(id, day string) graph.Node {
	return graph.Node{ID: id, Type: graph.TypeCondition, Match: "all",
		Tests: []graph.Test{{Value: "{{ t.weekday }}", Operator: "is", CompareTo: day}}}
}

// flow is trigger t and nodes, joined by links: {from, to} or {from, to, output}.
func flow(nodes []graph.Node, links ...[]string) *usecases.Workflow {
	g := graph.Graph{Version: 1, Name: "Flow",
		Nodes: append([]graph.Node{{ID: "t", Type: graph.TypeTrigger, Service: "svc", Action: "tick"}}, nodes...)}
	for _, l := range links {
		c := graph.Connection{From: l[0], To: l[1]}
		if len(l) > 2 {
			c.Output = l[2]
		}
		g.Connections = append(g.Connections, c)
	}
	return &usecases.Workflow{ID: uuid.New(), UserID: uuid.New(), Name: "Flow", Definition: g}
}

func TestNestedConditions(t *testing.T) {
	for _, c := range []struct {
		name         string
		outer, inner string
		want         map[string]string
		innerBranch  string
	}{
		{"both pass", "saturday", "saturday", map[string]string{"in": "succeeded", "a": "succeeded", "b": "not_run"}, "then"},
		{"the outer fails", "monday", "saturday", map[string]string{"in": "not_run", "a": "not_run", "b": "succeeded"}, ""},
		{"the inner fails, with no else", "saturday", "monday", map[string]string{"in": "succeeded", "a": "not_run", "b": "not_run"}, "else"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
			execute(e, flow([]graph.Node{onDay("out", c.outer), onDay("in", c.inner), act("a"), act("b")},
				[]string{"t", "out"}, []string{"out", "in", "then"}, []string{"in", "a", "then"}, []string{"out", "b", "else"}), saturday)
			run, steps := runs.only(t)
			if run.Outcome != models.RunSucceeded || deref(steps["in"].Branch) != c.innerBranch {
				t.Errorf("run %s, inner branch %q", run.Outcome, deref(steps["in"].Branch))
			}
			checkOutcomes(t, steps, c.want)
		})
	}
}

// Each of a and b waits for the other: they end only when they run at the same time.
func TestBranchesRunTogether(t *testing.T) {
	var both sync.WaitGroup
	both.Add(2)
	run := func(ctx context.Context, _ string, _ catalog.Values) (catalog.Values, error) {
		both.Done()
		met := make(chan struct{})
		go func() { both.Wait(); close(met) }()
		select {
		case <-met:
			return catalog.Values{}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	defer func(d time.Duration) { reactionTimeout = d }(reactionTimeout)
	reactionTimeout = 5 * time.Second
	e, runs := newEngine(t, run, fakeTokens{})
	execute(e, flow([]graph.Node{act("a"), act("b")}, []string{"t", "a"}, []string{"t", "b"}), saturday)
	run1, steps := runs.only(t)
	if run1.Outcome != models.RunSucceeded {
		t.Errorf("run %s", run1.Outcome)
	}
	checkOutcomes(t, steps, map[string]string{"a": "succeeded", "b": "succeeded"})
}

// A failure, or a panic, stops its own branch; the other one goes to its end, and the run says so.
func TestBranchFails(t *testing.T) {
	for _, c := range []struct {
		mode    string
		cont    bool
		outcome string
		a2      string
	}{
		{"fail", false, models.RunFailed, "not_run"},
		{"panic", false, models.RunFailed, "not_run"},
		{"fail", true, models.RunPartial, "succeeded"},
	} {
		e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
		w := flow([]graph.Node{act("a"), act("a2"), act("b"), act("b2")},
			[]string{"t", "a"}, []string{"a", "a2"}, []string{"t", "b"}, []string{"b", "b2"})
		node(w, "a").Fields["mode"] = c.mode
		node(w, "a").ContinueOnFailure = c.cont
		execute(e, w, saturday)
		run, steps := runs.only(t)
		if run.Outcome != c.outcome {
			t.Errorf("%s, continue %v: run %s, want %s", c.mode, c.cont, run.Outcome, c.outcome)
		}
		checkOutcomes(t, steps, map[string]string{"a": "failed", "a2": c.a2, "b": "succeeded", "b2": "succeeded"})
	}
}

// One failed branch wins over a partial one.
func TestFailedOverPartial(t *testing.T) {
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	w := flow([]graph.Node{act("a"), act("b")}, []string{"t", "a"}, []string{"t", "b"})
	node(w, "a").Fields["mode"], node(w, "b").Fields["mode"] = "fail", "fail"
	node(w, "b").ContinueOnFailure = true
	execute(e, w, saturday)
	if run, _ := runs.only(t); run.Outcome != models.RunFailed {
		t.Errorf("run %s, want failed", run.Outcome)
	}
}

// An output leads to several nodes, and each parallel branch has its own condition.
func TestConditionsAndSplits(t *testing.T) {
	e, runs := newEngine(t, (&recorder{}).run, fakeTokens{})
	execute(e, flow([]graph.Node{onDay("c1", "saturday"), onDay("c2", "monday"), act("a"), act("b"), act("no"), act("d")},
		[]string{"t", "c1"}, []string{"t", "c2"}, []string{"c1", "a", "then"}, []string{"c1", "b", "then"},
		[]string{"c1", "no", "else"}, []string{"c2", "d", "else"}), saturday)
	run, steps := runs.only(t)
	if run.Outcome != models.RunSucceeded || deref(steps["c1"].Branch) != "then" || deref(steps["c2"].Branch) != "else" {
		t.Errorf("run %s, c1 %s, c2 %s", run.Outcome, deref(steps["c1"].Branch), deref(steps["c2"].Branch))
	}
	checkOutcomes(t, steps, map[string]string{"a": "succeeded", "b": "succeeded", "no": "not_run", "d": "succeeded"})
}

// Stop past its delay cuts every branch, and returns only once they ended and the run is recorded.
func TestStopCutsBranches(t *testing.T) {
	defer func(d time.Duration) { stopTimeout = d }(stopTimeout)
	stopTimeout = 20 * time.Millisecond
	started := make(chan struct{}, 2)
	run := func(ctx context.Context, _ string, _ catalog.Values) (catalog.Values, error) {
		started <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	e, runs := newEngine(t, run, fakeTokens{})
	if err := e.Start(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	e.Submit(flow([]graph.Node{act("a"), act("b"), act("b2")},
		[]string{"t", "a"}, []string{"t", "b"}, []string{"b", "b2"}), saturday)
	<-started
	<-started
	e.Stop()
	got, steps := runs.only(t)
	if got.Outcome != models.RunFailed || got.FinishedAt == nil {
		t.Errorf("run = %+v", got)
	}
	checkOutcomes(t, steps, map[string]string{"a": "failed", "b": "failed", "b2": "not_run"})
}
