package cardtype

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// ApplyType makes a card of the given type and non-destructively merges
// the type's template blocks into it, in one write. Applying the type a
// card already has re-merges its template (fields added to the type
// since appear on the card). An empty typeID leaves the card untyped and
// its blocks alone. changed is false when the card was already so.
func (c *Catalog) ApplyType(cardID, typeID string) (card *core.Card, changed bool, err error) {
	if err := c.CheckType(typeID); err != nil {
		return nil, false, err
	}
	var templateBlocks []core.Block
	if typeID != "" {
		templateBlocks = c.TemplateBlocks(typeID)
	}
	return c.mutateCard(cardID, func(card *core.Card) bool {
		typed := card.Type != typeID
		card.Type = typeID
		return mergeInto(card, templateBlocks) || typed
	})
}

// CheckType refuses a type id that isn't defined, so no surface can
// stamp a card with an arbitrary type. Empty is allowed: an untyped card.
func (c *Catalog) CheckType(typeID string) error {
	if typeID == "" {
		return nil
	}
	types, loadErr := c.LoadTypes()
	for _, t := range types {
		if t.ID == typeID {
			return nil
		}
	}
	if loadErr != nil {
		// A user type may exist in the store we couldn't read.
		return fmt.Errorf("card type %q: %w", typeID, loadErr)
	}
	return core.Errorf(core.ErrNotFound, "no card type with id %q", typeID)
}

// mergeTemplateBlocks preserves existing block values; appends only
// missing keys. Intrinsic fields (description) are skipped.
func (c *Catalog) mergeTemplateBlocks(cardID string, templateBlocks []core.Block) (*core.Card, bool, error) {
	return c.mutateCard(cardID, func(card *core.Card) bool { return mergeInto(card, templateBlocks) })
}

// mutateCard runs fn on a fresh read of the card under its file lock, so
// an edit saved meanwhile is merged into rather than overwritten, and
// saves the card if fn says it changed.
func (c *Catalog) mutateCard(cardID string, fn func(card *core.Card) (changed bool)) (*core.Card, bool, error) {
	changed := false
	card, err := c.repo.MutateCard(cardID, func(card *core.Card) error {
		if changed = fn(card); !changed {
			return repo.ErrNoChange
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return card, changed, nil
}

// mergeInto merges the template into the card's blocks, reporting
// whether that changed them.
func mergeInto(card *core.Card, templateBlocks []core.Block) bool {
	if len(templateBlocks) == 0 {
		return false
	}
	merged := mergeBlocks(card.Blocks, templateBlocks)
	if reflect.DeepEqual(merged, card.Blocks) {
		return false
	}
	card.Blocks = merged
	return true
}

// mergeBlocks is the template merge itself: existing with the template's
// missing fields appended, as a new slice (existing is left untouched).
func mergeBlocks(existing, templateBlocks []core.Block) []core.Block {
	intrinsicKeys := map[string]bool{"description": true}

	// A block's key is only meaningful RELATIVE to the template being
	// applied. Blocks whose key appears in the template are claimed by
	// their own field (exact key match, never stolen by a label
	// coincidence). Everything else, empty keys (hand-added blocks) and
	// orphan keys (residue of another type's schema, or of a relabelled
	// field like the "content" block renamed 'Related links' that
	// surfaced this), is claimable by a template field with the same
	// label (case-insensitive) and same block type: from the user's view
	// a same-named block IS the field, and duplicating it is the bug.
	// Claimed blocks keep their value and adopt the template's key so
	// future refreshes reconcile by key.
	templateKeys := make(map[string]bool, len(templateBlocks))
	for _, tb := range templateBlocks {
		if tb.Key != "" {
			templateKeys[tb.Key] = true
		}
	}

	existingByKey := make(map[string]int)
	claimableByLabel := make(map[string]int)
	for i, b := range existing {
		if b.Key != "" && templateKeys[b.Key] {
			existingByKey[b.Key] = i
			continue
		}
		if lk := freeformLabelKey(b.Label, b.Type); lk != "" {
			if _, dup := claimableByLabel[lk]; !dup { // first occurrence wins
				claimableByLabel[lk] = i
			}
		}
	}

	merged := make([]core.Block, len(existing))
	copy(merged, existing)

	for _, tb := range templateBlocks {
		if tb.Key != "" && intrinsicKeys[tb.Key] {
			continue
		}
		if idx, exists := existingByKey[tb.Key]; exists {
			if isBlockValueEmpty(merged[idx].Value) && !isBlockValueEmpty(tb.Value) {
				merged[idx].Value = tb.Value
			}
			continue
		}
		if lk := freeformLabelKey(tb.Label, tb.Type); lk != "" {
			if idx, ok := claimableByLabel[lk]; ok {
				delete(claimableByLabel, lk) // each block is claimable once
				merged[idx].Key = tb.Key     // adopt the schema identity
				if isBlockValueEmpty(merged[idx].Value) && !isBlockValueEmpty(tb.Value) {
					merged[idx].Value = tb.Value
				}
				continue
			}
		}
		merged = append(merged, tb)
	}
	return merged
}

// freeformLabelKey builds the case-insensitive (label, type) match key
// used to reconcile keyless hand-added blocks against template fields.
// Empty labels never match: an unlabelled block is not identifiable.
func freeformLabelKey(label, blockType string) string {
	l := strings.ToLower(strings.TrimSpace(label))
	if l == "" {
		return ""
	}
	return l + "\x00" + blockType
}

func isBlockValueEmpty(v any) bool {
	if v == nil {
		return true
	}
	switch val := v.(type) {
	case string:
		return val == ""
	case []any:
		return len(val) == 0
	case []map[string]any:
		return len(val) == 0
	case float64:
		return val == 0
	}
	return false
}
