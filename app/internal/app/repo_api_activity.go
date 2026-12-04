package app

import (
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

const (
	// defaultActivityLimit is how many entries ListActivity returns when
	// it isn't told.
	defaultActivityLimit = 50
	// maxActivityLimit is the most it returns, whatever it is told: the
	// log is read into memory to be merged.
	maxActivityLimit = 1000
)

// Place is where a card is filed: a category, and what it is in. The
// names are always there. An id is empty when the thing it names is no
// longer in the vault, so there is nothing to link to.
type Place struct {
	BrandID      string `json:"brand_id"`
	BrandName    string `json:"brand_name"`
	StreamID     string `json:"stream_id"`
	StreamName   string `json:"stream_name"`
	ProjectID    string `json:"project_id"`
	ProjectName  string `json:"project_name"`
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
}

// Activity is one thing someone did to a card.
type Activity struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	// ActorID tells writers apart (a device, or an AI model); Actor is
	// the name they went by then.
	ActorID string `json:"actor_id"`
	Actor   string `json:"actor"`
	// ActorType is "user" or "llm".
	ActorType string `json:"actor_type"`
	// Action is "created", "deleted", "updated_title", "updated_type",
	// "updated_field", "updated_tags", "updated_due_date", "pinned",
	// "unpinned" or "commented".
	Action string `json:"action"`
	// Field says what an update changed: "title", "description",
	// "content", "tags", "due date", or the new type's id.
	Field  string `json:"field,omitempty"`
	CardID string `json:"card_id"`
	// CardTitle is the card's title as it was then.
	CardTitle string `json:"card_title"`
	// CardExists is false once the card has been deleted.
	CardExists bool `json:"card_exists"`
	// Place is where the card was filed then; for "pinned" and
	// "unpinned", the category it was put in or taken out of. Null for a
	// card that was unfiled.
	Place *Place `json:"place"`
}

// ListActivity returns the most recent things done to cards in this
// vault, newest first, from every machine that shares it. A limit of
// zero or less means fifty; a thousand is the most. Nothing announces a
// new entry by itself:
// whatever is logged also publishes card.updated, card.deleted,
// project.changed or comments.changed.
func (a *RepoAPI) ListActivity(limit int) ([]Activity, error) {
	if limit <= 0 {
		limit = defaultActivityLimit
	}
	limit = min(limit, maxActivityLimit)
	entries, err := a.v.repo.ListActivity(limit)
	if err != nil {
		return nil, err
	}
	h, err := a.v.loaded()
	if err != nil {
		return nil, err
	}
	places := h.placeFinder()
	out := make([]Activity, len(entries))
	for i, e := range entries {
		out[i] = Activity{
			ID:         e.ID,
			Timestamp:  e.Timestamp,
			ActorID:    e.ActorID,
			Actor:      e.Actor,
			ActorType:  e.ActorType,
			Action:     e.Action,
			Field:      e.Field,
			CardID:     e.CardID,
			CardTitle:  e.CardTitle,
			CardExists: a.v.repo.CardExists(e.CardID),
			Place:      places.of(e),
		}
	}
	return out, nil
}

// place is the Place of a category that is in the hierarchy.
func (h *hierarchy) place(categoryID string) (Place, bool) {
	category, ok := h.categories[categoryID]
	if !ok {
		return Place{}, false
	}
	project := h.projects[category.ProjectID]
	return Place{
		BrandID:      project.BrandID,
		BrandName:    h.brands[project.BrandID].Name,
		StreamID:     project.StreamID,
		StreamName:   h.streams[project.StreamID].Name,
		ProjectID:    project.ID,
		ProjectName:  project.Name,
		CategoryID:   category.ID,
		CategoryName: category.Name,
	}, true
}

// placeFinder links activity entries to the hierarchy as it is now.
type placeFinder struct {
	h *hierarchy
	// bySlugs finds a project from the slugs older entries carry.
	bySlugs map[[3]string]string
	// byName finds a category from its project and the name those
	// entries carry.
	byName map[[2]string]string
}

func (h *hierarchy) placeFinder() *placeFinder {
	f := &placeFinder{h: h, bySlugs: map[[3]string]string{}, byName: map[[2]string]string{}}
	for id, project := range h.projects {
		f.bySlugs[[3]string{project.brand, project.stream, project.Slug}] = id
	}
	for id, category := range h.categories {
		f.byName[[2]string{category.ProjectID, category.Name}] = id
	}
	return f
}

