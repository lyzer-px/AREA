package graph

import (
	"errors"
	"reflect"
	"testing"
)

// demo is the MVP workflow: a time block, a message, a condition, a second message.
func demo() *Graph {
	return &Graph{Version: 1, Name: "Saturday ping",
		Nodes: []Node{
			{ID: "clock", Type: TypeTrigger, Service: "timeblock", Action: "every", Fields: Fields{"value": int64(1), "unit": "days"}},
			{ID: "ping", Type: TypeReaction, Service: "discord", Reaction: "send_message", Fields: Fields{"text": "It is {{ clock.time }}"}},
			{ID: "sat", Type: TypeCondition, Match: "all", Tests: []Test{{Value: "{{ clock.weekday }}", Operator: "is", CompareTo: "saturday"}}},
			{ID: "weekend", Type: TypeReaction, Service: "discord", Reaction: "send_message", Fields: Fields{"text": "Weekend!"}},
		},
		Connections: []Connection{{From: "clock", To: "ping"}, {From: "ping", To: "sat"}, {From: "sat", To: "weekend", Output: OutputThen}},
	}
}

func TestCheckDemo(t *testing.T) {
	g := demo()
	if p := Check(g); p != nil {
		t.Fatalf("problems %v", p)
	}
	if g.Trigger().ID != "clock" || g.Next("sat", OutputThen).ID != "weekend" || g.Next("sat", OutputElse) != nil {
		t.Error("Trigger or Next")
	}
	var before []string
	for _, n := range g.Before("weekend") {
		before = append(before, n.ID)
	}
	if !reflect.DeepEqual(before, []string{"sat", "ping", "clock"}) {
		t.Errorf("Before = %v", before)
	}
}

// Case 2: each structure rule broken once gives one problem, naming the rule and the node.
func TestCheckRules(t *testing.T) {
	reaction := func(id string) Node {
		return Node{ID: id, Type: TypeReaction, Service: "discord", Reaction: "send_message"}
	}
	tests := []struct {
		name   string
		change func(g *Graph)
		want   Issue
	}{
		{"two triggers", func(g *Graph) {
			g.Nodes = append(g.Nodes, Node{ID: "clock2", Type: TypeTrigger})
		}, Issue{Error: "trigger_count", Node: "clock2"}},
		{"no trigger", func(g *Graph) {
			g.Nodes[0].Type = TypeReaction
		}, Issue{Error: "trigger_count"}},
		{"a connection into the trigger", func(g *Graph) {
			g.Connections = append(g.Connections, Connection{From: "weekend", To: "clock"})
		}, Issue{Error: "connection_into_trigger", Node: "clock"}},
		{"a connection to an unknown node", func(g *Graph) {
			g.Connections = append(g.Connections, Connection{From: "weekend", To: "ghost"})
		}, Issue{Error: "unknown_node", Node: "ghost"}},
		{"a loop", func(g *Graph) {
			g.Nodes = append(g.Nodes, reaction("a"))
			g.Connections = append(g.Connections, Connection{From: "weekend", To: "a"}, Connection{From: "a", To: "ping"})
		}, Issue{Error: "loop", Node: "ping"}},
		{"two next nodes", func(g *Graph) {
			g.Nodes = append(g.Nodes, reaction("a"))
			g.Connections = append(g.Connections, Connection{From: "clock", To: "a"})
		}, Issue{Error: "two_next", Node: "clock"}},
		{"two conditions", func(g *Graph) {
			g.Nodes = append(g.Nodes, Node{ID: "c2", Type: TypeCondition, Match: "any", Tests: g.Nodes[2].Tests})
			g.Connections = append(g.Connections, Connection{From: "weekend", To: "c2"})
		}, Issue{Error: "condition_count", Node: "c2"}},
		{"a condition after a condition", func(g *Graph) {
			g.Nodes = append(g.Nodes, Node{ID: "c2", Type: TypeCondition, Match: "any", Tests: g.Nodes[2].Tests})
			g.Connections = append(g.Connections, Connection{From: "sat", To: "c2", Output: OutputElse})
		}, Issue{Error: "condition_after_condition", Node: "c2"}},
		{"branches that join", func(g *Graph) {
			g.Nodes = append(g.Nodes, reaction("weekday"), reaction("end"))
			g.Connections = append(g.Connections, Connection{From: "sat", To: "weekday", Output: OutputElse},
				Connection{From: "weekend", To: "end"}, Connection{From: "weekday", To: "end"})
		}, Issue{Error: "branches_join", Node: "end"}},
		{"an unreachable node", func(g *Graph) {
			g.Nodes = append(g.Nodes, reaction("alone"))
		}, Issue{Error: "unreachable", Node: "alone"}},
		{"a condition with no test", func(g *Graph) {
			g.Nodes[2].Tests = nil
		}, Issue{Error: "no_tests", Node: "sat"}},
		{"match most", func(g *Graph) {
			g.Nodes[2].Match = "most"
		}, Issue{Error: "bad_match", Node: "sat"}},
		{"operator regex", func(g *Graph) {
			g.Nodes[2].Tests[0].Operator = "regex"
		}, Issue{Error: "bad_operator", Node: "sat"}},
		{"an output from a reaction", func(g *Graph) {
			g.Connections[0].Output = OutputThen
		}, Issue{Error: "bad_output", Node: "clock"}},
		{"a condition output maybe", func(g *Graph) {
			g.Connections[2].Output = "maybe"
		}, Issue{Error: "bad_output", Node: "sat"}},
		{"two nodes with one id", func(g *Graph) {
			g.Nodes = append(g.Nodes, reaction("ping"))
		}, Issue{Error: "duplicate_node", Node: "ping"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := demo()
			tc.change(g)
			if got := Check(g); !reflect.DeepEqual(got, []Issue{tc.want}) {
				t.Errorf("Check = %v, want %v", got, tc.want)
			}
		})
	}
}

