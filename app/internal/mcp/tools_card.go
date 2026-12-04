package mcp

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Tools that change a card that is already there: its own properties
// (title, description, type, due date), its tags and its blocks.

func setCardTitle(v *app.Tools, a args) (any, error) {
	cardID, title := a.str("card_id"), a.str("title")
	if cardID == "" || title == "" {
		return nil, errors.New("card_id and title are required")
	}
	card, err := v.UpdateCard(cardID, core.CardEdit{Title: &title})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": card.ID, "title": card.Title}, nil
}

func setCardDescription(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	description, ok := a.text("description")
	if !ok {
		return nil, errors.New("description is required (pass an empty string to clear it)")
	}
	card, err := v.UpdateCard(cardID, core.CardEdit{Description: &description})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": card.ID, "description_length": len(card.Description)}, nil
}

func setCardType(v *app.Tools, a args) (any, error) {
	cardID, name := a.str("card_id"), a.str("card_type")
	if cardID == "" || name == "" {
		return nil, errors.New("card_id and card_type are required")
	}
	typeID, err := v.ResolveCardType(name)
	if err != nil {
		return nil, typeError(err)
	}
	card, err := v.ApplyCardType(cardID, typeID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": card.ID, "type": card.Type}, nil
}

func setCardDueDate(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	if _, ok := a.text("due_date"); !ok {
		return nil, errors.New("due_date is required: YYYY-MM-DD, or an empty string to clear")
	}
	due := a.str("due_date")
	if due != "" {
		parsed, err := parseDueDate(due)
		if err != nil {
			return nil, err
		}
		due = parsed.Format(time.RFC3339Nano)
	}
	card, err := v.UpdateCard(cardID, core.CardEdit{DueDate: &due})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": card.ID, "due_date": card.DueDate}, nil
}

// updateCard is the general "change a card" tool: its own fields, and
// block values by key or label (a key it doesn't have adds a text
// block), in one write on a fresh read, so nothing saved meanwhile is
// lost.
func updateCard(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	// A call naming none of what this tool sets would "succeed" having
	// changed nothing: say so, so a model doesn't take it for done.
	if !slices.ContainsFunc(updateCardFields, a.has) {
		return nil, fmt.Errorf("update_card sets only %s; use set_card_type, set_card_description, add_card_tags, remove_card_tags or add_card_blocks for other changes", strings.Join(updateCardFields, ", "))
	}
	_, changed, err := v.EditCard(cardID, func(card *core.Card) error { return applyUpdates(card, a) })
	if err != nil {
		return nil, err
	}
	if changed == nil {
		changed = []string{}
	}
	return map[string]any{"card_id": cardID, "updated": changed}, nil
}

func addCardTags(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	tags := a.strs("tags")
	if len(tags) == 0 {
		return nil, errors.New("tags is required and must be a non-empty array")
	}
	var added []string
	card, _, err := v.EditCard(cardID, func(card *core.Card) error {
		added = []string{}
		for _, tag := range tags {
			if !hasTag(card.Tags, tag) {
				card.Tags = append(card.Tags, tag)
				added = append(added, tag)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": cardID, "tags_added": added, "tags": card.Tags}, nil
}

// removeCardTags drops tags from a card, whatever their case, or all of
// them with all=true. A tag the card doesn't have is no error; the
// answer lists what did go.
func removeCardTags(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	all, _ := a["all"].(bool)
	drop := a.strs("tags")
	if !all && len(drop) == 0 {
		return nil, errors.New("pass the tags to remove, or all=true to clear every tag")
	}
	var kept, removed []string
	_, _, err := v.EditCard(cardID, func(card *core.Card) error {
		kept, removed = []string{}, []string{}
		for _, tag := range card.Tags {
			if all || hasTag(drop, tag) {
				removed = append(removed, tag)
			} else {
				kept = append(kept, tag)
			}
		}
		card.Tags = kept
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": cardID, "tags_removed": removed, "tags": kept}, nil
}

func hasTag(tags []string, tag string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) })
}

func addCardBlocks(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	blocks, err := parseBlocks(a["blocks"])
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return nil, errors.New("blocks is required and must be a non-empty array")
	}
	_, _, err = v.EditCard(cardID, func(card *core.Card) error {
		if err := checkNewKeys(card, blocks); err != nil {
			return err
		}
		card.Blocks = append(card.Blocks, blocks...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": cardID, "blocks_added": len(blocks)}, nil
}

// addChecklistItems adds items to the end of one of a card's checklists,
// keeping the items it has, their ids and their ticks.
func addChecklistItems(v *app.Tools, a args) (any, error) {
	cardID, which := a.str("card_id"), a.str("checklist")
	if cardID == "" || which == "" {
		return nil, errors.New("card_id and checklist are required")
	}
	items := checklistItems(a["items"])
	if len(items) == 0 {
		return nil, errors.New("items is required: strings, or {text, done} objects")
	}
	var label string
	_, _, err := v.EditCard(cardID, func(card *core.Card) error {
		checklist := findChecklist(card, which)
		if checklist == nil {
			return noChecklist(card, which)
		}
		checklist.Value = append(checklistItems(checklist.Value), items...)
		label = firstNonEmpty(checklist.Label, checklist.Key)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"card_id": cardID, "checklist": label, "items_added": len(items)}, nil
}

// setCardFields fills a card's fields by key (the rules are applyFields').
func setCardFields(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	fields, _ := a["fields"].(map[string]any)
	if len(fields) == 0 {
		return nil, errors.New("fields is required and must be a non-empty object")
	}
	var update fieldUpdate
	_, _, err := v.EditCard(cardID, func(card *core.Card) error {
		var err error
		update, err = applyFields(card, v.CardTypeFields(card.Type), fields)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := map[string]any{"card_id": cardID, "updated_fields": update.updated}
	if update.descriptionSet {
		out["description_set"] = true
	}
	if len(update.unknown) > 0 {
		out["skipped_unknown_keys"] = update.unknown
	}
	return out, nil
}
