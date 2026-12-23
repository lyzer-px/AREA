package usecases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
	"github.com/lyzer-px/AREA/server/internal/models"
)

// Checker runs the checks of UC-W3 on a workflow, for one user, and sets its status (RG20).
type Checker struct {
	registry *catalog.Registry
	subs     UserSubscriptions
}

// NewChecker returns the checker of the services in registry.
func NewChecker(registry *catalog.Registry, subs UserSubscriptions) *Checker {
	return &Checker{registry: registry, subs: subs}
}

// Result is a workflow's status and what makes it so. Missing and Errors are never nil.
type Result struct {
	Status  string
	Missing []graph.Issue
	Errors  []graph.Issue
}

// Check finds every problem of g, in the order of UC-W3: the structure rules, then each node against the
// catalogue, each key path against the keys the nodes before it publish, each service's own check of its
// fields, and finally what is missing. A broken structure stops the rest: the paths cannot be followed.
func (c *Checker) Check(ctx context.Context, userID uuid.UUID, g *graph.Graph) (Result, error) {
	r := Result{Missing: []graph.Issue{}, Errors: []graph.Issue{}}
	if ps := graph.Check(g); len(ps) > 0 {
		r.Errors = append(r.Errors, ps...)
		r.Status = models.WorkflowInvalid
		return r, nil
	}
	var services []string // the services to connect, in the order of the nodes
	for i := range g.Nodes {
		n := &g.Nodes[i]
		if n.Type == graph.TypeCondition {
			c.checkTests(g, n, &r)
			continue
		}
		fields, check, ok := c.specOf(n, &r)
		if !ok {
			continue
		}
		before := len(r.Missing) + len(r.Errors)
		c.checkFields(g, n, fields, &r)
		if check != nil && len(r.Missing)+len(r.Errors) == before {
			if err := check(catalog.Values(n.Fields)); err != nil {
				var fe *catalog.FieldError
				if !errors.As(err, &fe) {
					return r, fmt.Errorf("checking %s.%s%s: %w", n.Service, n.Action, n.Reaction, err)
				}
				r.Errors = append(r.Errors, graph.Issue{Error: fe.Reason, Node: n.ID, Field: fe.Field})
			}
		}
		if !slices.Contains(services, n.Service) {
			services = append(services, n.Service)
		}
	}
	if err := c.checkConnected(ctx, userID, services, &r); err != nil {
		return r, err
	}
	switch {
	case len(r.Errors) > 0:
		r.Status = models.WorkflowInvalid
	case len(r.Missing) > 0:
		r.Status = models.WorkflowDraft
	default:
		r.Status = models.WorkflowComplete
	}
	return r, nil
}

// specOf finds the catalogue's fields of a trigger or a reaction, and the service's own check of them (nil: none), or
// records why it cannot.
func (c *Checker) specOf(n *graph.Node, r *Result) (fields []catalog.FieldSpec, check func(catalog.Values) error, ok bool) {
	if _, ok := c.registry.Service(n.Service); !ok {
		r.Errors = append(r.Errors, graph.Issue{Error: "unknown_service", Node: n.ID})
		return nil, nil, false
	}
	if n.Type == graph.TypeTrigger {
		a, ok := c.registry.Action(n.Service, n.Action)
		if !ok {
			r.Errors = append(r.Errors, graph.Issue{Error: "unknown_action", Node: n.ID})
		}
		return a.Fields, a.Check, ok
	}
	re, ok := c.registry.Reaction(n.Service, n.Reaction)
	if !ok {
		r.Errors = append(r.Errors, graph.Issue{Error: "unknown_reaction", Node: n.ID})
	}
	if re.Wait != nil {
		check = func(v catalog.Values) error { _, err := re.Wait(v); return err }
	}
	return re.Fields, check, ok
}

