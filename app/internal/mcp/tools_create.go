package mcp

import (
	"errors"
	"fmt"
	"slices"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/cardtype"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Tools that make things: the levels of the hierarchy, cards, card types.

func createBrand(v *app.Tools, a args) (any, error) {
	name := a.str("name")
	if name == "" {
		return nil, errors.New("name is required")
	}
	brand, err := v.CreateBrand(name)
	if err != nil {
		return nil, err
	}
	// The brand is made; a description that doesn't take is no reason to
	// say it wasn't.
	if description := a.str("description"); description != "" {
		if described, err := v.UpdateBrand(brand.ID, app.BrandEdit{NodeEdit: app.NodeEdit{Description: &description}}); err == nil {
			brand = described
		}
	}
	return brand, nil
}

func createStream(v *app.Tools, a args) (any, error) {
	loc, name := a.location(), a.str("name")
	if loc.brand == "" || name == "" {
		return nil, errors.New("brand and name are required")
	}
	s, err := walk(v, loc, toBrand, true)
	if err != nil {
		return nil, err
	}
	stream, err := v.CreateStream(s.brand.ID, name)
	if err != nil {
		return nil, err
	}
	if description := a.str("description"); description != "" {
		if described, err := v.UpdateStream(stream.ID, app.NodeEdit{Description: &description}); err == nil {
			stream = described
		}
	}
	return stream, nil
}

func createProject(v *app.Tools, a args) (any, error) {
	loc, name := a.location(), a.str("name")
	if loc.brand == "" || loc.stream == "" || name == "" {
		return nil, errors.New("brand, stream and name are required")
	}
	s, err := walk(v, loc, toStream, true)
	if err != nil {
		return nil, err
	}
	project, err := v.CreateProject(s.stream.ID, name)
	if err != nil {
		return nil, err
	}
	if description := a.str("description"); description != "" {
		if described, err := v.UpdateProject(project.ID, app.NodeEdit{Description: &description}); err == nil {
			project = described
		}
	}
	return project, nil
}

func createCategory(v *app.Tools, a args) (any, error) {
	loc, name := a.location(), a.str("name")
	if loc.brand == "" || loc.stream == "" || loc.project == "" || name == "" {
		return nil, errors.New("brand, stream, project and name are required")
	}
	s, err := walk(v, loc, toProject, true)
	if err != nil {
		return nil, err
	}
	category, err := v.CreateCategory(s.project.ID, name)
	if err != nil {
		return nil, err
	}
	// It is made at the end; anywhere else is a reorder.
	others := s.project.Categories
	if position := a.integer("position", len(others)); position >= 0 && position < len(others) {
		ids := make([]string, len(others))
		for i, c := range others {
			ids[i] = c.ID
		}
		if err := v.ReorderCategories(s.project.ID, slices.Insert(ids, position, category.ID)); err != nil {
			return nil, err
		}
		category.Position = position
	}
	return category, nil
}

// cardSpec is a card to create and fill in one call.
type cardSpec struct {
	title       string
	cardType    string // the id or label of a type; empty is the default type
	description string
	dueDate     string
	tags        []string
	blocks      []core.Block
	location    location // empty leaves the card unfiled
}

// parseCardSpec reads create_card's arguments, and says everything that
// is wrong with them at once.
func parseCardSpec(a args) (cardSpec, error) {
	spec := cardSpec{
		title:       a.str("title"),
		cardType:    a.str("card_type"),
		description: a.str("description"),
		dueDate:     a.str("due_date"),
		tags:        a.strs("tags"),
		location:    a.location(),
	}
	var problems []error
	if spec.title == "" {
		problems = append(problems, errors.New("title is required"))
	}
	if !spec.location.empty() && !spec.location.complete() {
		problems = append(problems, errors.New("to file the card, provide all of brand, stream, project and category (or none to leave it in the inbox)"))
	}
	if spec.dueDate != "" {
		if _, err := parseDueDate(spec.dueDate); err != nil {
			problems = append(problems, fmt.Errorf("due_date: %w", err))
		}
	}
	blocks, err := parseBlocks(a["blocks"])
	if err != nil {
		problems = append(problems, err)
	} else if err := checkNewKeys(&core.Card{}, blocks); err != nil {
		problems = append(problems, err)
	}
	spec.blocks = blocks
	return spec, errors.Join(problems...)
}

// createCard makes a card and puts everything in it, making any level of
// the place it is filed that isn't there. What can be refused (the type,
// a category that doesn't take the type) is refused before the card
// exists, and a card that can't then be filled is deleted again: a
// refused create never leaves a card behind for each retry to add to.
func createCard(v *app.Tools, a args) (any, error) {
	spec, err := parseCardSpec(a)
	if err != nil {
		return nil, err
	}
	typeID := cardtype.DefaultType
	if spec.cardType != "" {
		if typeID, err = v.ResolveCardType(spec.cardType); err != nil {
			return nil, typeError(err)
		}
	}
	draft := app.CardDraft{Title: spec.title, Type: typeID}
	pinnedTo := "inbox (unfiled)"
	if !spec.location.empty() {
		category, breadcrumb, err := ensureCategory(v, spec.location)
		if err != nil {
			return nil, err
		}
		draft.CategoryID, pinnedTo = category.ID, breadcrumb
	}
	card, err := v.CreateCard(draft)
	if err != nil {
		return nil, err
	}
	if len(spec.tags) > 0 || spec.description != "" || spec.dueDate != "" || len(spec.blocks) > 0 {
		_, _, err := v.EditCard(card.ID, func(card *core.Card) error {
			if len(spec.tags) > 0 {
				card.Tags = spec.tags
			}
			if spec.description != "" {
				card.Description = spec.description
			}
			if spec.dueDate != "" {
				if err := setDueDate(card, spec.dueDate); err != nil {
					return err
				}
			}
			return fillOrAppend(card, spec.blocks)
		})
		if err != nil {
			if undo := v.DeleteCard(card.ID); undo != nil {
				return nil, fmt.Errorf("%w (and removing the half-made card %s failed: %v)", err, card.ID, undo)
			}
			return nil, err
		}
	}
	return map[string]any{"card_id": card.ID, "title": card.Title, "type": card.Type, "pinned_to": pinnedTo}, nil
}

// typeError is the refusal of a card type, with the way out spelled out
// when the name is one no type has: pick a real one, or make one only if
// the user asked for a new type.
func typeError(err error) error {
	var unknown *cardtype.UnknownTypeError
	if errors.As(err, &unknown) {
		return fmt.Errorf("%w. Use one of these; call create_card_type first only if the user asked for a new type", err)
	}
	return err
}

// createCardType is the deliberate act of adding a card type. Types are
// the user's own words, so the description tells a model to do this only
// when asked, or when nothing there fits.
func createCardType(v *app.Tools, a args) (any, error) {
	label := a.str("label")
	if label == "" {
		return nil, errors.New("label is required")
	}
	created, err := v.CreateNamedCardType(app.CardTypeDraft{
		Label: label, Color: a.str("color"), Description: a.str("description"), AIHint: a.str("ai_hint"),
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": created.ID, "label": created.Label, "color": created.Color}, nil
}
