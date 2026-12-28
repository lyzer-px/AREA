package usecases

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
)

// demoGraph is the MVP workflow: every day, a message, then on Saturdays a second one.
func demoGraph() *graph.Graph {
	return &graph.Graph{Version: 1, Name: "Saturday ping",
		Nodes: []graph.Node{
			{ID: "clock", Type: graph.TypeTrigger, Service: "timeblock", Action: "every",
				Fields: graph.Fields{"value": int64(1), "unit": "days", "time_zone": "Europe/Paris"}},
			{ID: "ping", Type: graph.TypeReaction, Service: "discord", Reaction: "send_message",
				Fields: graph.Fields{"text": "It is {{ clock.time }}"}},
			{ID: "sat", Type: graph.TypeCondition, Match: "all",
				Tests: []graph.Test{{Value: "{{ clock.weekday }}", Operator: "is", CompareTo: "saturday"}}},
			{ID: "weekend", Type: graph.TypeReaction, Service: "discord", Reaction: "send_message",
				Fields: graph.Fields{"text": "Weekend! {{ ping.message_id }}"}},
		},
		Connections: []graph.Connection{{From: "clock", To: "ping"}, {From: "ping", To: "sat"},
			{From: "sat", To: "weekend", Output: graph.OutputThen}},
	}
}

func checker(t *testing.T, connected bool) *Checker {
	t.Helper()
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New("id", "secret", discord.BaseURL))
	if err != nil {
		t.Fatal(err)
	}
	subs := fakeSubs{}
	if connected {
		subs["discord"] = models.Subscription{ServiceID: "discord", Status: models.SubscriptionActive}
	}
	return NewChecker(reg, subs)
}

func TestCheckerDemo(t *testing.T) {
	// Case 1: complete once Discord is connected, a draft missing Discord otherwise.
	r, err := checker(t, true).Check(context.Background(), uuid.New(), demoGraph())
	if err != nil || r.Status != models.WorkflowComplete || len(r.Missing) != 0 || len(r.Errors) != 0 {
		t.Fatalf("connected: %+v, %v", r, err)
	}
	r, _ = checker(t, false).Check(context.Background(), uuid.New(), demoGraph())
	want := []graph.Issue{{Service: "discord", Reason: "not connected"}}
	if r.Status != models.WorkflowDraft || !reflect.DeepEqual(r.Missing, want) || len(r.Errors) != 0 {
		t.Errorf("not connected: %+v", r)
	}
}

// nest adds the condition inner after from, testing value.
func nest(g *graph.Graph, from, output, value string) {
	g.Nodes = append(g.Nodes, graph.Node{ID: "inner", Type: graph.TypeCondition, Match: "all",
		Tests: []graph.Test{{Value: value, Operator: "is_not_empty"}}})
	g.Connections = append(g.Connections, graph.Connection{From: from, To: "inner", Output: output})
}

// pause adds a sleep after the trigger.
func pause(g *graph.Graph, fields graph.Fields) {
	g.Nodes = append(g.Nodes, graph.Node{ID: "pause", Type: graph.TypeReaction, Service: "timeblock", Reaction: "sleep", Fields: fields})
	g.Connections = append(g.Connections, graph.Connection{From: "clock", To: "pause"})
}

