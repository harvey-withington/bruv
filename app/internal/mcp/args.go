package mcp

import (
	"encoding/json"
	"strings"
)

// args is a tool call's arguments, as the model sent them.
type args map[string]any

// str is a string argument, trimmed; "" when absent or not a string.
func (a args) str(key string) string {
	s, _ := a[key].(string)
	return strings.TrimSpace(s)
}

// text is a string argument as it was sent, and whether one was sent: an
// empty string can be a value (it clears a description).
func (a args) text(key string) (string, bool) {
	s, ok := a[key].(string)
	return s, ok
}

// has reports whether the argument was sent at all.
func (a args) has(key string) bool {
	_, ok := a[key]
	return ok
}

// integer is an integer argument, or def. JSON numbers arrive as float64.
func (a args) integer(key string, def int) int {
	switch v := a[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	}
	return def
}

// strs is an array-of-strings argument: trimmed, the empty ones dropped.
func (a args) strs(key string) []string {
	raw, _ := a[key].([]any)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

// location reads the brand, stream, project and category arguments.
func (a args) location() location {
	return location{brand: a.str("brand"), stream: a.str("stream"), project: a.str("project"), category: a.str("category")}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