// Cases 4 and 5: key paths are read, never evaluated.
func TestKeyPaths(t *testing.T) {
	tests := []struct {
		text string
		want []KeyPath
		err  bool
	}{
		{"no path", nil, false},
		{"It is {{ clock.time }} on {{clock.weekday}}", []KeyPath{
			{Raw: "{{ clock.time }}", Node: "clock", Key: "time"},
			{Raw: "{{clock.weekday}}", Node: "clock", Key: "weekday"}}, false},
		{`{{ clock.weekday ?? "nobody" }}`, []KeyPath{
			{Raw: `{{ clock.weekday ?? "nobody" }}`, Node: "clock", Key: "weekday", Default: "nobody", HasDefault: true}}, false},
		{`{{ a.b ?? "say \"hi\" \\ o" }}`, []KeyPath{
			{Raw: `{{ a.b ?? "say \"hi\" \\ o" }}`, Node: "a", Key: "b", Default: `say "hi" \ o`, HasDefault: true}}, false},
		{`{{ issue.user.login }}`, []KeyPath{{Raw: `{{ issue.user.login }}`, Node: "issue", Key: "user.login"}}, false},
		{`{{ clock.weekday ?? nobody }}`, nil, true},
		{`{{ clock.weekday ?? "a"b" }}`, nil, true},
		{`{{ exec("rm") }}`, nil, true},
		{`{{ clock.weekday | upper }}`, nil, true},
		{`{{ clock }}`, nil, true},
		{`{{ clock. }}`, nil, true},
		{`{{ }}`, nil, true},
		{`{{ clock.time`, nil, true},
	}
	for _, tc := range tests {
		got, err := KeyPaths(tc.text)
		if tc.err {
			if !errors.Is(err, ErrBadKeyPath) {
				t.Errorf("%q: error %v, want ErrBadKeyPath", tc.text, err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %+v, %v, want %+v", tc.text, got, err, tc.want)
		}
	}
}

// Case 7, as read from bytes: refused, never stored.
func TestParse(t *testing.T) {
	g, err := Parse([]byte(`{"version":1,"name":"n","nodes":[{"id":"c","type":"trigger","fields":{"value":5,"x":1.5,"l":["a"]}}],"connections":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if f := g.Nodes[0].Fields; f["value"] != int64(5) || f["x"] != 1.5 || !reflect.DeepEqual(f["l"], []string{"a"}) {
		t.Errorf("fields = %#v", f)
	}
	for _, doc := range []string{
		`not json`,
		`{"version":2,"name":"n","nodes":[],"connections":[]}`,
		`{"version":1,"name":"n","nodes":[{"id":"c","type":"loop"}],"connections":[]}`,
		`{"version":1,"name":"n","nodes":[{"id":"a.b","type":"trigger"}],"connections":[]}`,
		`{"version":1,"name":"","nodes":[],"connections":[]}`,
		`{"version":1,"name":"n","nodes":[{"id":"c","type":"condition","tests":[{"value":"x","operator":"is","compare_to":5}]}],"connections":[]}`,
		`{"version":1,"name":"n","nodes":[],"connections":[],"extra":true}`,
	} {
		if _, err := Parse([]byte(doc)); !errors.Is(err, ErrUnreadable) {
			t.Errorf("%s: error %v, want ErrUnreadable", doc, err)
		}
	}
}
