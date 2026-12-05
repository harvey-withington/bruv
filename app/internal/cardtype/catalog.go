// Package cardtype is a repo's card type catalog: the built-in types and
// their schemas, the repo's own types, its reusable templates, and its
// customisations of the built-ins. It also applies a type's template to a
// card.
//
// Template merges are non-destructive by design: existing block values
// are preserved, template blocks with keys already on the card are
// skipped, only missing keys are appended. Applying a card's own type
// again relies on this being safe to do at any time.
package cardtype

import (
	"fmt"
	"log/slog"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// Catalog is one repo's card types and templates.
type Catalog struct {
	repo     *repo.Repository
	registry *Registry
	changed  func()
}

// New builds the catalog of a repo. registry holds the built-in schemas
// and may be nil (no schema descriptions, no starter templates). changed,
// if given, is called after every change a caller makes to the types or
// templates; seeding the defaults is not such a change.
func New(r *repo.Repository, registry *Registry, changed func()) *Catalog {
	if changed == nil {
		changed = func() {}
	}
	return &Catalog{repo: r, registry: registry, changed: changed}
}

// BuiltinTypes defines the built-in card types in display order.
var BuiltinTypes = []core.CardTypeInfo{
	{ID: "brainstorm", Label: "Brainstorm", Color: "#84cc16", Builtin: true},
	{ID: "task", Label: "Task", Color: "#38bdf8", Builtin: true},
	{ID: "reference", Label: "Reference", Color: "#fb923c", Builtin: true},
	{ID: "agent", Label: "Agent", Color: "#ef4444", Builtin: true},
}

// DefaultType is the type given to a card created by an LLM surface
// (MCP, chat, agents) that names none. Always a built-in, so it exists
// in every repo and can never mint a phantom type.
const DefaultType = "brainstorm"

// IsBuiltin reports whether id names a built-in type.
func IsBuiltin(id string) bool {
	for _, b := range BuiltinTypes {
		if b.ID == id {
			return true
		}
	}
	return false
}

// TypeExists reports whether id names an existing card type exactly.
// It fails closed: when the user type store can't be read only the
// built-ins exist, so a user type is refused rather than guessed at.
func (c *Catalog) TypeExists(id string) bool {
	types, _ := c.LoadTypes() // built-ins survive a load error
	for _, t := range types {
		if t.ID == id {
			return true
		}
	}
	return false
}

// ListTypes returns all card types (built-in first, then the repo's
// own). A store that can't be read is logged and yields the built-ins
// only; callers that can report the failure use LoadTypes.
func (c *Catalog) ListTypes() []core.CardTypeInfo {
	types, err := c.LoadTypes()
	if err != nil {
		slog.Error("card types: user type store unreadable; listing built-ins only", "err", err)
	}
	return types
}

// LoadTypes is ListTypes with the store's load error. On a load error it
// returns the built-ins alone and writes NOTHING: seeding after a failed
// read would overwrite card_types.json with the seed types and wipe
// every user type and template.
func (c *Catalog) LoadTypes() ([]core.CardTypeInfo, error) {
	store, err := c.loadSeededStore()
	return c.typeInfos(store), err
}

// loadSeededStore reads the card types store, seeding the defaults it
// lacks under the store's lock. A failed seed write still returns the
// store as read; a failed read returns an empty store and the error.
func (c *Catalog) loadSeededStore() (core.UserTypeStore, error) {
	store, err := c.repo.UpdateUserTypeStore(func(store *core.UserTypeStore) error {
		dirty := ensureSeeded(store)
		dirty = c.ensureStarterTemplates(store) || dirty
		dirty = c.ensureMissingBuiltinTemplates(store) || dirty
		if !dirty {
			return repo.ErrNoChange
		}
		return nil
	})
	if err == nil {
		return store, nil
	}
	// The load failed (nothing was written), or the seed write did.
	if store, loadErr := c.repo.GetUserTypeStore(); loadErr == nil {
		slog.Warn("card types: saving seeded defaults failed", "err", err)
		return store, nil
	}
	return core.UserTypeStore{}, fmt.Errorf("load card types: %w", err)
}

// typeInfos lists the built-in types (with the store's overrides) then
// the store's user types. Each id is listed once: an older vault may
// hold a user type with a built-in's id (1.0 seeded a "task" of its
// own), and the built-in, which every lookup finds first, is the one.
func (c *Catalog) typeInfos(store core.UserTypeStore) []core.CardTypeInfo {
	result := make([]core.CardTypeInfo, 0, len(BuiltinTypes)+len(store.Types))
	listed := make(map[string]bool, cap(result))
	for _, b := range BuiltinTypes {
		info := b
		if c.registry != nil {
			if sch := c.registry.Get(b.ID); sch != nil {
				info.Description = sch.Description
			}
		}
		if ov, ok := store.BuiltinOverrides[b.ID]; ok {
			if ov.Color != "" {
				info.Color = ov.Color
			}
			if ov.Icon != "" {
				info.Icon = ov.Icon
			}
			if ov.TemplateID != "" {
				info.TemplateID = ov.TemplateID
			}
		}
		result = append(result, info)
		listed[b.ID] = true
	}
	for _, t := range store.Types {
		if listed[t.ID] {
			continue
		}
		result = append(result, userTypeInfo(t))
		listed[t.ID] = true
	}
	return result
}

func userTypeInfo(t core.UserCardType) core.CardTypeInfo {
	return core.CardTypeInfo{
		ID: t.ID, Label: t.Label, Color: t.Color, Icon: t.Icon,
		Description: t.Description, AIHint: t.AIHint,
		TemplateID: t.TemplateID, Builtin: false,
	}
}

// update is the locked read-modify-write of the card types store
// (repo.UpdateUserTypeStore): an unreadable store is never overwritten.
// A write that happened is announced.
func (c *Catalog) update(fn func(store *core.UserTypeStore) error) error {
	wrote := false
	_, err := c.repo.UpdateUserTypeStore(func(store *core.UserTypeStore) error {
		err := fn(store)
		wrote = err == nil
		return err
	})
	if err != nil {
		return err
	}
	if wrote {
		c.changed()
	}
	return nil
}

// ValidateFields checks a card's fields against its type's schema,
// returning what is wrong (nothing if valid).
func (c *Catalog) ValidateFields(cardType string, fields map[string]any) []string {
	if c.registry == nil {
		return []string{"schema registry not loaded"}
	}
	return c.registry.Validate(cardType, fields)
}
