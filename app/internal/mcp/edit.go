package mcp

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/blockvalue"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// The rules by which a model's arguments change a card in place. Each
// runs inside app.Tools.EditCard, on a fresh read of the card; an error
// means the card may be half changed and must not be saved, which is
// what EditCard does with one.

// updateCardFields are the arguments update_card acts on.
var updateCardFields = []string{"title", "due_date", "tags", "updates"}

// applyUpdates is update_card: the title, due date and tags given at the
// top, then each of updates[] by key. A value a block refuses (a select
// option it doesn't have) or a due date that isn't a date is an error
// the model can read and retry on.
func applyUpdates(card *core.Card, a args) error {
	if title := a.str("title"); title != "" {
		card.Title = title
	}
	if due := a.str("due_date"); due != "" {
		if err := setDueDate(card, due); err != nil {
			return err
		}
	}
	if tags := a.strs("tags"); len(tags) > 0 {
		card.Tags = tags
	}
	updates, _ := a["updates"].([]any)
	for _, u := range updates {
		update, ok := u.(map[string]any)
		if !ok {
			continue
		}
		key, _ := update["key"].(string)
		if key == "" {
			continue
		}
		consumed, err := applyIntrinsic(card, key, update["value"])
		if err != nil {
			return err
		}
		if consumed {
			continue
		}
		if err := setOrAddBlock(card, key, update["value"]); err != nil {
			return err
		}
	}
	return nil
}

// applyIntrinsic takes the updates a model files under updates[] that
// are really the card's own fields (title, description, due date, tags),
// so the field changes instead of a stray text block appearing. A block
// the user did give that name wins, except for the description, which is
// never a block. It reports whether the update was one of these.
func applyIntrinsic(card *core.Card, key string, value any) (bool, error) {
	is := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(key, name) })
	}
	text, isText := value.(string)
	switch {
	case is("description"):
		switch {
		case isText:
			card.Description = text
		case value != nil:
			card.Description = fmt.Sprint(value)
		}
		return true, nil
	case hasBlockNamed(card, key):
		return false, nil
	case is("title"):
		if strings.TrimSpace(text) != "" {
			card.Title = text
		}
		return true, nil
	case is("due_date", "due date", "duedate"):
		if strings.TrimSpace(text) != "" {
			return true, setDueDate(card, text)
		}
		return true, nil
	case is("tags"):
		// Added to the card's tags, where the top-level tags replace them.
		if isText {
			value = []any{text}
		}
		card.Tags = append(card.Tags, args{"tags": value}.strs("tags")...)
		return true, nil
	}
	return false, nil
}

// setOrAddBlock writes a value into the block with this key, else with
// this label, shaped to the block's type and held to its rules. With no
// such block a text block is added: an update never guesses at another
// type.
func setOrAddBlock(card *core.Card, key string, value any) error {
	for i := range card.Blocks {
		b := &card.Blocks[i]
		if b.Key != key && !strings.EqualFold(b.Label, key) {
			continue
		}
		shaped, err := blockvalue.CoerceForBlock(b, value)
		if err != nil {
			return fmt.Errorf("block %q: %w", key, err)
		}
		b.Value = shaped
		return nil
	}
	text, isText := value.(string)
	if !isText && value != nil {
		text = fmt.Sprint(value)
	}
	card.Blocks = append(card.Blocks, core.Block{
		ID:    newBlockID(),
		Type:  core.BlockText,
		Label: key,
		Key:   strings.ToLower(strings.ReplaceAll(key, " ", "_")),
		Value: text,
	})
	return nil
}

func setDueDate(card *core.Card, s string) error {
	due, err := parseDueDate(s)
	if err != nil {
		return err
	}
	card.DueDate = &due
	return nil
}

// fieldUpdate is what applyFields did.
type fieldUpdate struct {
	updated []string // the keys whose block was written, in card order
	unknown []string // the keys the card has no field for: skipped, and said so
	// descriptionSet is true when "description" was among the fields and
	// the card has no block under that key: it is the card's own.
	descriptionSet bool
}

// applyFields is set_card_fields: values written into the card's blocks
// by key. A key the card lacks but its type has (typeFields) is added
// first, so a field of the type that the card never got can be filled.
// A value a block refuses is an error. Keys with no field are skipped
// and reported, so one typo doesn't lose the other values.
func applyFields(card *core.Card, typeFields []core.Block, fields map[string]any) (fieldUpdate, error) {
	var out fieldUpdate
	values := make(map[string]any, len(fields))
	for k, v := range fields {
		values[k] = v
	}
	if description, ok := values["description"].(string); ok && !hasKey(card, "description") {
		card.Description = description
		out.descriptionSet = true
		delete(values, "description")
	}
	for _, field := range typeFields {
		if _, wanted := values[field.Key]; wanted && field.Key != "" && !hasKey(card, field.Key) {
			card.Blocks = append(card.Blocks, field)
		}
	}
	for i := range card.Blocks {
		b := &card.Blocks[i]
		value, ok := values[b.Key]
		if b.Key == "" || !ok {
			continue
		}
		shaped, err := blockvalue.CoerceForBlock(b, value)
		if err != nil {
			return out, fmt.Errorf("field %q: %w", b.Key, err)
		}
		b.Value = shaped
		out.updated = append(out.updated, b.Key)
		delete(values, b.Key)
	}
	for k := range values {
		out.unknown = append(out.unknown, k)
	}
	sort.Strings(out.unknown)
	if len(out.updated) == 0 && !out.descriptionSet {
		return out, fmt.Errorf("no matching field keys; available keys: %s", strings.Join(blockKeys(card), ", "))
	}
	return out, nil
}
