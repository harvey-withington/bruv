package app

import (
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/cardtype"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CardTypeDraft is a card type to create. Its id is made from the label.
type CardTypeDraft struct {
	Label       string `json:"label"`
	Color       string `json:"color,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Description string `json:"description,omitempty"`
	// AIHint tells a model when a card should be of this type.
	AIHint string `json:"ai_hint,omitempty"`
	// TemplateID names the card template whose blocks a card of this type
	// starts with.
	TemplateID string `json:"template_id,omitempty"`
}

// CardTypeEdit changes a card type. Nil fields are left alone. A built-in
// type takes only Color, Icon and TemplateID; emptying one of those puts
// its default back.
type CardTypeEdit struct {
	Label       *string `json:"label,omitempty"`
	Color       *string `json:"color,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	Description *string `json:"description,omitempty"`
	AIHint      *string `json:"ai_hint,omitempty"`
	TemplateID  *string `json:"template_id,omitempty"`
}

// CardTypeFromCardDraft is a card type to make out of a card's blocks.
type CardTypeFromCardDraft struct {
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
	Icon  string `json:"icon,omitempty"`
	// BlockIDs are the card's blocks that become the type's fields.
	BlockIDs []string `json:"block_ids"`
	// KeepValueBlockIDs are those of BlockIDs whose current value every
	// new card of the type starts with (a checklist's items, unticked).
	KeepValueBlockIDs []string `json:"keep_value_block_ids,omitempty"`
}

// CardTemplateDraft is a card template to create.
type CardTemplateDraft struct {
	Name   string       `json:"name"`
	Blocks []core.Block `json:"blocks"`
}

// CardTemplateEdit changes a card template. Nil fields are left alone.
type CardTemplateEdit struct {
	Name   *string       `json:"name,omitempty"`
	Blocks *[]core.Block `json:"blocks,omitempty"`
}

// ---- card types ------------------------------------------------------------

// ListCardTypes returns the built-in card types, as this vault has
// customised them, then the vault's own.
func (a *RepoAPI) ListCardTypes() ([]core.CardTypeInfo, error) {
	return a.v.types.LoadTypes()
}

// CreateCardType adds a card type to the vault.
func (a *RepoAPI) CreateCardType(draft CardTypeDraft) (*core.CardTypeInfo, error) {
	a.v.types.ListTypes() // seed first, so the new id can't collide with a seed type's
	created, err := a.v.types.CreateType(core.UserCardType{
		Label:       draft.Label,
		Color:       draft.Color,
		Icon:        strings.TrimSpace(draft.Icon),
		Description: draft.Description,
		AIHint:      draft.AIHint,
		TemplateID:  draft.TemplateID,
	})
	if err != nil {
		return nil, err
	}
	return a.v.types.Type(created.ID)
}

// UpdateCardType changes a card type. Of a built-in type only the
// colour, icon and template can change.
func (a *RepoAPI) UpdateCardType(id string, edit CardTypeEdit) (*core.CardTypeInfo, error) {
	var err error
	if cardtype.IsBuiltin(id) {
		if edit.Label != nil || edit.Description != nil || edit.AIHint != nil {
			return nil, core.Errorf(core.ErrInvalid, "%s is built in: only its colour, icon and template can change", id)
		}
		err = a.v.types.UpdateBuiltinType(id, func(ov *core.BuiltinOverride) {
			set(&ov.Color, edit.Color)
			set(&ov.Icon, edit.Icon)
			set(&ov.TemplateID, edit.TemplateID)
		})
	} else {
		_, err = a.v.types.UpdateType(id, func(t *core.UserCardType) {
			if edit.Label != nil {
				t.Label = strings.TrimSpace(*edit.Label)
			}
			set(&t.Color, edit.Color)
			set(&t.Icon, edit.Icon)
			set(&t.Description, edit.Description)
			set(&t.AIHint, edit.AIHint)
			set(&t.TemplateID, edit.TemplateID)
		})
	}
	if err != nil {
		return nil, err
	}
	return a.v.types.Type(id)
}

// DeleteCardType deletes one of the vault's own card types. Cards of
// that type keep it.
func (a *RepoAPI) DeleteCardType(id string) error {
	if cardtype.IsBuiltin(id) {
		return core.Errorf(core.ErrInvalid, "%s is built in and can't be deleted", id)
	}
	return a.v.types.DeleteType(id)
}

// CreateCardTypeFromCard makes a card type whose fields are the chosen
// blocks of a card, and makes the card one of that type.
func (a *RepoAPI) CreateCardTypeFromCard(cardID string, draft CardTypeFromCardDraft) (*core.CardTypeInfo, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	info, card, err := a.v.types.CreateTypeFromCard(cardID, core.UserCardType{
		Label: draft.Label,
		Color: draft.Color,
		Icon:  draft.Icon,
	}, draft.BlockIDs, draft.KeepValueBlockIDs)
	if err != nil {
		return nil, err
	}
	return &info, a.cardWritten(card)
}

// ApplyCardType makes a card one of the given type and adds the type's
// fields the card lacks; what the card already holds is kept. Applying
// the type a card already has adds the fields the type has gained since.
// An empty typeID leaves the card untyped.
func (a *RepoAPI) ApplyCardType(cardID, typeID string) (*core.Card, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	was := ""
	if before, err := a.v.repo.GetCard(cardID); err == nil {
		was = before.Type
	}
	card, changed, err := a.v.types.ApplyType(cardID, typeID)
	if err != nil || !changed {
		return card, err
	}
	if card.Type != was {
		a.logActivity(core.ActivityUpdatedType, card.Type, card.ID, card.Title, "")
	}
	return card, a.cardWritten(card)
}

// ---- card templates --------------------------------------------------------

// ListCardTemplates returns the vault's card templates.
func (a *RepoAPI) ListCardTemplates() ([]core.CardTemplate, error) {
	if _, err := a.v.types.LoadTypes(); err != nil { // the starter templates are seeded with the types
		return nil, err
	}
	return a.v.types.ListTemplates()
}

// CreateCardTemplate adds a card template to the vault.
func (a *RepoAPI) CreateCardTemplate(draft CardTemplateDraft) (*core.CardTemplate, error) {
	created, err := a.v.types.CreateTemplate(draft.Name, draft.Blocks)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateCardTemplate changes a card template's name or blocks. Cards
// already made from it are not touched.
func (a *RepoAPI) UpdateCardTemplate(id string, edit CardTemplateEdit) (*core.CardTemplate, error) {
	updated, err := a.v.types.UpdateTemplate(id, func(t *core.CardTemplate) {
		if edit.Name != nil {
			t.Name = strings.TrimSpace(*edit.Name)
		}
		set(&t.Blocks, edit.Blocks)
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteCardTemplate deletes a card template. Types that used it go back
// to their built-in fields, or to none.
func (a *RepoAPI) DeleteCardTemplate(id string) error {
	return a.v.types.DeleteTemplate(id)
}

// ---- moving card types between vaults ---------------------------------------

// ExportCardTypes returns the vault's own card types, its templates and
// its customisations of the built-in types as one document, for the
// client to save.
func (a *RepoAPI) ExportCardTypes() (*core.CardTypesExport, error) {
	doc, err := a.v.types.Export()
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// ImportCardTypes brings an exported document's card types and templates
// into the vault.
func (a *RepoAPI) ImportCardTypes(doc core.CardTypesExport, mode core.CardTypesImportMode) (*core.CardTypesImportResult, error) {
	a.v.types.ListTypes() // seed first, so the import meets what the vault will have anyway
	result, err := a.v.types.Import(doc, mode)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ImportCardTypesFromRepo brings another vault's card types and
// templates into this one.
func (a *RepoAPI) ImportCardTypesFromRepo(repoID string, mode core.CardTypesImportMode) (*core.CardTypesImportResult, error) {
	source, ok := a.repos.get(repoID)
	if !ok {
		return nil, core.Errorf(core.ErrNotFound, "no vault with id %q", repoID)
	}
	a.v.types.ListTypes()
	result, err := a.v.types.ImportFromRepo(source.Path, mode)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
