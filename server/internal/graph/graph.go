// Package graph is the workflow document (ADR 0016, UC-W1): flat nodes and the connections between them, and the
// structure rules of UC-W3. It reads the document only; the catalogue and the user are the Checker's (3.4).
package graph

import (
	"bytes"
	"encoding/json"
)

// Version is the only version of the document this server reads.
const Version = 1

// The node types.
const (
	TypeTrigger   = "trigger"
	TypeReaction  = "reaction"
	TypeCondition = "condition"
)

// The outputs of a condition.
const (
	OutputThen = "then"
	OutputElse = "else"
)

// Graph is one workflow's document.
type Graph struct {
	Version     int          `json:"version" enum:"1" doc:"The document format, 1"`
	Name        string       `json:"name" minLength:"1" maxLength:"100"`
	Nodes       []Node       `json:"nodes"`
	Connections []Connection `json:"connections"`
}

// Node is a trigger, a reaction or a condition: one object with a type field.
type Node struct {
	ID                string `json:"id" pattern:"^[A-Za-z0-9_-]{1,32}$" doc:"Unique in the workflow; key paths name it"`
	Type              string `json:"type" enum:"trigger,reaction,condition"`
	Service           string `json:"service,omitempty" maxLength:"32" doc:"Trigger and reaction"`
	Action            string `json:"action,omitempty" maxLength:"64" doc:"Trigger"`
	Reaction          string `json:"reaction,omitempty" maxLength:"64" doc:"Reaction"`
	Fields            Fields `json:"fields,omitempty" doc:"Trigger and reaction: the values of the catalogue's fields"`
	ContinueOnFailure bool   `json:"continue_on_failure,omitempty" doc:"Reaction: a failure does not stop the run"`
	Match             string `json:"match,omitempty" doc:"Condition: all or any"`
	Tests             []Test `json:"tests,omitempty" doc:"Condition"`
}

// Test compares a value, usually a key path, with another (3.4).
type Test struct {
	Value     string `json:"value"`
	Operator  string `json:"operator"`
	CompareTo string `json:"compare_to,omitempty"`
}

// Connection leads from one node to the next. Output is then or else from a condition, empty otherwise.
type Connection struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Output string `json:"output,omitempty"`
}

// Fields holds a node's field values. A whole number is read as an int64, a list of texts as a []string.
type Fields map[string]any

// UnmarshalJSON keeps whole numbers exact, as the services expect them.
func (f *Fields) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	if raw == nil {
		*f = nil
		return nil
	}
	out := make(Fields, len(raw))
	for k, v := range raw {
		out[k] = normalize(v)
	}
	*f = out
	return nil
}

func normalize(v any) any {
	switch v := v.(type) {
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		f, _ := v.Float64()
		return f
	case []any:
		texts := make([]string, 0, len(v))
		for _, e := range v {
			s, ok := e.(string)
			if !ok {
				return v
			}
			texts = append(texts, s)
		}
		return texts
	}
	return v
}

// Node finds a node by id.
func (g *Graph) Node(id string) (*Node, bool) {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i], true
		}
	}
	return nil, false
}

// Trigger is the trigger node. Check guarantees there is exactly one.
func (g *Graph) Trigger() *Node {
	for i := range g.Nodes {
		if g.Nodes[i].Type == TypeTrigger {
			return &g.Nodes[i]
		}
	}
	return nil
}

// Next lists the nodes after id for output ("" from a trigger or a reaction): one per branch, none at the end.
func (g *Graph) Next(id, output string) []*Node {
	var next []*Node
	for _, c := range g.Connections {
		if c.From == id && c.Output == output {
			if n, ok := g.Node(c.To); ok {
				next = append(next, n)
			}
		}
	}
	return next
}

// Before lists the nodes the connections pass through before id, nearest first. On a graph Check accepts, each
// node has at most one connection leading to it.
func (g *Graph) Before(id string) []*Node {
	var before []*Node
	seen := map[string]bool{id: true}
	for cur := id; ; {
		prev := ""
		for _, c := range g.Connections {
			if c.To == cur {
				prev = c.From
				break
			}
		}
		n, ok := g.Node(prev)
		if !ok || seen[prev] {
			return before
		}
		seen[prev] = true
		before = append(before, n)
		cur = prev
	}
}
