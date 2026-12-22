package app

import (
	"os"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
)

// Tools is one vault as a model's tools reach it (the MCP server now;
// chat and agents when they land): everything a client can ask through
// RepoAPI, and the few things only a tool needs. A model names things
// loosely and changes one part of a card at a time, so it needs a card
// type found by its label, and an edit made on a fresh read of the card.
//
// Tools is not part of the client contract: no transport dispatches to it
// by name.
type Tools struct {
	*RepoAPI
	// Origin is the scheme://host the tools' client reached this server
	// at, so an address a tool gives back (a large attachment's) is whole;
	// "" when it isn't known, and the address is the server's path.
	Origin string
}

// Tools is one vault for a model's tools, opening it on first use.
func (s *Service) Tools(id string) (*Tools, error) {
	api, err := s.Repo(id)
	if err != nil {
		return nil, err
	}
	return &Tools{RepoAPI: api}, nil
}

// ErrUnchanged, returned from an EditCard closure, means there is nothing
// to save: the card is returned as it was read and nobody is told.
var ErrUnchanged = repo.ErrNoChange

// VaultName is the vault's name, or its id while it has none.
func (t *Tools) VaultName() string {
	if name := t.v.repo.Manifest.Name; name != "" {
		return name
	}
	return t.v.repo.Manifest.ID
}

// EditCard changes a card with fn, run on a fresh read of the card under
// its lock, so an edit saved meanwhile is built on rather than lost. fn
// may change the title, description, due date, tags and blocks; the type
// has its own way (ApplyCardType). An error from fn leaves the card as it
// was. It returns the saved card and the parts that changed, of "title",
// "description", "due_date", "tags" and "blocks".
func (t *Tools) EditCard(id string, fn func(card *core.Card) error) (*core.Card, []string, error) {
	var before core.Card
	var parts []editedPart
	card, err := t.v.repo.MutateCard(id, func(card *core.Card) error {
		before = *card
		// fn may change these in place; what they were is still needed.
		before.Tags = slices.Clone(card.Tags)
		before.ProjectTagIDs = slices.Clone(card.ProjectTagIDs)
		before.Blocks = slices.Clone(card.Blocks)
		if err := fn(card); err != nil {
			return err
		}
		if card.Type != before.Type {
			return core.Errorf(core.ErrInvalid, "an edit can't change a card's type")
		}
		card.Title = strings.TrimSpace(repo.SanitizeText(card.Title))
		if card.Title == "" {
			return core.Errorf(core.ErrInvalid, "a card needs a title")
		}
		card.Description = repo.SanitizeText(card.Description)
		for i, tag := range card.Tags {
			card.Tags[i] = repo.SanitizeText(tag)
		}
		if parts = editedParts(&before, card); len(parts) == 0 {
			return ErrUnchanged
		}
		return nil
	})
	if err != nil || len(parts) == 0 {
		return card, nil, err
	}
	changed := make([]string, len(parts))
	for i, part := range parts {
		changed[i] = editedPartNames[part.field]
		if part.field == "tags" {
			t.shareTags(card)
		}
	}
	t.logEdit(&before, card)
	return card, changed, t.cardWritten(card)
}

// editedPartNames is what EditCard calls each part of a card that
// editedParts tells apart.
var editedPartNames = map[string]string{
	"title": "title", "description": "description", "due date": "due_date", "tags": "tags", "content": "blocks",
}

// ResolveCardType is the id of the card type a model named, by its id or
// its label, whatever the case. A name no type has is refused with the
// types there are; nothing is ever created. An empty name is the empty
// id: an untyped card.
func (t *Tools) ResolveCardType(name string) (string, error) {
	return t.v.types.ResolveType(name)
}

// CreateNamedCardType adds a card type, refusing a label that already
// names one (CreateCardType, the settings screen's, makes a second). An
// empty colour is picked from the label.
func (t *Tools) CreateNamedCardType(draft CardTypeDraft) (*core.CardTypeInfo, error) {
	t.v.types.ListTypes() // seed first, so the label meets the seed types too
	created, err := t.v.types.CreateNamedType(draft.Label, draft.Color, draft.Description, draft.AIHint)
	if err != nil {
		return nil, err
	}
	return t.v.types.Type(created.ID)
}

// CardTypeFields is the blocks a card of the given type starts with,
// empty and under fresh ids; none for an untyped card.
func (t *Tools) CardTypeFields(typeID string) []core.Block {
	if typeID == "" {
		return nil
	}
	return t.v.types.TemplateBlocks(typeID)
}

// AttachmentContent is an attachment and its bytes.
type AttachmentContent struct {
	core.FileAttachment
	// ServedMime is the type the bytes are served as, which is asked of
	// the name again when the record's own is unknown.
	ServedMime string
	Data       []byte
}

// ReadAttachment returns an attachment's bytes.
func (t *Tools) ReadAttachment(cardID, attachmentID string) (*AttachmentContent, error) {
	att, err := t.v.repo.GetCardAttachment(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(t.v.repo.AttachmentPath(cardID, attachmentID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, core.Errorf(core.ErrNotFound, "the file of attachment %q is missing from the vault", att.Name)
		}
		return nil, err
	}
	return &AttachmentContent{FileAttachment: *att, ServedMime: repo.ServedMime(att), Data: data}, nil
}

// CardTagNames names the project tags and members a card holds by id,
// from the first project it is filed in, in the card's order. An id that
// project doesn't know is returned as it is.
func (t *Tools) CardTagNames(card *core.Card) (tags, members []string) {
	tagName, memberName := map[string]string{}, map[string]string{}
	if h, err := t.v.loaded(); err == nil {
		if category, ok := h.categories[t.firstCategory(card.ID)]; ok {
			if list, err := t.v.repo.ListProjectTags(category.brand, category.stream, category.project); err == nil {
				for _, tag := range list {
					tagName[tag.ID] = tag.Name
				}
			}
			if list, err := t.v.repo.ListProjectMembers(category.brand, category.stream, category.project); err == nil {
				for _, m := range list {
					memberName[m.ID] = m.FullName
					if m.FullName == "" {
						memberName[m.ID] = m.Username
					}
				}
			}
		}
	}
	named := func(ids []string, names map[string]string) []string {
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			if name := names[id]; name != "" {
				out = append(out, name)
			} else {
				out = append(out, id)
			}
		}
		return out
	}
	return named(card.ProjectTagIDs, tagName), named(card.Members, memberName)
}

// ProjectTags returns a project's tags.
func (t *Tools) ProjectTags(projectID string) ([]core.ProjectTag, error) {
	project, err := t.v.project(projectID)
	if err != nil {
		return nil, err
	}
	return t.v.repo.ListProjectTags(project.brand, project.stream, project.Slug)
}
