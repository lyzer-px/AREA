package engine

import (
	"slices"
	"strings"

	"github.com/lyzer-px/AREA/server/internal/graph"
)

// evaluate gives the branch a condition follows: then when its tests pass, combined with all or any (UC-W1).
func (x *Execution) evaluate(n *graph.Node) string {
	anyOf := n.Match == "any"
	for _, t := range n.Tests {
		if x.test(t) == anyOf {
			return branch(anyOf)
		}
	}
	return branch(!anyOf)
}

func branch(pass bool) string {
	if pass {
		return graph.OutputThen
	}
	return graph.OutputElse
}

// test compares one test's value, as the comparison rules of UC-W2 say. A missing value is the empty text.
func (x *Execution) test(t graph.Test) bool {
	compareTo, _ := x.resolve(t.CompareTo, "compare_to", false)
	if paths, err := graph.KeyPaths(t.Value); err == nil && len(paths) == 1 && strings.TrimSpace(t.Value) == paths[0].Raw {
		if list, ok := x.values[paths[0].Node][paths[0].Key].([]string); ok && graph.ListOperators[t.Operator] {
			return compareList(list, t.Operator, compareTo)
		}
	}
	value, _ := x.resolve(t.Value, "value", false)
	return compareText(value, t.Operator, compareTo)
}

// compareText is exact and case-sensitive.
func compareText(v, op, to string) bool {
	switch op {
	case "is":
		return v == to
	case "is_not":
		return v != to
	case "contains":
		return strings.Contains(v, to)
	case "does_not_contain":
		return !strings.Contains(v, to)
	case "starts_with":
		return strings.HasPrefix(v, to)
	case "ends_with":
		return strings.HasSuffix(v, to)
	case "is_empty":
		return v == ""
	case "is_not_empty":
		return v != ""
	}
	return false
}

// compareList works on the elements: contains means one element equals to exactly.
func compareList(v []string, op, to string) bool {
	switch op {
	case "contains":
		return slices.Contains(v, to)
	case "does_not_contain":
		return !slices.Contains(v, to)
	case "is_empty":
		return len(v) == 0
	case "is_not_empty":
		return len(v) > 0
	}
	return false
}
