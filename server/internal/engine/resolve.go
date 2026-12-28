package engine

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/graph"
)

// resolveFields gives n's fields with each key path replaced (UC-W2). A text field and each text of a list field
// are resolved; a number is passed as it is.
func (x *Execution) resolveFields(n *graph.Node, specs []catalog.FieldSpec) (catalog.Values, error) {
	in := catalog.Values{}
	for _, spec := range specs {
		switch v := n.Fields[spec.Name].(type) {
		case nil:
		case string:
			s, err := x.resolve(v, spec.Name, spec.Required)
			if err != nil {
				return nil, err
			}
			in[spec.Name] = s
		case []string:
			out := make([]string, len(v))
			for i, text := range v {
				s, err := x.resolve(text, spec.Name, spec.Required)
				if err != nil {
					return nil, err
				}
				out[i] = s
			}
			in[spec.Name] = out
		default:
			in[spec.Name] = v
		}
	}
	return in, nil
}

// resolve replaces each key path of text, in one pass over the text as written: a value that holds {{ }} is
// inserted as it is, never resolved again (B12). A missing value takes the default, else nothing in an optional
// field; in a required field it is an error naming the key path.
func (x *Execution) resolve(text, field string, required bool) (string, error) {
	paths, err := graph.KeyPaths(text)
	if err != nil {
		return "", fmt.Errorf("the field %s has a malformed key path", field)
	}
	var b strings.Builder
	rest := text
	for _, kp := range paths {
		i := strings.Index(rest, kp.Raw)
		b.WriteString(rest[:i])
		rest = rest[i+len(kp.Raw):]
		v, ok := x.lookup(kp)
		switch {
		case ok:
			b.WriteString(format(v))
		case kp.HasDefault:
			b.WriteString(kp.Default)
		case required:
			return "", fmt.Errorf("no value for {{ %s }} in the field %s", kp.Path(), field)
		}
	}
	b.WriteString(rest)
	return b.String(), nil
}

// lookup finds the value kp names. A key that is absent or null is missing (UC-W2).
func (x *Execution) lookup(kp graph.KeyPath) (any, bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	v, ok := x.values[kp.Node][kp.Key]
	return v, ok && v != nil
}

// format writes a value as text: a number in decimal, a list as its elements joined with ", " (UC-W2).
func format(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case []string:
		return strings.Join(v, ", ")
	}
	return fmt.Sprint(v)
}
