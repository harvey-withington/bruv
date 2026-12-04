package cardtype

import (
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ListTemplates returns the repo's card templates.
func (c *Catalog) ListTemplates() ([]core.CardTemplate, error) {
	store, err := c.repo.GetUserTypeStore()
	if err != nil {
		return nil, err
	}
	if store.Templates == nil {
		return []core.CardTemplate{}, nil
	}
	return store.Templates, nil
}

// CreateTemplate adds a template.
func (c *Catalog) CreateTemplate(name string, blocks []core.Block) (core.CardTemplate, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return core.CardTemplate{}, core.Errorf(core.ErrInvalid, "a template needs a name")
	}
	if blocks == nil {
		blocks = []core.Block{}
	}
	tmpl := core.CardTemplate{ID: uuid.New().String(), Name: name, Blocks: blocks}
	err := c.update(func(store *core.UserTypeStore) error {
		store.Templates = append(store.Templates, tmpl)
		return nil
	})
	if err != nil {
		return core.CardTemplate{}, err
	}
	return tmpl, nil
}

// UpdateTemplate edits a template in place. Its id never changes, and it
// must keep a name.
func (c *Catalog) UpdateTemplate(id string, edit func(t *core.CardTemplate)) (core.CardTemplate, error) {
	var updated core.CardTemplate
	err := c.update(func(store *core.UserTypeStore) error {
		for i := range store.Templates {
			if store.Templates[i].ID != id {
				continue
			}
			t := store.Templates[i]
			edit(&t)
			t.ID = id
			if strings.TrimSpace(t.Name) == "" {
				return core.Errorf(core.ErrInvalid, "a template needs a name")
			}
			if t.Blocks == nil {
				t.Blocks = []core.Block{}
			}
			store.Templates[i] = t
			updated = t
			return nil
		}
		return core.Errorf(core.ErrNotFound, "no card template with id %q", id)
	})
	return updated, err
}

// DeleteTemplate deletes a template. Types that named it fall back to
// their schema, or to no fields.
func (c *Catalog) DeleteTemplate(id string) error {
	return c.update(func(store *core.UserTypeStore) error {
		for i, tmpl := range store.Templates {
			if tmpl.ID == id {
				store.Templates = append(store.Templates[:i], store.Templates[i+1:]...)
				return nil
			}
		}
		return core.Errorf(core.ErrNotFound, "no card template with id %q", id)
	})
}

// TemplateBlocks returns the blocks a card of the given type starts
// with, under fresh ids. Priority: the type's own template, then the
// built-in override's template, then the built-in schema.
func (c *Catalog) TemplateBlocks(cardType string) []core.Block {
	store, err := c.repo.GetUserTypeStore()
	if err != nil {
		// Read-only here: fall back to the schema, never write.
		slog.Warn("card types: store unreadable; using schema blocks only", "type", cardType, "err", err)
		store = core.UserTypeStore{}
	}

	// user-defined type template
	for _, ut := range store.Types {
		if ut.ID == cardType && ut.TemplateID != "" {
			for _, tmpl := range store.Templates {
				if tmpl.ID == ut.TemplateID {
					return cloneBlocksWithFreshIDs(tmpl.Blocks)
				}
			}
			break
		}
	}

	// builtin override template
	if ov, ok := store.BuiltinOverrides[cardType]; ok && ov.TemplateID != "" {
		for _, tmpl := range store.Templates {
			if tmpl.ID == ov.TemplateID {
				return cloneBlocksWithFreshIDs(tmpl.Blocks)
			}
		}
	}

	// built-in schema
	if c.registry != nil {
		if blocks := c.registry.SchemaToBlocks(cardType); len(blocks) > 0 {
			return blocks
		}
	}
	return nil
}

func cloneBlocksWithFreshIDs(blocks []core.Block) []core.Block {
	cloned := make([]core.Block, len(blocks))
	for i, b := range blocks {
		cloned[i] = b
		cloned[i].ID = uuid.New().String()
	}
	return cloned
}
