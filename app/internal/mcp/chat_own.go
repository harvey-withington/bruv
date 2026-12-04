package mcp

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// The tools only a chat has. A chat about a card gets three that act on
// that card without naming it (set_fields, add_field, suggest_pin); a
// chat about a project gets two that change many cards in one call
// (add_tags_to_cards, update_cards). Each is made of the board tools, so
// what they change is checked and logged the same way.

const (
	toolSetFields    = "set_fields"
	toolUpdateBlocks = "update_blocks" // set_fields by the name older prompts taught
	toolAddField     = "add_field"
	toolSuggestPin   = "suggest_pin"
	toolTagCards     = "add_tags_to_cards"
	toolUpdateCards  = "update_cards"
)

// addFieldTypes is the kinds of field add_field makes: the ones a model
// can fill from what was said. Richer blocks need settings it can't give.
var addFieldTypes = []any{"text", "list", "checklist", "checkbox", "number", "date", "url"}

func isOwnTool(name string) bool {
	switch name {
	case toolSetFields, toolUpdateBlocks, toolAddField, toolSuggestPin, toolTagCards, toolUpdateCards:
		return true
	}
	return false
}

// cardChatDefinitions is the tools of a chat about a card. suggest_pin is
// offered only while the card is filed nowhere.
func cardChatDefinitions(unfiled bool, categoryIDs []any, askConfidence bool) []llm.ToolDef {
	defs := []llm.ToolDef{
		{
			Name:        toolSetFields,
			Description: "Fill in one or more field values on the card. Each entry maps a field key (like 'description', 'priority', 'notes') to its new value. ALWAYS call this after set_card_type to populate the fields with real content.",
			Parameters: object(map[string]any{
				"fields": map[string]any{"type": "object", "description": "Map of field key to new value. Use strings for text/select fields, numbers for number fields, booleans for checkbox fields."},
			}, "fields"),
		},
		{
			Name:        toolAddField,
			Description: "Add a new field to the card. Use this when the user asks for a field that does not already exist (e.g. a checklist, extra notes, a checkbox). If the user described what should go in the field, ALWAYS pass the `value` parameter in this same call — never split into add_field followed by set_fields to fill it in, that leaves the field empty if you forget the follow-up. Only omit `value` if the user explicitly wants an empty field to fill in themselves.",
			Parameters: object(map[string]any{
				"key":        str("Machine-friendly key for the field, e.g. 'characters', 'todo', 'links'. Must be lowercase with underscores, no spaces."),
				"label":      str("Human-readable label, e.g. 'Characters', 'To-Do List', 'Reference Links'."),
				"field_type": map[string]any{"type": "string", "enum": addFieldTypes, "description": "The type of field to add. Use 'text' for freeform text, 'list' for plain bullet points (dot points, no checkboxes), 'checklist' for a list of items with checkboxes, 'checkbox' for a boolean toggle, 'number' for numeric values, 'date' for dates, 'url' for links."},
				"value":      map[string]any{"description": "Initial value for the field. REQUIRED when the user described what should go in the field — do not defer it to a follow-up call. For text: a string. For list and checklist: an array of strings. For checkbox: a boolean. For number: a number. For date: a YYYY-MM-DD string. Only omit if the user explicitly wants an empty field."},
			}, "key", "label", "field_type"),
		},
	}
	if !unfiled {
		return defs
	}
	pin := map[string]any{
		"reason":   str("Brief explanation of why this location is a good fit"),
		"brand":    str("Brand name. Uses existing brand if name matches, otherwise creates a new one. Only provide if category_id is not set."),
		"stream":   str("Stream name within the brand. Uses existing if name matches, otherwise creates new. Only provide if category_id is not set."),
		"project":  str("Project name within the stream. Uses existing if name matches, otherwise creates new. Only provide if category_id is not set."),
		"category": str("Category name within the project. Uses existing if name matches, otherwise creates new. Only provide if category_id is not set."),
	}
	if len(categoryIDs) > 0 {
		pin["category_id"] = map[string]any{"type": "string", "enum": categoryIDs, "description": "ID of an existing category to pin to. Use this when a suitable category already exists."}
	}
	if askConfidence {
		pin["confidence"] = map[string]any{"type": "string", "enum": []any{"high", "medium", "low"}, "description": "How sure you are that the card belongs there."}
	}
	return append(defs, llm.ToolDef{
		Name:        toolSuggestPin,
		Description: "File this Inbox card on a board (it is offered only while the card has no location). STRONGLY prefer category_id from the existing categories list. A category listed with [accepts: …] takes only those card types: if it is the best location, call set_card_type with the accepted type that best describes the card first (same response), then pin here; only pick another category if none of its accepted types fits the card. Only provide brand/stream/project/category names to create a new location if no existing category is appropriate.",
		Parameters:  object(pin, "reason"),
	})
}