func TestCheckerProblems(t *testing.T) {
	tests := []struct {
		name    string
		change  func(g *graph.Graph)
		status  string
		missing []graph.Issue
		errors  []graph.Issue
	}{
		// Case 3: an unknown key, and a key of a node that comes after.
		{"misspelt key", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = "{{ clock.titel }}" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_key", Node: "ping", Field: "text", Key: "clock.titel"}}},
		{"key of a later node", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = "{{ weekend.message_id }}" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_key", Node: "ping", Field: "text", Key: "weekend.message_id"}}},
		// Case 4: an unquoted default, then a quoted one.
		{"unquoted default", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = "{{ clock.weekday ?? nobody }}" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "bad_key_path", Node: "ping", Field: "text"}}},
		{"quoted default", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = `{{ clock.weekday ?? "nobody" }}` }, models.WorkflowComplete,
			nil, nil},
		// Case 5: never evaluated.
		{"a call", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = `{{ exec("rm") }}` }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "bad_key_path", Node: "ping", Field: "text"}}},
		{"a filter", func(g *graph.Graph) { g.Nodes[2].Tests[0].Value = "{{ clock.weekday | upper }}" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "bad_key_path", Node: "sat", Field: "tests[0].value"}}},
		// Case 6: an empty text is missing; with an unknown key too, both lists are filled.
		{"empty text", func(g *graph.Graph) { g.Nodes[3].Fields["text"] = "" }, models.WorkflowDraft,
			[]graph.Issue{{Node: "weekend", Field: "text"}}, nil},
		{"empty text and unknown key", func(g *graph.Graph) {
			g.Nodes[3].Fields["text"] = ""
			g.Nodes[1].Fields["text"] = "{{ clock.titel }}"
		}, models.WorkflowInvalid, []graph.Issue{{Node: "weekend", Field: "text"}},
			[]graph.Issue{{Error: "unknown_key", Node: "ping", Field: "text", Key: "clock.titel"}}},
		// Case 8: the time block refuses weeks.
		{"unit weeks", func(g *graph.Graph) { g.Nodes[0].Fields["unit"] = "weeks" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_option", Node: "clock", Field: "unit"}}},
		{"value 0", func(g *graph.Graph) { g.Nodes[0].Fields["value"] = int64(0) }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "too_small", Node: "clock", Field: "value"}}},
		{"unknown time zone", func(g *graph.Graph) { g.Nodes[0].Fields["time_zone"] = "Mars/Olympus" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_time_zone", Node: "clock", Field: "time_zone"}}},
		{"value missing", func(g *graph.Graph) { delete(g.Nodes[0].Fields, "value") }, models.WorkflowDraft,
			[]graph.Issue{{Node: "clock", Field: "value"}}, nil},
		// A sleep has its own check too, once its fields are filled.
		{"sleep 10 minutes", func(g *graph.Graph) { pause(g, graph.Fields{"value": int64(10), "unit": "minutes"}) },
			models.WorkflowComplete, nil, nil},
		{"sleep 8 days", func(g *graph.Graph) { pause(g, graph.Fields{"value": int64(8), "unit": "days"}) }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "too_large", Node: "pause", Field: "value"}}},
		{"sleep without a unit", func(g *graph.Graph) { pause(g, graph.Fields{"value": int64(0)}) }, models.WorkflowDraft,
			[]graph.Issue{{Node: "pause", Field: "unit"}}, nil},
		// The catalogue.
		{"text a number", func(g *graph.Graph) { g.Nodes[1].Fields["text"] = int64(5) }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "wrong_type", Node: "ping", Field: "text"}}},
		{"unknown field", func(g *graph.Graph) { g.Nodes[1].Fields["channel"] = "x" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_field", Node: "ping", Field: "channel"}}},
		{"unknown service", func(g *graph.Graph) { g.Nodes[3].Service = "slack" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_service", Node: "weekend"}}},
		{"unknown reaction", func(g *graph.Graph) { g.Nodes[3].Reaction = "shout" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_reaction", Node: "weekend"}}},
		{"unknown action", func(g *graph.Graph) { g.Nodes[0].Action = "never" }, models.WorkflowInvalid,
			nil, []graph.Issue{{Error: "unknown_action", Node: "clock"},
				{Error: "unknown_key", Node: "ping", Field: "text", Key: "clock.time"},
				{Error: "unknown_key", Node: "sat", Field: "tests[0].value", Key: "clock.weekday"}}},
		// A broken structure stops the other checks.
		{"branches that join", func(g *graph.Graph) {
			g.Connections = append(g.Connections, graph.Connection{From: "clock", To: "weekend"})
		}, models.WorkflowInvalid, nil, []graph.Issue{{Error: "branches_join", Node: "weekend"}}},
		// AREA-316: a node reads the nodes before it on its own path, never another branch's.
		{"a nested condition", func(g *graph.Graph) { nest(g, "weekend", "", "{{ weekend.message_id }}") },
			models.WorkflowComplete, nil, nil},
		{"a nested condition reads the other branch", func(g *graph.Graph) { nest(g, "sat", graph.OutputElse, "{{ weekend.message_id }}") },
			models.WorkflowInvalid, nil, []graph.Issue{{Error: "unknown_key", Node: "inner", Field: "tests[0].value", Key: "weekend.message_id"}}},
		{"a parallel branch", func(g *graph.Graph) { nest(g, "clock", "", "{{ clock.time }}") },
			models.WorkflowComplete, nil, nil},
		{"a parallel branch reads another", func(g *graph.Graph) { nest(g, "clock", "", "{{ ping.message_id }}") },
			models.WorkflowInvalid, nil, []graph.Issue{{Error: "unknown_key", Node: "inner", Field: "tests[0].value", Key: "ping.message_id"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := demoGraph()
			tc.change(g)
			r, err := checker(t, true).Check(context.Background(), uuid.New(), g)
			if err != nil {
				t.Fatal(err)
			}
			if tc.missing == nil {
				tc.missing = []graph.Issue{}
			}
			if tc.errors == nil {
				tc.errors = []graph.Issue{}
			}
			if r.Status != tc.status || !reflect.DeepEqual(r.Missing, tc.missing) || !reflect.DeepEqual(r.Errors, tc.errors) {
				t.Errorf("got %s, missing %v, errors %v\nwant %s, missing %v, errors %v",
					r.Status, r.Missing, r.Errors, tc.status, tc.missing, tc.errors)
			}
		})
	}
}

// A list key: a whole test with a list operator only (3.4).
func TestCheckerListKeys(t *testing.T) {
	list := catalog.ActionSpec{ID: "new", Publishes: []catalog.KeySpec{{Key: "labels", Type: catalog.StringList}}}
	reg, err := catalog.NewRegistry(fakeService{actions: []catalog.ActionSpec{list}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value, operator, compareTo string
		ok                         bool
	}{
		{"{{ t.labels }}", "contains", "bug", true},
		{" {{ t.labels }} ", "is_empty", "", true},
		{"{{ t.labels }}", "is", "bug", false},
		{"labels: {{ t.labels }}", "contains", "bug", false},
		{"x", "is", "{{ t.labels }}", false},
	} {
		g := &graph.Graph{Version: 1, Name: "n",
			Nodes: []graph.Node{{ID: "t", Type: graph.TypeTrigger, Service: "fake", Action: "new"},
				{ID: "c", Type: graph.TypeCondition, Match: "any",
					Tests: []graph.Test{{Value: tc.value, Operator: tc.operator, CompareTo: tc.compareTo}}}},
			Connections: []graph.Connection{{From: "t", To: "c"}}}
		r, err := NewChecker(reg, fakeSubs{}).Check(context.Background(), uuid.New(), g)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(r.Errors) == 0; got != tc.ok {
			t.Errorf("%q %s %q: errors %v, want ok %v", tc.value, tc.operator, tc.compareTo, r.Errors, tc.ok)
		}
	}
}

// fakeService has no account and the given Actions.
type fakeService struct{ actions []catalog.ActionSpec }

func (fakeService) ID() string                        { return "fake" }
func (fakeService) Name() string                      { return "Fake" }
func (fakeService) Description() string               { return "" }
func (fakeService) OAuth() *catalog.OAuthSettings     { return nil }
func (f fakeService) Actions() []catalog.ActionSpec   { return f.actions }
func (fakeService) Reactions() []catalog.ReactionSpec { return nil }
