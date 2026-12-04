package cardtype

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CreateTypeFromCard crystallises a card's current layout into a new
// reusable card type. The selected blocks (by ID) become the type's
// template (labels, types and meta such as select options preserved,
// values stripped) and the originating card is switched to the new type.
// It returns the type and the card as it now is.
//
// keepValueIDs is the subset of blockIDs whose current value should be
// baked into the template instead of blanked, e.g. a checklist whose items
// form a reusable structure. Checklist items kept this way start unchecked.
//
// Keys are the subtle bit. Template fields need stable schema keys, but a
// freeform block added by hand has an empty key. We derive a key for each
// selected block (its existing key, or one slugged from its label) and
// assign that SAME key to the card's block as it switches type, so the
// template merge reconciles by key instead of appending duplicate empty
// fields. Net result: the card keeps its values, the template gets blank
// (or, for keepValueIDs, predefined) ones, and there are no duplicates.
func (c *Catalog) CreateTypeFromCard(cardID string, t core.UserCardType, blockIDs, keepValueIDs []string) (core.CardTypeInfo, *core.Card, error) {
	t.Label = strings.TrimSpace(t.Label)
	t.Icon = strings.TrimSpace(t.Icon)
	if t.Label == "" {
		return core.CardTypeInfo{}, nil, core.Errorf(core.ErrInvalid, "a card type needs a label")
	}
	card, err := c.repo.GetCard(cardID)
	if err != nil {
		return core.CardTypeInfo{}, nil, err
	}

	// Materialise the catalog (seed types + starter templates) up front so
	// the new type's auto-slugged id is checked against the seeds; otherwise
	// naming a type after a not-yet-seeded seed ("Episode", "Feature") would
	// later collide when the seeds are appended.
	if _, err := c.LoadTypes(); err != nil {
		return core.CardTypeInfo{}, nil, err
	}

	templateBlocks, keys := buildTypeTemplateFromCard(card.Blocks, blockIDs, keepValueIDs)
	if templateBlocks == nil {
		templateBlocks = []core.Block{}
	}
	err = c.update(func(store *core.UserTypeStore) error {
		tmpl := core.CardTemplate{ID: uuid.New().String(), Name: t.Label, Blocks: templateBlocks}
		store.Templates = append(store.Templates, tmpl)
		t.TemplateID = tmpl.ID
		t.ID = freeTypeID(*store, t.Label)
		store.Types = append(store.Types, t)
		return nil
	})
	if err != nil {
		return core.CardTypeInfo{}, nil, err
	}

	// Assign the derived keys to the card's selected blocks in the same
	// write that switches its type, so the template merge matches by key
	// (no duplicate fields).
	fresh := cloneBlocksWithFreshIDs(templateBlocks)
	card, _, err = c.mutateCard(cardID, func(card *core.Card) bool {
		for i := range card.Blocks {
			if key, ok := keys[card.Blocks[i].ID]; ok {
				card.Blocks[i].Key = key
			}
		}
		card.Type = t.ID
		mergeInto(card, fresh)
		return true
	})
	if err != nil {
		return core.CardTypeInfo{}, nil, fmt.Errorf("switch card type: %w", err)
	}
	return userTypeInfo(t), card, nil
}

// buildTypeTemplateFromCard turns a card's blocks into (1) template blocks
// (values stripped, unique keys) and (2) the key each selected block is to
// carry, by block id. Block order is preserved. Blocks listed in
// keepValueIDs carry their current value into the template instead of a
// blank one.
func buildTypeTemplateFromCard(cardBlocks []core.Block, selectedIDs, keepValueIDs []string) (templateBlocks []core.Block, keys map[string]string) {
	selected := make(map[string]bool, len(selectedIDs))
	for _, id := range selectedIDs {
		selected[id] = true
	}
	keepValue := make(map[string]bool, len(keepValueIDs))
	for _, id := range keepValueIDs {
		keepValue[id] = true
	}

	keys = make(map[string]string, len(selectedIDs))
	used := make(map[string]bool)
	for _, b := range cardBlocks {
		if !selected[b.ID] {
			continue
		}
		key := uniqueTemplateFieldKey(b.Key, b.Label, b.Type, used)
		keys[b.ID] = key
		templateBlocks = append(templateBlocks, core.Block{
			ID:       "blk-" + uuid.New().String()[:8],
			Type:     b.Type,
			Label:    b.Label,
			Key:      key,
			Value:    templateValueForBlock(b, keepValue[b.ID]),
			Required: b.Required,
			Meta:     maps.Clone(b.Meta),
		})
	}
	return templateBlocks, keys
}

// templateValueForBlock returns the value a template field should carry: a
// blank default, or, when keep is set, a deep copy of the card's current
// value so it becomes a predefined structure. Kept checklist items are reset
// to unchecked so every new card starts the list fresh.
func templateValueForBlock(b core.Block, keep bool) any {
	if !keep {
		return emptyValueForBlockType(b.Type)
	}
	cloned := cloneJSONValue(b.Value)
	if cloned == nil {
		return emptyValueForBlockType(b.Type)
	}
	if b.Type == core.BlockChecklist {
		resetChecklistItemsDone(cloned)
	}
	return cloned
}

// cloneJSONValue deep-copies a JSON-native block value so the template and
// the originating card never alias the same slice/map.
func cloneJSONValue(v any) any {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}

// resetChecklistItemsDone clears the done flag on each checklist item so a
// templatised checklist is a blank structure, not a pre-ticked one.
func resetChecklistItemsDone(v any) {
	items, ok := v.([]any)
	if !ok {
		return
	}
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			if _, has := m["done"]; has {
				m["done"] = false
			}
		}
	}
}

// uniqueTemplateFieldKey returns a stable, unique schema key for a template
// field: the block's existing key if it has one, else a slug of its label
// (falling back to its type). Collisions get a numeric suffix.
func uniqueTemplateFieldKey(existingKey, label, blockType string, used map[string]bool) string {
	base := existingKey
	if base == "" {
		base = slugifyFieldKey(label)
	}
	if base == "" {
		base = blockType
	}
	if base == "" {
		base = "field"
	}
	key := base
	for n := 2; used[key]; n++ {
		key = fmt.Sprintf("%s_%d", base, n)
	}
	used[key] = true
	return key
}

// slugifyFieldKey lowercases and collapses non-alphanumeric runs into single
// underscores, trimming the ends. Mirrors the frontend's labelToKey so a
// given label produces the same key on either side.
func slugifyFieldKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevUnderscore := false
	for _, ch := range s {
		switch {
		case (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9'):
			b.WriteRune(ch)
			prevUnderscore = false
		case !prevUnderscore:
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

// emptyValueForBlockType returns the blank/default value for a block type:
// what a freshly-instantiated field looks like before the user fills it in.
func emptyValueForBlockType(blockType string) any {
	switch blockType {
	case core.BlockChecklist, core.BlockList, core.BlockMedia,
		core.BlockSurvey, core.BlockCheckboxGroup, core.BlockWorkspaceFiles:
		return []any{}
	case core.BlockCheckbox:
		return false
	case core.BlockNumber, core.BlockRating, core.BlockProgress:
		return 0
	case core.BlockDivider, core.BlockImage:
		return nil
	default:
		// text, url, select, radio, date, alarm: all string-ish.
		return ""
	}
}
