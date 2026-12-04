package mcp

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Tools that find and read: the hierarchy, a project's cards, search,
// what changed lately, one card.

// defaultListLimit is how many cards search_cards and recent_cards
// return when they aren't told.
const defaultListLimit = 20

func listBrands(v *app.Tools, _ args) (any, error) {
	tree, err := v.GetTree()
	if err != nil {
		return nil, err
	}
	brands := make([]core.Brand, len(tree.Brands))
	for i, b := range tree.Brands {
		brands[i] = b.Brand
	}
	return brands, nil
}

func listStreams(v *app.Tools, a args) (any, error) {
	loc := a.location()
	if loc.brand == "" {
		return nil, errors.New("brand is required")
	}
	s, err := walk(v, loc, toBrand, false)
	if err != nil {
		return nil, err
	}
	streams := make([]core.Stream, len(s.brand.Streams))
	for i, st := range s.brand.Streams {
		streams[i] = st.Stream
	}
	return streams, nil
}

func listProjects(v *app.Tools, a args) (any, error) {
	loc := a.location()
	if loc.brand == "" || loc.stream == "" {
		return nil, errors.New("brand and stream are required")
	}
	s, err := walk(v, loc, toStream, false)
	if err != nil {
		return nil, err
	}
	projects := make([]core.Project, len(s.stream.Projects))
	for i, p := range s.stream.Projects {
		projects[i] = p.Project
	}
	return projects, nil
}

func listCategories(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	if s.project.Categories == nil {
		return []core.Category{}, nil
	}
	return s.project.Categories, nil
}

func listCardTypes(v *app.Tools, _ args) (any, error) {
	return v.ListCardTypes()
}

// cardLine is enough of a card to pick it out without paying for its
// blocks.
type cardLine struct {
	CardID   string     `json:"card_id"`
	Title    string     `json:"title"`
	Type     string     `json:"type"`
	Position int        `json:"position"`
	DueDate  *time.Time `json:"due_date,omitempty"`
	Tags     []string   `json:"tags,omitempty"`
}

// categoryCards is one category of a project and its cards, in order.
type categoryCards struct {
	Category   string     `json:"category"`
	CategoryID string     `json:"category_id"`
	Cards      []cardLine `json:"cards"`
}

// listCards lists a project's cards by category, or one category's.
// Nothing is created: a place that isn't there is an error.
func listCards(v *app.Tools, a args) (any, error) {
	loc := a.location()
	if loc.brand == "" || loc.stream == "" || loc.project == "" {
		return nil, errors.New("brand, stream and project are required (category is optional)")
	}
	s, err := walk(v, loc, toProject, false)
	if err != nil {
		return nil, err
	}
	view, err := v.GetProjectView(s.project.ID)
	if err != nil {
		return nil, err
	}
	out := []categoryCards{}
	for _, category := range view.Categories {
		if loc.category != "" && !strings.EqualFold(category.Name, loc.category) && !strings.EqualFold(category.Slug, loc.category) {
			continue
		}
		entry := categoryCards{Category: category.Name, CategoryID: category.ID, Cards: make([]cardLine, len(category.Cards))}
		for i, card := range category.Cards {
			entry.Cards[i] = cardLine{CardID: card.ID, Title: card.Title, Type: card.Type, Position: i, DueDate: card.DueDate, Tags: card.Tags}
		}
		out = append(out, entry)
	}
	if loc.category != "" && len(out) == 0 {
		return nil, fmt.Errorf("category %q not found in that project", loc.category)
	}
	return out, nil
}

func searchCards(v *app.Tools, a args) (any, error) {
	query := a.str("query")
	if query == "" {
		return nil, errors.New("query is required")
	}
	return v.SearchCards(query, listLimit(a))
}

// recentCard is a card that changed lately, shaped as a search result is,
// with when it changed.
type recentCard struct {
	app.CardSearchResult
	UpdatedAt time.Time `json:"updated_at"`
}

func recentCards(v *app.Tools, a args) (any, error) {
	recent, err := v.ListRecentCards(listLimit(a))
	if err != nil {
		return nil, err
	}
	out := make([]recentCard, len(recent))
	for i, card := range recent {
		var filed []string
		for _, place := range card.Places {
			context := place.BrandName + " › " + place.StreamName + " › " + place.ProjectName
			if !slices.Contains(filed, context) {
				filed = append(filed, context)
			}
		}
		out[i] = recentCard{
			CardSearchResult: app.CardSearchResult{CardID: card.ID, Title: card.Title, Type: card.Type, ProjectContext: strings.Join(filed, " ")},
			UpdatedAt:        card.UpdatedAt,
		}
	}
	return out, nil
}

func listLimit(a args) int {
	if limit := a.integer("limit", defaultListLimit); limit > 0 {
		return limit
	}
	return defaultListLimit
}

// namedCard is a card with the project tags and members it holds by id
// named beside them, so a model needn't look them up, or mix them up.
type namedCard struct {
	*core.Card
	LabelNames  []string `json:"label_names,omitempty"`
	MemberNames []string `json:"member_names,omitempty"`
}

func getCard(v *app.Tools, a args) (any, error) {
	id := a.str("card_id")
	if id == "" {
		return nil, errors.New("card_id is required")
	}
	detail, err := v.GetCard(id)
	if err != nil {
		return nil, err
	}
	card := &detail.Card
	if len(card.ProjectTagIDs) == 0 && len(card.Members) == 0 {
		return card, nil
	}
	view := namedCard{Card: card}
	view.LabelNames, view.MemberNames = v.CardTagNames(card)
	return view, nil
}
