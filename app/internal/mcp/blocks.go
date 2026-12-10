package mcp

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/blockvalue"
	"github.com/harvey-withington/bruv/app/internal/core"
)

// blockTypes are the block types a tool may make: the ones the block
// editor offers. The retired "video" and "image" are only ever read
// (pictures go in a media block).
var blockTypes = []string{
	core.BlockText, core.BlockChecklist, core.BlockList, core.BlockMedia, core.BlockURL,
	core.BlockDivider, core.BlockSelect, core.BlockNumber, core.BlockDate, core.BlockRating,
	core.BlockCheckbox, core.BlockRadio, core.BlockCheckboxGroup,
	core.BlockProgress, core.BlockAlarm, core.BlockSlideDeck, core.BlockWorkspaceFiles,
}

func newBlockID() string { return "blk-" + uuid.NewString()[:8] }

// parseBlocks turns the blocks of a tool call ({type, label, value, key?,
// format?}) into blocks under fresh ids, each value shaped to its type
// (a checklist becomes its items, a date is normalised). A block type
// that doesn't exist is an error naming the ones that do: it would
// otherwise show as nothing.
func parseBlocks(raw any) ([]core.Block, error) {
	list, _ := raw.([]any)
	blocks := make([]core.Block, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		in := args(m)
		blockType := firstNonEmpty(in.str("type"), core.BlockText)
		if !slices.Contains(blockTypes, blockType) {
			return nil, fmt.Errorf("unknown block type %q; use one of: %s", blockType, strings.Join(blockTypes, ", "))
		}
		value := m["value"]
		if value == nil {
			value = emptyValue(blockType)
		}
		b := core.Block{ID: newBlockID(), Type: blockType, Label: in.str("label"), Key: in.str("key"), Value: value}
		// A date block holds a date alone unless asked otherwise;
		// "date-time" keeps the time and its offset.
		if blockType == core.BlockDate && in.str("format") == "date-time" {
			b.Meta = map[string]any{"format": "date-time"}
		}
		// The shaped value is the best there is even when it breaks one
		// of the block's rules, so it is taken and the complaint dropped.
		if shaped, _ := blockvalue.CoerceForBlock(&b, b.Value); shaped != nil {
			b.Value = shaped
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

// emptyValue is what a new block of the type holds before it is given
// anything.
func emptyValue(blockType string) any {
	switch blockType {
	case core.BlockChecklist:
		return []any{}
	case core.BlockList:
		return blockvalue.Coerce(core.BlockList, nil)
	case core.BlockCheckbox:
		return false
	case core.BlockNumber:
		return 0.0
	}
	return ""
}

// checkNewKeys refuses new blocks whose key the card, or another of the
// new blocks, already has: two blocks under one key make a change by key
// ambiguous.
func checkNewKeys(card *core.Card, blocks []core.Block) error {
	taken := map[string]bool{}
	for _, b := range card.Blocks {
		taken[b.Key] = true
	}
	for _, b := range blocks {
		if b.Key == "" {
			continue
		}
		if taken[b.Key] {
			return fmt.Errorf("the card already has a field with key %q — use set_card_fields to change it", b.Key)
		}
		taken[b.Key] = true
	}
	return nil
}

// fillOrAppend adds a new card's blocks to the ones its type gave it. A
// block whose key the type already gave the card fills that field (shaped
// by the field's own settings) instead of becoming a second block under
// the key: a model can't know a type's keys before the card exists.
func fillOrAppend(card *core.Card, blocks []core.Block) error {
	at := map[string]int{}
	for i, b := range card.Blocks {
		if b.Key != "" {
			at[b.Key] = i
		}
	}
	for _, b := range blocks {
		i, has := at[b.Key]
		if b.Key == "" || !has {
			card.Blocks = append(card.Blocks, b)
			continue
		}
		shaped, err := blockvalue.CoerceForBlock(&card.Blocks[i], b.Value)
		if err != nil {
			return fmt.Errorf("field %q: %w", b.Key, err)
		}
		card.Blocks[i].Value = shaped
	}
	return nil
}

// checklistItems shapes what a model sent as checklist items (strings,
// or {text, done} objects), or what a checklist holds, into the items a
// checklist stores. An item that has an id keeps it.
func checklistItems(raw any) []map[string]any {
	items, _ := blockvalue.Coerce(core.BlockChecklist, raw).([]map[string]any)
	return items
}

// findChecklist is the card's checklist named by block id, else by key,
// else by label; nil when it has none so named.
func findChecklist(card *core.Card, which string) *core.Block {
	for _, matches := range []func(b *core.Block) bool{
		func(b *core.Block) bool { return b.ID == which },
		func(b *core.Block) bool { return strings.EqualFold(b.Key, which) },
		func(b *core.Block) bool { return strings.EqualFold(strings.TrimSpace(b.Label), which) },
	} {
		for i := range card.Blocks {
			if b := &card.Blocks[i]; b.Type == core.BlockChecklist && matches(b) {
				return b
			}
		}
	}
	return nil
}

// noChecklist says which checklists the card does have, and how to make
// a new one.
func noChecklist(card *core.Card, which string) error {
	var names []string
	for _, b := range card.Blocks {
		if b.Type == core.BlockChecklist {
			names = append(names, fmt.Sprintf("%q", firstNonEmpty(b.Label, b.Key, b.ID)))
		}
	}
	have := "none"
	if len(names) > 0 {
		have = strings.Join(names, ", ")
	}
	return fmt.Errorf("card %s has no checklist %q (its checklists: %s); make one with add_card_blocks, type 'checklist'", card.ID, which, have)
}

// blockKeys lists the keys of the card's keyed blocks, in card order.
func blockKeys(card *core.Card) []string {
	var keys []string
	for _, b := range card.Blocks {
		if b.Key != "" {
			keys = append(keys, b.Key)
		}
	}
	return keys
}

func hasKey(card *core.Card, key string) bool {
	return slices.ContainsFunc(card.Blocks, func(b core.Block) bool { return b.Key == key })
}

// hasBlockNamed reports whether the card has a block with this key or
// label, whatever the case.
func hasBlockNamed(card *core.Card, name string) bool {
	return slices.ContainsFunc(card.Blocks, func(b core.Block) bool {
		return strings.EqualFold(b.Key, name) || strings.EqualFold(b.Label, name)
	})
}
