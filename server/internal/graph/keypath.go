package graph

import (
	"errors"
	"strings"
)

// KeyPath is one {{ node.key }} or {{ node.key ?? "default" }} of a text (UC-W2). It is read, never evaluated (B12).
type KeyPath struct {
	Raw        string // as written, braces included
	Node       string
	Key        string // everything after the node's id and the first dot
	Default    string
	HasDefault bool
}

// Path is node.key.
func (k KeyPath) Path() string { return k.Node + "." + k.Key }

// ErrBadKeyPath is text between {{ and }} that is not a key path with an optional quoted default.
var ErrBadKeyPath = errors.New("graph: bad key path")

// KeyPaths finds the key paths of text, in order. Anything else between the braces is ErrBadKeyPath, as is a {{
// with no }}.
func KeyPaths(text string) ([]KeyPath, error) {
	var out []KeyPath
	for {
		start := strings.Index(text, "{{")
		if start < 0 {
			return out, nil
		}
		end := strings.Index(text[start:], "}}")
		if end < 0 {
			return out, ErrBadKeyPath
		}
		raw := text[start : start+end+2]
		kp, err := parseKeyPath(raw[2 : len(raw)-2])
		if err != nil {
			return out, err
		}
		kp.Raw = raw
		out = append(out, kp)
		text = text[start+end+2:]
	}
}

// parseKeyPath reads `node.key` or `node.key ?? "default"`, spaces allowed around each part.
func parseKeyPath(s string) (KeyPath, error) {
	var kp KeyPath
	path, def, hasDefault := strings.Cut(s, "??")
	path = strings.TrimSpace(path)
	node, key, ok := strings.Cut(path, ".")
	if !ok || !nodeID.MatchString(node) || !validKey(key) {
		return kp, ErrBadKeyPath
	}
	kp.Node, kp.Key = node, key
	if hasDefault {
		d, err := quoted(strings.TrimSpace(def))
		if err != nil {
			return kp, err
		}
		kp.Default, kp.HasDefault = d, true
	}
	return kp, nil
}

// validKey allows letters, digits, _ and dots between them, as the catalogue's keys are written.
func validKey(key string) bool {
	if key == "" || strings.HasPrefix(key, ".") || strings.HasSuffix(key, ".") || strings.Contains(key, "..") {
		return false
	}
	for _, r := range key {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '.' {
			return false
		}
	}
	return true
}

// quoted reads "text", where \" and \\ stand for " and \.
func quoted(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", ErrBadKeyPath
	}
	var b strings.Builder
	for i := 1; i < len(s)-1; i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s)-1 && (s[i+1] == '"' || s[i+1] == '\\'):
			b.WriteByte(s[i+1])
			i++
		case c == '"' || c == '\\':
			return "", ErrBadKeyPath
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}
