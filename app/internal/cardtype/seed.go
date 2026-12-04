package cardtype

import (
	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// seedTypes are pre-installed as user types on first run.
var seedTypes = []core.UserCardType{
	{ID: "feature", Label: "Feature", Color: "#6366f1"},
	{ID: "episode", Label: "Episode", Color: "#ec4899"},
}

// ensureSeeded adds the seed types to a store that has never had them.
func ensureSeeded(store *core.UserTypeStore) bool {
	if store.Seeded {
		return false
	}
	store.Seeded = true
	store.Types = append(store.Types, seedTypes...)
	return true
}

// ensureStarterTemplates gives a store its starter templates, once: one
// per schema, wired to the type of the same id that has no template yet.
func (c *Catalog) ensureStarterTemplates(store *core.UserTypeStore) bool {
	reg := c.registry
	if store.StarterTemplatesSeeded || reg == nil {
		return false
	}
	store.StarterTemplatesSeeded = true

	if store.BuiltinOverrides == nil {
		store.BuiltinOverrides = make(map[string]core.BuiltinOverride)
	}

	schemaTemplateIDs := make(map[string]string)
	for _, typeName := range reg.List() {
		blocks := reg.SchemaToBlocks(typeName)
		if len(blocks) == 0 {
			continue
		}
		name := typeName
		if sc := reg.Get(typeName); sc != nil && sc.Name != "" {
			name = sc.Name
		}
		tmpl := core.CardTemplate{ID: uuid.New().String(), Name: name, Blocks: blocks}
		store.Templates = append(store.Templates, tmpl)
		schemaTemplateIDs[typeName] = tmpl.ID
	}

	for i, ut := range store.Types {
		if ut.TemplateID == "" {
			if tid, ok := schemaTemplateIDs[ut.ID]; ok {
				store.Types[i].TemplateID = tid
			}
		}
	}

	for _, bt := range BuiltinTypes {
		if tid, ok := schemaTemplateIDs[bt.ID]; ok {
			ov := store.BuiltinOverrides[bt.ID]
			if ov.TemplateID == "" {
				ov.TemplateID = tid
				store.BuiltinOverrides[bt.ID] = ov
			}
		}
	}

	return true
}

// ensureMissingBuiltinTemplates gives every built-in type that has a
// schema but no template a template made from the schema.
func (c *Catalog) ensureMissingBuiltinTemplates(store *core.UserTypeStore) bool {
	reg := c.registry
	if reg == nil {
		return false
	}
	if store.BuiltinOverrides == nil {
		store.BuiltinOverrides = make(map[string]core.BuiltinOverride)
	}
	changed := false
	for _, bt := range BuiltinTypes {
		ov := store.BuiltinOverrides[bt.ID]
		if ov.TemplateID != "" {
			continue
		}
		blocks := reg.SchemaToBlocks(bt.ID)
		if len(blocks) == 0 {
			continue
		}
		name := bt.Label
		if sc := reg.Get(bt.ID); sc != nil && sc.Name != "" {
			name = sc.Name
		}
		tmpl := core.CardTemplate{ID: uuid.New().String(), Name: name, Blocks: blocks}
		store.Templates = append(store.Templates, tmpl)
		ov.TemplateID = tmpl.ID
		store.BuiltinOverrides[bt.ID] = ov
		changed = true
	}
	return changed
}