// of is where an entry says its card was: the names as they were, and
// the ids of what is still there. Entries from BRUV 1.0 carry no ids;
// theirs are found from the slugs, which hold until a rename.
func (f *placeFinder) of(e core.ActivityEntry) *Place {
	if e.ProjectName == "" && e.ProjectID == "" && e.ProjectSlug == "" {
		return nil
	}
	place := &Place{BrandName: e.BrandName, StreamName: e.StreamName, ProjectName: e.ProjectName, CategoryName: e.CategoryName}
	projectID := e.ProjectID
	if projectID == "" {
		projectID = f.bySlugs[[3]string{e.BrandSlug, e.StreamSlug, e.ProjectSlug}]
	}
	project, ok := f.h.projects[projectID]
	if !ok {
		return place
	}
	place.BrandID, place.StreamID, place.ProjectID = project.BrandID, project.StreamID, project.ID
	categoryID := e.CategoryID
	if categoryID == "" {
		categoryID = f.byName[[2]string{project.ID, e.CategoryName}]
	}
	if category, ok := f.h.categories[categoryID]; ok && category.ProjectID == project.ID {
		place.CategoryID = category.ID
	}
	return place
}

// logActivity records that this BRUV's user did something to a card.
// categoryID is where: the category acted on, or "" for the first one
// the card is filed in. It never fails: a log that can't be written must
// not undo, or seem to undo, what was done.
func (a *RepoAPI) logActivity(action, field, cardID, cardTitle, categoryID string) {
	entry := core.ActivityEntry{
		ID:        uuid.NewString(),
		Timestamp: time.Now().UTC(),
		ActorType: core.ActorUser,
		Action:    action,
		Field:     field,
		CardID:    cardID,
		CardTitle: cardTitle,
	}
	entry.ActorID, entry.Actor = a.v.actor()
	if a.llmActor != "" {
		entry.ActorType, entry.ActorID, entry.Actor = core.ActorLLM, a.llmActor, a.llmActor
	}
	if categoryID == "" {
		categoryID = a.firstCategory(cardID)
	}
	if h, err := a.v.loaded(); err == nil {
		if category, ok := h.categories[categoryID]; ok {
			place, _ := h.place(categoryID)
			entry.BrandSlug, entry.StreamSlug, entry.ProjectSlug = category.brand, category.stream, category.project
			entry.BrandName, entry.StreamName, entry.ProjectName, entry.CategoryName = place.BrandName, place.StreamName, place.ProjectName, place.CategoryName
			entry.BrandID, entry.StreamID, entry.ProjectID, entry.CategoryID = place.BrandID, place.StreamID, place.ProjectID, place.CategoryID
		}
	}
	a.v.repo.AppendActivity(entry)
}

// firstCategory is the first category a card is filed in that is still
// in the hierarchy, or "".
func (a *RepoAPI) firstCategory(cardID string) string {
	pins, err := a.v.repo.ListCardPins(cardID)
	if err != nil {
		return ""
	}
	return a.firstOf(pins)
}

// firstOf is the first of the pins' categories still in the hierarchy.
func (a *RepoAPI) firstOf(pins []core.Pin) string {
	h, err := a.v.loaded()
	if err != nil {
		return ""
	}
	for _, pin := range pins {
		if _, ok := h.categories[pin.CategoryID]; ok {
			return pin.CategoryID
		}
	}
	return ""
}

// logEdit records what an edit changed, one entry for each part.
func (a *RepoAPI) logEdit(before, after *core.Card) {
	for _, part := range editedParts(before, after) {
		a.logActivity(part.action, part.field, after.ID, after.Title, "")
	}
}

type editedPart struct{ action, field string }

// editedParts names the parts of a card that differ after an edit.
func editedParts(before, after *core.Card) []editedPart {
	var parts []editedPart
	if after.Title != before.Title {
		parts = append(parts, editedPart{core.ActivityUpdatedTitle, "title"})
	}
	if after.Description != before.Description {
		parts = append(parts, editedPart{core.ActivityUpdatedField, "description"})
	}
	if (before.DueDate == nil) != (after.DueDate == nil) || (after.DueDate != nil && !after.DueDate.Equal(*before.DueDate)) {
		parts = append(parts, editedPart{core.ActivityUpdatedDate, "due date"})
	}
	if !slices.Equal(before.Tags, after.Tags) || !slices.Equal(before.ProjectTagIDs, after.ProjectTagIDs) {
		parts = append(parts, editedPart{core.ActivityUpdatedTags, "tags"})
	}
	if len(before.Blocks)+len(after.Blocks) > 0 && !reflect.DeepEqual(before.Blocks, after.Blocks) {
		parts = append(parts, editedPart{core.ActivityUpdatedField, "content"})
	}
	return parts
}
