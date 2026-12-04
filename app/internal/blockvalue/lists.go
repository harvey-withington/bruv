package blockvalue

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// coerceChecklist converts []any of strings, []any of {id?, text, done}
// maps, or a single newline-separated string into [{id, text, done}]. A
// supplied id is kept — items are ID-keyed state (a rewrite of the list
// must not orphan whatever refers to an item); only new items get one.
func coerceChecklist(val any) []map[string]any {
	var items []map[string]any
	add := func(id, text string, done bool) {
		if id == "" {
			id = fmt.Sprintf("cli-%s", uuid.New().String()[:8])
		}
		items = append(items, map[string]any{"id": id, "text": text, "done": done})
	}
	switch v := val.(type) {
	case []any:
		for _, item := range v {
			switch it := item.(type) {
			case string:
				if it != "" {
					add("", it, false)
				}
			case map[string]any:
				text, _ := it["text"].(string)
				if text == "" {
					continue
				}
				done, _ := it["done"].(bool)
				add(itemID(it), text, done)
			}
		}
	case string:
		for _, line := range strings.Split(v, "\n") {
			line = stripListPrefix(line)
			if line != "" {
				add("", line, false)
			}
		}
	}
	if items == nil {
		items = []map[string]any{}
	}
	return items
}

// coerceList converts []any of strings, []any of {id?, text} maps, or a
// single newline-separated string into [{id, text}]. This is the fix for
// the bug where agent `update_self` was writing plain strings directly to
// list blocks, which the frontend renderer couldn't parse. A supplied id
// is kept, as for checklists.
func coerceList(val any) []map[string]any {
	var items []map[string]any
	add := func(id, text string) {
		if id == "" {
			id = fmt.Sprintf("li-%s", uuid.New().String()[:8])
		}
		items = append(items, map[string]any{"id": id, "text": text})
	}
	switch v := val.(type) {
	case []any:
		for _, item := range v {
			switch it := item.(type) {
			case string:
				if it != "" {
					add("", it)
				}
			case map[string]any:
				if text, ok := it["text"].(string); ok && text != "" {
					add(itemID(it), text)
				}
			}
		}
	case string:
		// Fallback for LLMs that send a formatted string instead of an
		// array. Newline-split and strip markdown bullets so the result
		// is a clean list.
		for _, line := range strings.Split(v, "\n") {
			line = stripListPrefix(line)
			if line != "" {
				add("", line)
			}
		}
	}
	if items == nil {
		items = []map[string]any{}
	}
	return items
}

// itemID is a list/checklist item's supplied id, or "".
func itemID(item map[string]any) string {
	id, _ := item["id"].(string)
	return strings.TrimSpace(id)
}

// stripListPrefix normalises a single line by trimming whitespace and
// removing leading markdown list markers like "- ", "* ", "• ", or
// "1. " / "2) ". Shared by coerceList and coerceChecklist.
func stripListPrefix(line string) string {
	line = strings.TrimSpace(line)
	// Numbered prefix: "1. " or "12) "
	if len(line) > 0 && line[0] >= '0' && line[0] <= '9' {
		for i := 0; i < len(line); i++ {
			c := line[i]
			if c >= '0' && c <= '9' {
				continue
			}
			if (c == '.' || c == ')') && i+1 < len(line) && line[i+1] == ' ' {
				line = strings.TrimSpace(line[i+2:])
			}
			break
		}
	}
	line = strings.TrimPrefix(line, "- ")
	line = strings.TrimPrefix(line, "* ")
	line = strings.TrimPrefix(line, "• ")
	return strings.TrimSpace(line)
}
