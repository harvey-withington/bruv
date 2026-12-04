package cardtype

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// CreateType adds a type of the repo's own, under an id slugged from its
// label (suffixed while taken). t.ID is ignored.
func (c *Catalog) CreateType(t core.UserCardType) (core.UserCardType, error) {
	t.Label = strings.TrimSpace(t.Label)
	if t.Label == "" {
		return core.UserCardType{}, core.Errorf(core.ErrInvalid, "a card type needs a label")
	}
	return c.createType(t, false)
}

// createType adds t to the store under an id slugged from its label
// (suffixed while taken). With refuseExisting, a label that already
// names a type (checked under the store's lock) is an error instead.
func (c *Catalog) createType(t core.UserCardType, refuseExisting bool) (core.UserCardType, error) {
	err := c.update(func(store *core.UserTypeStore) error {
		if refuseExisting {
			if id, ok := matchType(c.typeInfos(*store), t.Label); ok {
				return core.Errorf(core.ErrConflict, "card type %q already exists (id %s); use it instead of creating another", t.Label, id)
			}
		}
		t.ID = freeTypeID(*store, t.Label)
		store.Types = append(store.Types, t)
		return nil
	})
	if err != nil {
		return core.UserCardType{}, err
	}
	return t, nil
}

// freeTypeID slugs label into a type id not yet taken in store.
func freeTypeID(store core.UserTypeStore, label string) string {
	id := repo.Slugify(label)
	if id == "" {
		id = uuid.New().String()
	}
	base := id
	for i := 2; isTypeIDTaken(store, id); i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	return id
}

func isTypeIDTaken(store core.UserTypeStore, id string) bool {
	for _, t := range store.Types {
		if t.ID == id {
			return true
		}
	}
	return IsBuiltin(id)
}

// aiTypePalette colours AI-created card types deterministically: a type
// the model just created must never render as the grey unknown-type
// fallback. Hues match the builtin/seed families.
var aiTypePalette = []string{
	"#6366f1", "#ec4899", "#38bdf8", "#fb923c",
	"#22c55e", "#eab308", "#a855f7", "#14b8a6",
}

// hexColor is the colour shape card types store (#rgb or #rrggbb).
var hexColor = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// UnknownTypeError is ResolveType's refusal of a type name that matches
// nothing. Its message lists the available types so a model can retry
// with a real one.
type UnknownTypeError struct {
	Name      string
	Available []core.CardTypeInfo
}

func (e *UnknownTypeError) Error() string {
	names := make([]string, 0, len(e.Available))
	for _, t := range e.Available {
		if t.Label != "" && !strings.EqualFold(t.Label, t.ID) {
			names = append(names, fmt.Sprintf("%s (%s)", t.ID, t.Label))
		} else {
			names = append(names, t.ID)
		}
	}
	return fmt.Sprintf("unknown card type %q; available types: %s", e.Name, strings.Join(names, ", "))
}

// Unwrap gives the refusal its kind: it is meant for whoever named the
// type.
func (e *UnknownTypeError) Unwrap() error {
	return core.Errorf(core.ErrNotFound, "%s", e.Error())
}

// ResolveType canonicalises a card type named by an LLM surface (chat,
// agents, MCP) WITHOUT creating anything (ruling 2026-09-30: every LLM
// surface refuses an unknown type; creating one is a deliberate act, done
// with the explicit create_card_type tool). A case-insensitive match on
// the id or label of any existing type returns its canonical id; anything
// else is an *UnknownTypeError. Empty input resolves to the empty id (an
// untyped card).
func (c *Catalog) ResolveType(input string) (string, error) {
	name := strings.TrimSpace(input)
	if name == "" {
		return "", nil
	}
	types, loadErr := c.LoadTypes()
	if id, ok := matchType(types, name); ok {
		return id, nil
	}
	if loadErr != nil {
		// A user type may exist in the store we couldn't read.
		return "", fmt.Errorf("card type %q: %w", name, loadErr)
	}
	return "", &UnknownTypeError{Name: name, Available: types}
}

// CreateNamedType is the explicit "create a card type" act behind the
// create_card_type tool. Unlike CreateType (the settings UI, which
// suffixes a taken id) it refuses a label that already names a type, by
// id or label, case-insensitively, so a model can't mint near-duplicates.
// A blank colour gets a palette colour picked by name.
func (c *Catalog) CreateNamedType(label, color, description, aiHint string) (core.UserCardType, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return core.UserCardType{}, core.Errorf(core.ErrInvalid, "a card type needs a label")
	}
	color = strings.TrimSpace(color)
	if color != "" && !hexColor.MatchString(color) {
		return core.UserCardType{}, core.Errorf(core.ErrInvalid, "color %q is not a hex colour like #6366f1", color)
	}
	if color == "" {
		h := fnv.New32a()
		h.Write([]byte(strings.ToLower(label)))
		color = aiTypePalette[int(h.Sum32())%len(aiTypePalette)]
	}
	return c.createType(core.UserCardType{
		Label: label, Color: color, Description: strings.TrimSpace(description), AIHint: strings.TrimSpace(aiHint),
	}, true)
}