// projectChatDefinitions is the tools of a chat about a project.
func projectChatDefinitions(typeDesc string) []llm.ToolDef {
	return []llm.ToolDef{
		{
			Name:        toolTagCards,
			Description: "Add tags to one or more cards by their ID. Use this for bulk-tagging based on criteria.",
			Parameters: object(map[string]any{
				"card_ids": strs("List of card IDs to add tags to"),
				"tags":     strs("Tags to add"),
			}, "card_ids", "tags"),
		},
		{
			Name:        toolUpdateCards,
			Description: "Update many cards in a single call. Each entry is a partial update for one card. All fields per entry are optional except `card_id`. Prefer this over many `update_card` calls when editing several cards at once. The result lists what changed and what failed per card.",
			Parameters: object(map[string]any{
				"updates": map[string]any{
					"type":        "array",
					"description": "List of per-card updates",
					"items": object(map[string]any{
						"card_id":        str("ID of the card to update"),
						"title":          str("New title (optional)"),
						"card_type":      str("New card type (optional). " + typeDesc),
						"tags":           strs("Replace the card's tags with this list (optional). Use `tags_to_add` instead to append."),
						"tags_to_add":    strs("Tags to append to the card's existing tags (optional)"),
						"tags_to_remove": strs("Tags to remove from the card's existing tags (optional). Use this when the user asks to remove specific tags — do NOT clear all tags by passing an empty `tags` array unless they explicitly ask for that."),
						"due_date":       str("ISO 8601 date or datetime (e.g. `2026-04-15` or `2026-04-15T18:00:00Z`). Empty string clears the due date. (optional)"),
						"description":    str("Replace the card's description. (optional)"),
						"blocks":         blocks("Set or add fields. Each block is `{type, label, value, key?}`: one matching an existing field by key (or label) sets that field's value; any other is added as a new field. Nothing is ever deleted. For the description use `description`. (optional)"),
					}, "card_id"),
				},
			}, "updates"),
		},
	}
}

// addFieldCall is add_field as the add_card_blocks call that makes it.
func addFieldCall(cardID string, a args) (args, error) {
	key, label, kind := a.str("key"), a.str("label"), a.str("field_type")
	if key == "" || label == "" || kind == "" {
		return nil, errors.New("key, label and field_type are required")
	}
	if !slices.Contains(addFieldTypes, any(kind)) {
		return nil, fmt.Errorf("field_type %q isn't one add_field makes; use one of text, list, checklist, checkbox, number, date, url", kind)
	}
	block := map[string]any{"type": kind, "label": label, "key": key, "value": a["value"]}
	if !a.has("value") {
		block["value"] = emptyValue(kind)
	}
	return args{"card_id": cardID, "blocks": []any{block}}, nil
}

// pinTarget is where suggest_pin points: a category that exists, or one
// that would have to be made (category.ID empty).
type pinTarget struct {
	category   core.Category
	breadcrumb string
	loc        location
}

// findPinTarget resolves suggest_pin's arguments without making anything.
func findPinTarget(v *app.Tools, a args) (pinTarget, error) {
	tree, err := v.GetTree()
	if err != nil {
		return pinTarget{}, err
	}
	id, loc := a.str("category_id"), a.location()
	for _, brand := range tree.Brands {
		for _, stream := range brand.Streams {
			for _, project := range stream.Projects {
				s := spot{brand: brand, stream: stream, project: project}
				for _, category := range project.Categories {
					if id != "" && category.ID == id {
						return pinTarget{category: category, breadcrumb: s.breadcrumb(category.Name)}, nil
					}
				}
			}
		}
	}
	if id != "" && !loc.complete() {
		return pinTarget{}, fmt.Errorf("no category with id %q; use an id from the list, or name a brand, stream, project and category", id)
	}
	if !loc.complete() {
		return pinTarget{}, errors.New("suggest_pin needs category_id, or brand, stream, project and category")
	}
	if category, breadcrumb, err := existingCategory(v, loc); err == nil {
		return pinTarget{category: category, breadcrumb: breadcrumb}, nil
	}
	return pinTarget{breadcrumb: strings.Join([]string{loc.brand, loc.stream, loc.project, loc.category}, " / "), loc: loc}, nil
}