// checkFields checks each field of n: known, of its type and options, its key paths, and filled when required.
func (c *Checker) checkFields(g *graph.Graph, n *graph.Node, specs []catalog.FieldSpec, r *Result) {
	for _, name := range sortedKeys(n.Fields) {
		if !slices.ContainsFunc(specs, func(s catalog.FieldSpec) bool { return s.Name == name }) {
			r.Errors = append(r.Errors, graph.Issue{Error: "unknown_field", Node: n.ID, Field: name})
		}
	}
	for _, spec := range specs {
		v, set := n.Fields[spec.Name]
		if !set || isEmpty(v) {
			if spec.Required {
				r.Missing = append(r.Missing, graph.Issue{Node: n.ID, Field: spec.Name})
			}
			continue
		}
		if !hasType(v, spec.Type) {
			r.Errors = append(r.Errors, graph.Issue{Error: "wrong_type", Node: n.ID, Field: spec.Name})
			continue
		}
		if s, ok := v.(string); ok && spec.Options != nil && !slices.Contains(spec.Options, s) {
			r.Errors = append(r.Errors, graph.Issue{Error: "unknown_option", Node: n.ID, Field: spec.Name})
			continue
		}
		texts, _ := v.([]string)
		if s, ok := v.(string); ok {
			texts = []string{s}
		}
		for _, text := range texts {
			c.checkPaths(g, n, spec.Name, text, false, "", r)
		}
	}
}

// checkTests checks the key paths of a condition's tests. A list key must be the whole value of a test, with a
// list operator (3.4).
func (c *Checker) checkTests(g *graph.Graph, n *graph.Node, r *Result) {
	for i, t := range n.Tests {
		c.checkPaths(g, n, fmt.Sprintf("tests[%d].value", i), t.Value, true, t.Operator, r)
		c.checkPaths(g, n, fmt.Sprintf("tests[%d].compare_to", i), t.CompareTo, false, "", r)
	}
}

// checkPaths checks each key path of text names a key published by a node before n. inTest says text is a test's
// value, compared with operator.
func (c *Checker) checkPaths(g *graph.Graph, n *graph.Node, field, text string, inTest bool, operator string, r *Result) {
	paths, err := graph.KeyPaths(text)
	if err != nil {
		r.Errors = append(r.Errors, graph.Issue{Error: "bad_key_path", Node: n.ID, Field: field})
		return
	}
	before := g.Before(n.ID)
	for _, kp := range paths {
		typ, ok := c.published(before, kp)
		if !ok {
			r.Errors = append(r.Errors, graph.Issue{Error: "unknown_key", Node: n.ID, Field: field, Key: kp.Path()})
			continue
		}
		wholeListTest := inTest && strings.TrimSpace(text) == kp.Raw && graph.ListOperators[operator]
		if typ == catalog.StringList && (strings.HasSuffix(field, ".compare_to") || inTest && !wholeListTest) {
			r.Errors = append(r.Errors, graph.Issue{Error: "list_operator", Node: n.ID, Field: field, Key: kp.Path()})
		}
	}
}

// published finds the type of the key kp names, among the keys the nodes before publish.
func (c *Checker) published(before []*graph.Node, kp graph.KeyPath) (catalog.ValueType, bool) {
	for _, b := range before {
		if b.ID != kp.Node {
			continue
		}
		var keys []catalog.KeySpec
		switch b.Type {
		case graph.TypeTrigger:
			a, _ := c.registry.Action(b.Service, b.Action)
			keys = a.Publishes
		case graph.TypeReaction:
			re, _ := c.registry.Reaction(b.Service, b.Reaction)
			keys = re.Publishes
		}
		for _, k := range keys {
			if k.Key == kp.Key {
				return k.Type, true
			}
		}
	}
	return "", false
}

// checkConnected lists each service with an account the user has not connected. A service with no account, such
// as the time block, is always connected.
func (c *Checker) checkConnected(ctx context.Context, userID uuid.UUID, services []string, r *Result) error {
	var subs map[string]models.Subscription
	for _, id := range services {
		s, _ := c.registry.Service(id)
		if s.OAuth() == nil {
			continue
		}
		if subs == nil {
			var err error
			if subs, err = c.subs.ByUser(ctx, userID); err != nil {
				return err
			}
		}
		if _, ok := subs[id]; !ok {
			r.Missing = append(r.Missing, graph.Issue{Service: id, Reason: "not connected"})
		}
	}
	return nil
}

func isEmpty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []string:
		return len(v) == 0
	}
	return false
}

func hasType(v any, t catalog.ValueType) bool {
	switch v.(type) {
	case string:
		return t == catalog.String
	case int64:
		return t == catalog.Integer
	case []string:
		return t == catalog.StringList
	}
	return false
}

func sortedKeys(f graph.Fields) []string {
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