// FindOrCreateType returns the id of the type t.Label names (by id or
// label, case-insensitively, trimmed). When none does, t is created, with
// a template holding templateBlocks when given, in the same locked store
// write as the lookup, so concurrent callers never mint duplicates.
func (c *Catalog) FindOrCreateType(t core.UserCardType, templateBlocks []core.Block) (string, error) {
	t.Label = strings.TrimSpace(t.Label)
	if t.Label == "" {
		return "", core.Errorf(core.ErrInvalid, "a card type needs a label")
	}
	err := c.update(func(store *core.UserTypeStore) error {
		if id, ok := matchType(c.typeInfos(*store), t.Label); ok {
			t.ID = id
			return repo.ErrNoChange
		}
		addTypeWithTemplate(store, &t, templateBlocks)
		return nil
	})
	if err != nil {
		return "", err
	}
	return t.ID, nil
}

// addTypeWithTemplate appends t to the store under a free id, with a
// template of its own holding templateBlocks when there are any.
func addTypeWithTemplate(store *core.UserTypeStore, t *core.UserCardType, templateBlocks []core.Block) {
	if len(templateBlocks) > 0 {
		tmpl := core.CardTemplate{ID: uuid.New().String(), Name: t.Label, Blocks: templateBlocks}
		store.Templates = append(store.Templates, tmpl)
		t.TemplateID = tmpl.ID
	}
	t.ID = freeTypeID(*store, t.Label)
	store.Types = append(store.Types, *t)
}

// LookupTypeID matches input against the catalog by id or label, case
// insensitively, without creating anything. ok is false for an unknown
// type: the name the model gave is then the only handle there is.
func (c *Catalog) LookupTypeID(input string) (id string, ok bool) {
	return matchType(c.ListTypes(), input)
}

// matchType finds input among types by id or label, case-insensitively.
func matchType(types []core.CardTypeInfo, input string) (string, bool) {
	name := strings.TrimSpace(input)
	if name == "" {
		return "", false
	}
	for _, t := range types {
		if strings.EqualFold(t.ID, name) || strings.EqualFold(t.Label, name) {
			return t.ID, true
		}
	}
	return "", false
}

// UpdateType edits one of the repo's own types in place. Its id never
// changes, and it must keep a label.
func (c *Catalog) UpdateType(id string, edit func(t *core.UserCardType)) (core.UserCardType, error) {
	var updated core.UserCardType
	err := c.update(func(store *core.UserTypeStore) error {
		for i := range store.Types {
			if store.Types[i].ID != id {
				continue
			}
			t := store.Types[i]
			edit(&t)
			t.ID = id
			if strings.TrimSpace(t.Label) == "" {
				return core.Errorf(core.ErrInvalid, "a card type needs a label")
			}
			store.Types[i] = t
			updated = t
			return nil
		}
		return core.Errorf(core.ErrNotFound, "no card type with id %q", id)
	})
	return updated, err
}

// DeleteType deletes one of the repo's own types. Cards of that type
// keep it as their type.
func (c *Catalog) DeleteType(id string) error {
	return c.update(func(store *core.UserTypeStore) error {
		for i, t := range store.Types {
			if t.ID == id {
				store.Types = append(store.Types[:i], store.Types[i+1:]...)
				return nil
			}
		}
		return core.Errorf(core.ErrNotFound, "no card type with id %q", id)
	})
}

// UpdateBuiltinType edits the repo's override of a built-in type: its
// colour, icon and template. An emptied field goes back to the default.
func (c *Catalog) UpdateBuiltinType(id string, edit func(ov *core.BuiltinOverride)) error {
	if !IsBuiltin(id) {
		return core.Errorf(core.ErrNotFound, "card type %q is not a built-in type", id)
	}
	return c.update(func(store *core.UserTypeStore) error {
		if store.BuiltinOverrides == nil {
			store.BuiltinOverrides = make(map[string]core.BuiltinOverride)
		}
		ov := store.BuiltinOverrides[id]
		edit(&ov)
		store.BuiltinOverrides[id] = ov
		return nil
	})
}

// Type returns one type as a client lists it.
func (c *Catalog) Type(id string) (*core.CardTypeInfo, error) {
	types, err := c.LoadTypes()
	if err != nil {
		return nil, err
	}
	for _, t := range types {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, core.Errorf(core.ErrNotFound, "no card type with id %q", id)
}
