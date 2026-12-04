package mcp

import (
	"fmt"
	"maps"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// Staging: when the user reviews the AI's changes first, a write is not
// made but kept as the calls that would make it. What would be refused
// when applied is refused now, while the model can still act on it. A
// chat-only tool is staged as the board-tool calls it is made of, so
// applying an edit is always one plain call.

func notStaged(format string, a ...any) chat.Staging {
	return chat.Staging{Text: "error: " + fmt.Sprintf(format, a...)}
}

// staged is the answer for edits that were kept.
func staged(edits ...chat.ProposedEdit) chat.Staging {
	labels := make([]string, len(edits))
	for i, edit := range edits {
		labels[i] = edit.Label
	}
	return chat.Staging{Text: "Staged for the user's approval: " + strings.Join(labels, "; "), Edits: edits}
}

func (t *chatTools) Stage(call llm.ToolCall) chat.Staging {
	if !t.offered(call.Name) {
		return notStaged("%s isn't available in this chat", call.Name)
	}
	a := args(maps.Clone(call.Arguments))
	if a == nil {
		a = args{}
	}
	switch call.Name {
	case toolSetFields, toolUpdateBlocks:
		fields, _ := a["fields"].(map[string]any)
		if len(fields) == 0 {
			return notStaged("fields is required and must be a non-empty object")
		}
		t.filledFields = true
		return t.stageNative("set_card_fields", args{"card_id": t.cardID, "fields": fields})
	case toolAddField:
		made, err := addFieldCall(t.cardID, a)
		if err != nil {
			return notStaged("%v", err)
		}
		return t.stageNative("add_card_blocks", made)
	case toolSuggestPin:
		return t.stagePin(a)
	case toolTagCards:
		return t.stageTagCards(a)
	case toolUpdateCards:
		return t.stageUpdateCards(a)
	}
	return t.stageNative(call.Name, a)
}

// stageNative stages one board-tool call, once it is known to be within
// the chat's reach.
func (t *chatTools) stageNative(name string, a args) chat.Staging {
	if err := t.reach.check(name, a); err != nil {
		return notStaged("%v", err)
	}
	switch name {
	case "set_card_type":
		// An unknown type would be refused on applying; and a pin staged
		// after this is checked against the type the card will have.
		id, err := t.v.ResolveCardType(a.str("card_type"))
		if err != nil {
			return notStaged("%v", typeError(err))
		}
		t.stagedTypes[a.str("card_id")] = id
	case "pin_card":
		if category, breadcrumb, err := existingCategory(t.v, a.location()); err == nil {
			if conflict := pinTypeConflict(pinTarget{category: category, breadcrumb: breadcrumb}, t.typeOf(a.str("card_id"))); conflict != "" {
				return chat.Staging{Text: conflict}
			}
		}
	}
	return staged(chat.ProposedEdit{Tool: name, Input: a, Label: Summary(name, a, "")})
}

// typeOf is the type a card will have once the turn's staged changes are
// made.
func (t *chatTools) typeOf(cardID string) string {
	if id, ok := t.stagedTypes[cardID]; ok {
		return id
	}
	if detail, err := t.v.GetCard(cardID); err == nil {
		return detail.Card.Type
	}
	return ""
}

func (t *chatTools) stagePin(a args) chat.Staging {
	t.askedPin = true
	if !t.unfiled() {
		return notStaged("this card is already filed; the user moves cards by hand")
	}
	target, err := findPinTarget(t.v, a)
	if err != nil {
		return notStaged("%v", err)
	}
	if conflict := pinTypeConflict(target, t.typeOf(t.cardID)); conflict != "" {
		return chat.Staging{Text: conflict}
	}
	if sure := llm.Confidence(a.str("confidence")); !sure.Meets(t.req.MinConfidence) {
		return chat.Staging{Text: fmt.Sprintf("Not suggested: the user wants the AI to be at least %s sure before a card is filed. Leave the card where it is and say where you think it belongs.", t.req.MinConfidence)}
	}
	return staged(chat.ProposedEdit{Tool: toolSuggestPin, Input: a, Label: "Pin to " + target.breadcrumb, Detail: a.str("reason")})
}

func (t *chatTools) stageTagCards(a args) chat.Staging {
	ids, tags := a.strs("card_ids"), a.strs("tags")
	if len(ids) == 0 || len(tags) == 0 {
		return notStaged("card_ids and tags are required")
	}
	var edits []chat.ProposedEdit
	for _, id := range ids {
		call := args{"card_id": id, "tags": a["tags"]}
		if err := t.reach.checkCard(call); err != nil {
			return notStaged("%v", err)
		}
		edits = append(edits, chat.ProposedEdit{Tool: "add_card_tags", Input: call, Label: t.cardLabel(id) + ": add tags " + strings.Join(tags, ", ")})
	}
	return staged(edits...)
}

// stageUpdateCards stages one edit for each card, so the user can take
// some and leave others.
func (t *chatTools) stageUpdateCards(a args) chat.Staging {
	entries, _ := a["updates"].([]any)
	if len(entries) == 0 {
		return notStaged("updates is required and must be a non-empty array")
	}
	var edits []chat.ProposedEdit
	for _, item := range entries {
		entry, _ := item.(map[string]any)
		id := args(entry).str("card_id")
		if err := t.reach.checkCard(entry); err != nil {
			return notStaged("%v", err)
		}
		_, what, err := cardUpdate(t.v, entry)
		if err != nil {
			return notStaged("card %s: %v", id, err)
		}
		if name := args(entry).str("card_type"); name != "" {
			typeID, err := t.v.ResolveCardType(name)
			if err != nil {
				return notStaged("card %s: %v", id, typeError(err))
			}
			t.stagedTypes[id] = typeID
		}
		edits = append(edits, chat.ProposedEdit{
			Tool: toolUpdateCards, Input: args{"updates": []any{entry}},
			Label: t.cardLabel(id) + ": change " + strings.Join(what, ", "),
		})
	}
	return staged(edits...)
}

// cardLabel names a card in an edit's label: by its title, or its id.
func (t *chatTools) cardLabel(id string) string {
	if detail, err := t.v.GetCard(id); err == nil && detail.Card.Title != "" {
		return detail.Card.Title
	}
	return "card " + id
}
