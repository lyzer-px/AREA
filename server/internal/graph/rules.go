package graph

// Issue is one entry of a workflow's missing or errors list (UC-W3 Statuses). Error is a stable code; the other
// fields point at what is at fault.
type Issue struct {
	Error   string `json:"error,omitempty" doc:"In errors: what is wrong, such as unknown_key or loop"`
	Node    string `json:"node,omitempty"`
	Field   string `json:"field,omitempty"`
	Key     string `json:"key,omitempty" doc:"The key path at fault, such as clock.titel"`
	Service string `json:"service,omitempty" doc:"In missing: a service to connect"`
	Reason  string `json:"reason,omitempty" doc:"In missing: not connected"`
}

// Operators are the comparisons of a test (3.4). is_empty and is_not_empty ignore compare_to.
var Operators = map[string]bool{
	"is": true, "is_not": true, "contains": true, "does_not_contain": true,
	"starts_with": true, "ends_with": true, "is_empty": true, "is_not_empty": true,
}

// ListOperators are the operators a test on a list may use: contains means an element equals compare_to.
var ListOperators = map[string]bool{"contains": true, "does_not_contain": true, "is_empty": true, "is_not_empty": true}

// Check applies the structure rules of UC-W3 (RG23). It stops at the first group that fails, because the later
// rules cannot be checked on a broken graph: the nodes, then loops, then reachability, then joining branches.
func Check(g *Graph) []Issue {
	if p := checkNodes(g); len(p) > 0 {
		return p
	}
	if p := checkLoops(g); len(p) > 0 {
		return p
	}
	if p := checkReachable(g); len(p) > 0 {
		return p
	}
	return checkJoins(g)
}

func checkNodes(g *Graph) []Issue {
	var ps []Issue
	add := func(code, node string) { ps = append(ps, Issue{Error: code, Node: node}) }
	seen := map[string]bool{}
	triggers, conditions := 0, 0
	conditionAfter := map[string]bool{} // conditions a condition leads to
	for _, c := range g.Connections {
		if from, ok := g.Node(c.From); ok && from.Type == TypeCondition {
			conditionAfter[c.To] = true
		}
	}
	for _, n := range g.Nodes {
		if seen[n.ID] {
			add("duplicate_node", n.ID)
		}
		seen[n.ID] = true
		switch n.Type {
		case TypeTrigger:
			if triggers++; triggers == 2 {
				add("trigger_count", n.ID)
			}
		case TypeCondition:
			if conditions++; conditions == 2 {
				if conditionAfter[n.ID] {
					add("condition_after_condition", n.ID)
				} else {
					add("condition_count", n.ID)
				}
			}
			switch {
			case len(n.Tests) == 0:
				add("no_tests", n.ID)
			case n.Match != "all" && n.Match != "any":
				add("bad_match", n.ID)
			}
			for _, t := range n.Tests {
				if !Operators[t.Operator] {
					add("bad_operator", n.ID)
					break
				}
			}
		}
	}
	if triggers == 0 {
		add("trigger_count", "")
	}
	next := map[[2]string]bool{}
	for _, c := range g.Connections {
		from, okFrom := g.Node(c.From)
		to, okTo := g.Node(c.To)
		switch {
		case !okFrom:
			add("unknown_node", c.From)
			continue
		case !okTo:
			add("unknown_node", c.To)
			continue
		case to.Type == TypeTrigger:
			add("connection_into_trigger", to.ID)
		}
		if from.Type == TypeCondition && c.Output != OutputThen && c.Output != OutputElse ||
			from.Type != TypeCondition && c.Output != "" {
			add("bad_output", from.ID)
		}
		k := [2]string{c.From, c.Output}
		if next[k] {
			add("two_next", from.ID)
		}
		next[k] = true
	}
	return ps
}

// checkLoops follows each node's connections: on a graph checkNodes accepts, a walk that comes back to a node it
// passed is a loop.
func checkLoops(g *Graph) []Issue {
	const (
		unseen = iota
		onPath
		done
	)
	state := map[string]int{}
	var loop string
	var visit func(id string) bool
	visit = func(id string) bool {
		switch state[id] {
		case onPath:
			loop = id
			return true
		case done:
			return false
		}
		state[id] = onPath
		for _, c := range g.Connections {
			if c.From == id && visit(c.To) {
				return true
			}
		}
		state[id] = done
		return false
	}
	for _, n := range g.Nodes {
		if visit(n.ID) {
			return []Issue{{Error: "loop", Node: loop}}
		}
	}
	return nil
}

func checkReachable(g *Graph) []Issue {
	reached := map[string]bool{}
	for todo := []string{g.Trigger().ID}; len(todo) > 0; {
		id := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if reached[id] {
			continue
		}
		reached[id] = true
		for _, c := range g.Connections {
			if c.From == id {
				todo = append(todo, c.To)
			}
		}
	}
	var ps []Issue
	for _, n := range g.Nodes {
		if !reached[n.ID] {
			ps = append(ps, Issue{Error: "unreachable", Node: n.ID})
		}
	}
	return ps
}

// checkJoins refuses a node reached by two connections: on a reachable graph with no loop, only the two branches
// of the condition can meet.
func checkJoins(g *Graph) []Issue {
	into := map[string]int{}
	var ps []Issue
	for _, c := range g.Connections {
		if into[c.To]++; into[c.To] == 2 {
			ps = append(ps, Issue{Error: "branches_join", Node: c.To})
		}
	}
	return ps
}
