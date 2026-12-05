package mcp

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// flatten is a tool's result as the text a chat's transcript holds. A
// file in it is said to be there rather than shown.
func flatten(result Result) string {
	var parts []string
	for _, c := range result.Content {
		switch {
		case c.Type == "text":
			parts = append(parts, c.Text)
		case c.Resource != nil:
			parts = append(parts, fmt.Sprintf("[binary attachment %s, %s — not shown in chat]", c.Resource.URI, c.Resource.MimeType))
		}
	}
	return strings.Join(parts, "\n")
}

// Summary is what a call did, or would do, in a line: for the list of
// what a turn did and for the label of a change waiting to be reviewed.
// result is the tool's answer, "" for a call not made yet. A card that
// was made is named with "(ID: …)", which the chat turns into a link.
func Summary(name string, a args, result string) string {
	var out struct {
		CardID  string   `json:"card_id"`
		Title   string   `json:"title"`
		Updated []string `json:"updated_fields"`
	}
	_ = json.Unmarshal([]byte(result), &out)
	title := a.str("title")
	switch name {
	case "create_card":
		if out.CardID != "" {
			return fmt.Sprintf("Created card '%s' (ID: %s)", firstNonEmpty(out.Title, title), out.CardID)
		}
		return "Create card: " + title
	case "set_card_title":
		return "Title → " + title
	case "configure_card_agent":
		return "Set up the card's agent"
	case "run_card_agent":
		return "Started the card's agent"
	case "set_card_description":
		if a.str("description") == "" {
			return "Cleared the description"
		}
		return "Set the description"
	case "set_card_type":
		return "Type → " + a.str("card_type")
	case "set_card_due_date":
		if due := a.str("due_date"); due != "" {
			return "Due date → " + due
		}
		return "Cleared the due date"
	case "add_card_tags":
		return "Added tags: " + strings.Join(a.strs("tags"), ", ")
	case "remove_card_tags":
		if all, _ := a["all"].(bool); all {
			return "Removed all tags"
		}
		return "Removed tags: " + strings.Join(a.strs("tags"), ", ")
	case "create_card_type":
		return "Created card type: " + a.str("label")
	case "update_card":
		return updateCardSummary(a)
	case "set_card_fields":
		if len(out.Updated) > 0 {
			return "Updated fields: " + strings.Join(out.Updated, ", ")
		}
		fields, _ := a["fields"].(map[string]any)
		return "Set fields: " + strings.Join(sortedKeys(fields), ", ")
	case "add_card_blocks":
		blocks, _ := a["blocks"].([]any)
		labels := make([]string, 0, len(blocks))
		for _, block := range blocks {
			if m, ok := block.(map[string]any); ok {
				labels = append(labels, firstNonEmpty(args(m).str("label"), args(m).str("key")))
			}
		}
		return "Added fields: " + strings.Join(labels, ", ")
	case "add_checklist_items":
		items, _ := a["items"].([]any)
		return fmt.Sprintf("Added %d item(s) to %s", len(items), a.str("checklist"))
	case "pin_card":
		return "Pinned to " + firstNonEmpty(a.str("category"), "a category")
	case "unpin_card":
		return "Unpinned from " + firstNonEmpty(a.str("category"), "a category")
	case "move_card":
		return "Moved to " + firstNonEmpty(a.str("to_category_name"), "another category")
	case "create_category":
		return "Created category: " + a.str("name")
	case "update_project":
		return "Updated the project" + given(a, "name", "description", "icon")
	case "create_project_tag":
		return "Created tag: " + a.str("name")
	case "update_project_tag":
		return "Updated tag " + firstNonEmpty(a.str("tag_name"), a.str("tag_id")) + given(a, "name", "color", "icon")
	case "delete_project_tag":
		return "Deleted tag " + firstNonEmpty(a.str("tag_name"), a.str("tag_id"))
	case "update_category":
		return "Updated category " + firstNonEmpty(a.str("category_name"), a.str("category_id")) + given(a, "name", "description", "icon", "accepted_types")
	case "delete_category":
		return "Deleted category " + firstNonEmpty(a.str("category_name"), a.str("category_id"))
	case "add_card_comment":
		return "Added a comment"
	case "add_card_attachment":
		return "Attached " + firstNonEmpty(a.str("name"), "a file")
	}
	return strings.ReplaceAll(name, "_", " ")
}

// updateCardSummary names what an update_card call changes, block by
// block, so a review reads "Updated Preparation" rather than "update
// card".
func updateCardSummary(a args) string {
	var parts []string
	if title := a.str("title"); title != "" {
		parts = append(parts, "title → "+title)
	}
	if due, ok := a.text("due_date"); ok {
		if due != "" {
			parts = append(parts, "due date → "+due)
		} else {
			parts = append(parts, "cleared the due date")
		}
	}
	if a.has("tags") {
		parts = append(parts, "tags → "+strings.Join(a.strs("tags"), ", "))
	}
	updates, _ := a["updates"].([]any)
	var fields []string
	for _, update := range updates {
		if m, ok := update.(map[string]any); ok {
			if key := args(m).str("key"); key != "" {
				fields = append(fields, key)
			}
		}
	}
	if len(fields) > 0 {
		parts = append(parts, strings.Join(fields, ", "))
	}
	if len(parts) == 0 {
		return "Updated the card"
	}
	return "Updated " + strings.Join(parts, "; ")
}

// given is ": name, icon" for those of keys a call passes, else "".
func given(a args, keys ...string) string {
	var passed []string
	for _, key := range keys {
		if a.has(key) {
			passed = append(passed, strings.ReplaceAll(key, "_", " "))
		}
	}
	if len(passed) == 0 {
		return ""
	}
	return ": " + strings.Join(passed, ", ")
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
