package slides

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// The output page shows a deck to an audience (a browser source in OBS, a
// second screen). It holds no token, only a signed link, so it can't ask
// for a bound card or an attachment itself: the deck is made ready for it
// here, with every bound field read from its card and every attachment
// reference turned into a link it can fetch.

// AttachmentRefPrefix starts a media value that names a card's
// attachment: "attachment:<cardID>/<attachmentID>".
const AttachmentRefPrefix = "attachment:"

// AttachmentRef is the value that names an attachment of a card.
func AttachmentRef(cardID, attachmentID string) string {
	return AttachmentRefPrefix + cardID + "/" + attachmentID
}

// Source is what making a deck ready needs from the vault.
type Source struct {
	// Card reads a card that slides are bound to; ok is false when there
	// is none.
	Card func(id string) (card *core.Card, ok bool)
	// Live is the live state of one of the card's decks, by block id.
	Live func(blockID string) (DeckLiveState, bool)
	// AttachmentURL is a link the output page can fetch an attachment
	// with; ok is false when it can't have one.
	AttachmentURL func(cardID, attachmentID string) (url string, ok bool)
}

// OutputDeck is one of a card's decks, ready for the output page.
type OutputDeck struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	// Value is the deck with its slides resolved and its live state laid
	// over it.
	Value map[string]any `json:"value"`
}

// Output is the card's decks made ready for the output page. Nothing
// else of the card is in it: whoever holds the link sees the slides, not
// the card.
func Output(card *core.Card, src Source) []OutputDeck {
	decks := []OutputDeck{}
	for _, block := range card.Blocks {
		if block.Type != core.BlockSlideDeck {
			continue
		}
		// A copy: the card may be shared, and resolving writes into it.
		deck, ok := copyOf(block.Value).(map[string]any)
		if !ok {
			continue
		}
		slides, _ := deck["slides"].([]any)
		for _, slide := range slides {
			if fields, ok := slide.(map[string]any); ok {
				resolveSlide(fields, src)
			}
		}
		if state, ok := src.Live(block.ID); ok {
			state.overlay(deck)
		}
		decks = append(decks, OutputDeck{ID: block.ID, Type: block.Type, Value: deck})
	}
	return decks
}

// copyOf is a deep copy of a block value, by way of its JSON.
func copyOf(value any) any {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

// resolveSlide reads the slide's bound fields from its card (a bound
// value wins over the slide's own, unless the card's is empty), then
// turns attachment references in its media fields into links.
func resolveSlide(slide map[string]any, src Source) {
	contentType, _ := slide["contentTypeId"].(string)
	values, _ := slide["values"].(map[string]any)
	if values == nil {
		values = map[string]any{}
		slide["values"] = values
	}

	cardID, _ := slide["cardId"].(string)
	if bindings, ok := slide["bindings"].(map[string]any); ok && cardID != "" {
		if card, ok := src.Card(cardID); ok {
			for key, bound := range bindings {
				blockID, _ := bound.(string)
				block := findBlock(card.Blocks, blockID)
				if block == nil {
					continue
				}
				if value := BlockValueForField(block.Value, fieldType(contentType, key)); value != "" {
					values[key] = value
				}
			}
		}
	}

	for key, raw := range values {
		value, ok := raw.(string)
		if !ok || !strings.Contains(value, AttachmentRefPrefix) {
			continue
		}
		if typ := fieldType(contentType, key); typ != FieldImage && typ != FieldVideo {
			continue
		}
		// An image field may hold several, one to a line (a gallery).
		lines := strings.Split(value, "\n")
		for i, line := range lines {
			cardID, attachmentID, ok := parseAttachmentRef(line)
			if !ok {
				continue
			}
			if url, ok := src.AttachmentURL(cardID, attachmentID); ok {
				lines[i] = url
			}
		}
		values[key] = strings.Join(lines, "\n")
	}
}

func parseAttachmentRef(ref string) (cardID, attachmentID string, ok bool) {
	rest, found := strings.CutPrefix(ref, AttachmentRefPrefix)
	if !found {
		return "", "", false
	}
	cardID, attachmentID, found = strings.Cut(rest, "/")
	return cardID, attachmentID, found && cardID != "" && attachmentID != ""
}

func findBlock(blocks []core.Block, id string) *core.Block {
	for i := range blocks {
		if blocks[i].ID == id {
			return &blocks[i]
		}
	}
	return nil
}

// BlockValueForField is a block's value as a slide field of the given
// type shows it. A media field gets the block's URL: every item's for an
// image (one to a line, shown as a gallery), the first for a video.
// Anything else gets readable text.
func BlockValueForField(value any, typ FieldType) string {
	if typ == FieldImage || typ == FieldVideo {
		return urlsOf(value, typ == FieldImage)
	}
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case []any:
		var texts []string
		for _, item := range v {
			if fields, ok := item.(map[string]any); ok {
				if text, _ := fields["text"].(string); text != "" {
					texts = append(texts, text)
				}
			}
		}
		return strings.Join(texts, "\n")
	case map[string]any:
		if url, ok := v["url"].(string); ok {
			return url
		}
	}
	return fmt.Sprintf("%v", value)
}

func urlsOf(value any, all bool) string {
	switch v := value.(type) {
	case string:
		return v
	case map[string]any:
		url, _ := v["url"].(string)
		return url
	case []any:
		var urls []string
		for _, item := range v {
			if fields, ok := item.(map[string]any); ok {
				if url, _ := fields["url"].(string); url != "" {
					urls = append(urls, url)
				}
			}
		}
		if len(urls) == 0 {
			return ""
		}
		if all {
			return strings.Join(urls, "\n")
		}
		return urls[0]
	}
	return ""
}
