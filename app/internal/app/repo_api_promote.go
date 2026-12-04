package app

import (
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ProjectFromCard says what project to make of a card.
type ProjectFromCard struct {
	// StreamID is the stream the project goes in.
	StreamID string `json:"stream_id"`
	Name     string `json:"name"`
	// CopyDescription gives the project the card's description.
	CopyDescription bool `json:"copy_description,omitempty"`
}

// PromotedProject is a project made of a card, and the category of it
// the card was filed in.
type PromotedProject struct {
	Project  core.Project  `json:"project"`
	Category core.Category `json:"category"`
}

// CreateProjectFromCard makes a project of a card: a new project in the
// stream named, with the card filed in its first category. The card
// stays wherever else it is filed. A project the card can't be filed in
// is not kept.
func (a *RepoAPI) CreateProjectFromCard(cardID string, draft ProjectFromCard) (*PromotedProject, error) {
	if strings.TrimSpace(draft.Name) == "" {
		return nil, core.Errorf(core.ErrInvalid, "a project needs a name")
	}
	card, err := a.v.repo.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	promoted, err := a.promote(card, draft)
	if err != nil {
		return nil, err
	}
	// The card's tags become ones the new project offers. This takes the
	// write lock itself, so it comes after promote has let it go.
	a.shareTags(card)
	return promoted, nil
}

// promote does the part of CreateProjectFromCard that changes the tree
// and the card's placement, under the write lock.
func (a *RepoAPI) promote(card *core.Card, draft ProjectFromCard) (*PromotedProject, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(draft.StreamID)
	if err != nil {
		return nil, err
	}
	project, category, err := a.newProject(stream, draft.Name)
	if err != nil {
		return nil, err
	}
	// place looks the category up in the tree, so the tree is read again first.
	a.treeChanged()
	if err := a.place(card.ID, "", category.ID, ""); err != nil {
		_ = a.v.repo.DeleteProject(stream.brand, stream.Slug, project.Slug)
		a.treeChanged()
		return nil, err
	}
	a.logActivity(core.ActivityPinned, "", card.ID, card.Title, category.ID)
	if draft.CopyDescription && strings.TrimSpace(card.Description) != "" {
		// The project exists and holds the card: a description that won't
		// save is not worth undoing that for.
		described, err := a.v.repo.UpdateProject(stream.brand, stream.Slug, project.Slug, func(p *core.Project) {
			p.Description = card.Description
		})
		if err == nil {
			project = described
			a.treeChanged()
		}
	}
	return &PromotedProject{Project: *project, Category: *category}, nil
}