// pinTypeConflict says why a card of a type can't go in a category, or ""
// when it can. It steers the model to changing the card's type rather
// than the place: the restriction says what the category is for.
func pinTypeConflict(target pinTarget, cardType string) string {
	accepted := target.category.AcceptedTypes
	if cardType == "" || len(accepted) == 0 || slices.Contains(accepted, cardType) {
		return ""
	}
	list := strings.Join(accepted, ", ")
	return fmt.Sprintf("error: category %q only accepts card types [%s]; this card is type %q. Keep this location if it is the right one: call set_card_type with the accepted type that best describes the card, then suggest_pin here again. Only choose a different category if none of [%s] fits the card.",
		target.breadcrumb, list, cardType, list)
}

// cardUpdate is one entry of update_cards as the board-tool calls that
// make it, in the order they run, and what it changes in a few words.
func cardUpdate(v *app.Tools, entry args) (calls []namedCall, what []string, err error) {
	cardID := entry.str("card_id")
	if cardID == "" {
		return nil, nil, errors.New("card_id is required")
	}
	detail, err := v.GetCard(cardID)
	if err != nil {
		return nil, nil, err
	}
	add := func(tool string, a args, label string) {
		a["card_id"] = cardID
		calls, what = append(calls, namedCall{tool, a}), append(what, label)
	}
	if title := entry.str("title"); title != "" {
		add("set_card_title", args{"title": title}, "title")
	}
	if cardType := entry.str("card_type"); cardType != "" {
		add("set_card_type", args{"card_type": cardType}, "type")
	}
	if description, ok := entry.text("description"); ok {
		add("set_card_description", args{"description": description}, "description")
	}
	if due, ok := entry.text("due_date"); ok {
		add("set_card_due_date", args{"due_date": due}, "due date")
	}
	if entry.has("tags") {
		add("update_card", args{"tags": entry["tags"]}, "tags")
	}
	if tags := entry.strs("tags_to_add"); len(tags) > 0 {
		add("add_card_tags", args{"tags": entry["tags_to_add"]}, "tags added")
	}
	if tags := entry.strs("tags_to_remove"); len(tags) > 0 {
		add("remove_card_tags", args{"tags": entry["tags_to_remove"]}, "tags removed")
	}
	var updates, added []any
	raw, _ := entry["blocks"].([]any)
	for _, item := range raw {
		block, ok := item.(map[string]any)
		if !ok {
			return nil, nil, errors.New("each block must be an object")
		}
		key, label := args(block).str("key"), args(block).str("label")
		if existing := matchBlock(detail.Card.Blocks, key, label); existing != "" {
			updates = append(updates, map[string]any{"key": existing, "value": block["value"]})
		} else {
			added = append(added, block)
		}
	}
	if len(updates) > 0 {
		add("update_card", args{"updates": updates}, "fields")
	}
	if len(added) > 0 {
		add("add_card_blocks", args{"blocks": added}, "new fields")
	}
	if len(calls) == 0 {
		return nil, nil, fmt.Errorf("the update for card %s changes nothing", cardID)
	}
	return calls, what, nil
}

// matchBlock is the key or label of the card's block a key or label
// names, "" when it has none.
func matchBlock(blocks []core.Block, key, label string) string {
	for _, block := range blocks {
		if key != "" && strings.EqualFold(block.Key, key) {
			return block.Key
		}
	}
	for _, block := range blocks {
		if label != "" && strings.EqualFold(block.Label, label) {
			return firstNonEmpty(block.Key, block.Label)
		}
	}
	return ""
}

// namedCall is a board tool and the arguments to call it with.
type namedCall struct {
	tool string
	args args
}
