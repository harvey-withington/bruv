package importer

import (
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// ExportFormatVersion is the version of ProjectExport's shape. It changes
// when a field is renamed or taken away, never for one added, so that
// whatever reads an export can refuse one it doesn't understand.
const ExportFormatVersion = 1

// exportSource names what made an export.
const exportSource = "bruv"

// ProjectExport is a project as one document: its categories, its tags,
// its cards with where they are filed and what was said of them. It
// stands alone, apart from attachments, whose bytes stay in the vault.
// The field names are BRUV 1.0's ("labels" are the project's tags).
type ProjectExport struct {
	FormatVersion int       `json:"format_version"`
	ExportedAt    time.Time `json:"exported_at"`
	// Source is always "bruv".
	Source     string               `json:"source"`
	BrandSlug  string               `json:"brand_slug"`
	StreamSlug string               `json:"stream_slug"`
	Project    core.Project         `json:"project"`
	Categories []core.Category      `json:"categories"`
	Labels     []core.ProjectTag    `json:"labels"`
	Members    []core.ProjectMember `json:"members,omitempty"`
	Cards      []ExportedCard       `json:"cards"`
	// TagColors are the vault-wide colours of the tags these cards have.
	TagColors map[string]string `json:"tag_colors,omitempty"`
}

// ExportedCard is a card, the first of the project's categories it is
// filed in, and its comments.
type ExportedCard struct {
	Card       core.Card `json:"card"`
	CategoryID string    `json:"category_id"`
	Position   int       `json:"position"`
	// OtherPins are the project's other categories the card is filed in.
	OtherPins []ExportedPin  `json:"other_pins,omitempty"`
	Comments  []core.Comment `json:"comments,omitempty"`
}

// ExportedPin is a card's place in one category.
type ExportedPin struct {
	CategoryID string `json:"category_id"`
	Position   int    `json:"position"`
}

// ExportProject reads a project into a ProjectExport. Each card is there
// once, under the first category that holds it, in the categories' order
// and then the cards'.
func ExportProject(r *repo.Repository, brandSlug, streamSlug, projectSlug string) (*ProjectExport, error) {
	project, err := r.GetProject(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	categories, err := r.ListCategories(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	tags, err := r.ListProjectTags(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	members, err := r.ListProjectMembers(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	colors, err := r.GetTagColors()
	if err != nil {
		return nil, err
	}

	export := &ProjectExport{
		FormatVersion: ExportFormatVersion,
		ExportedAt:    time.Now().UTC(),
		Source:        exportSource,
		BrandSlug:     brandSlug,
		StreamSlug:    streamSlug,
		Project:       *project,
		Categories:    append([]core.Category{}, categories...),
		Labels:        append([]core.ProjectTag{}, tags...),
		Members:       members,
		Cards:         []ExportedCard{},
		TagColors:     map[string]string{},
	}
	at := map[string]int{} // a card's place in export.Cards, by its id
	for _, category := range categories {
		pins, err := r.ListCardsInCategory(category.ID)
		if err != nil {
			return nil, err
		}
		for _, pin := range pins {
			if i, seen := at[pin.CardID]; seen {
				export.Cards[i].OtherPins = append(export.Cards[i].OtherPins, ExportedPin{CategoryID: pin.CategoryID, Position: pin.Position})
				continue
			}
			card, err := r.GetCard(pin.CardID)
			if err != nil {
				continue // a pin without its card: there is nothing to export
			}
			comments, err := r.GetCardComments(card.ID)
			if err != nil {
				return nil, err
			}
			if card.Tags == nil {
				card.Tags = []string{}
			}
			if card.Blocks == nil {
				card.Blocks = []core.Block{}
			}
			// Only the colours of tags these cards have: the rest of the
			// vault's are no part of this project.
			for _, tag := range card.Tags {
				if color, ok := colors[tag]; ok {
					export.TagColors[tag] = color
				}
			}
			at[card.ID] = len(export.Cards)
			export.Cards = append(export.Cards, ExportedCard{Card: *card, CategoryID: pin.CategoryID, Position: pin.Position, Comments: comments.Comments})
		}
	}
	return export, nil
}
