package graph

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// ErrUnreadable is a document the server cannot read (UC-W3 2b): it is never stored (RG23).
var ErrUnreadable = errors.New("graph: unreadable document")

var nodeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// Parse reads a document, such as a stored definition or an imported one. It refuses what the API's schema
// refuses: not JSON, an unknown property, another version, an unknown node type, a bad node id or name.
func Parse(data []byte) (*Graph, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var g Graph
	if err := dec.Decode(&g); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: data after the document", ErrUnreadable)
	}
	if err := g.Readable(); err != nil {
		return nil, err
	}
	return &g, nil
}

// Readable checks the rules of the document's format, which the API's schema also states.
func (g *Graph) Readable() error {
	if g.Version != Version {
		return fmt.Errorf("%w: version %d", ErrUnreadable, g.Version)
	}
	if n := utf8.RuneCountInString(g.Name); n < 1 || n > 100 {
		return fmt.Errorf("%w: name of %d characters", ErrUnreadable, n)
	}
	for _, n := range g.Nodes {
		if !nodeID.MatchString(n.ID) {
			return fmt.Errorf("%w: node id %q", ErrUnreadable, n.ID)
		}
		switch n.Type {
		case TypeTrigger, TypeReaction, TypeCondition:
		default:
			return fmt.Errorf("%w: node %s: unknown type %q", ErrUnreadable, n.ID, n.Type)
		}
	}
	return nil
}
