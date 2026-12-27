package app

import (
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
)

// CardSummary is a card as its tile shows it.
type CardSummary struct {
	ID            string     `json:"id"`
	Type          string     `json:"type"`
	Title         string     `json:"title"`
	Tags          []string   `json:"tags"`
	ProjectTagIDs []string   `json:"project_tag_ids"`
	DueDate       *time.Time `json:"due_date"`
	// HasDescription is true when the card has body text.
	HasDescription bool `json:"has_description"`
	// ChecklistDone and ChecklistTotal count the items of every checklist
	// on the card.
	ChecklistDone   int       `json:"checklist_done"`
	ChecklistTotal  int       `json:"checklist_total"`
	AttachmentCount int       `json:"attachment_count"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ProjectView is everything a project's page shows, in one call.
type ProjectView struct {
	Project    core.Project      `json:"project"`
	Categories []CategoryView    `json:"categories"`
	Tags       []core.ProjectTag `json:"tags"`
}

// CategoryView is a category and its cards, in order.
type CategoryView struct {
	core.Category
	Cards []CardSummary `json:"cards"`
}

// CardDetail is a card and where it is filed.
type CardDetail struct {
	Card        core.Card `json:"card"`
	CategoryIDs []string  `json:"category_ids"`
}

// CardDraft is a card to create.
type CardDraft struct {
	Title string `json:"title"`
	// Type is the card type's id; empty leaves the card untyped.
	Type string `json:"type,omitempty"`
	// CategoryID files the card at the end of a category; empty leaves it
	// unfiled.
	CategoryID string `json:"category_id,omitempty"`
	// ID is the id the card is to have, for a card a device made while it
	// was offline and already knows by that id. It must be a UUID no card
	// has; empty lets the vault choose.
	ID string `json:"id,omitempty"`
}

func summarize(card *core.Card) CardSummary {
	s := CardSummary{
		ID:              card.ID,
		Type:            card.Type,
		Title:           card.Title,
		Tags:            orEmpty(card.Tags),
		ProjectTagIDs:   orEmpty(card.ProjectTagIDs),
		DueDate:         card.DueDate,
		HasDescription:  strings.TrimSpace(card.Description) != "",
		AttachmentCount: len(card.FileAttachments),
		UpdatedAt:       card.UpdatedAt,
	}
	for _, block := range card.Blocks {
		if block.Type != core.BlockChecklist {
			continue
		}
		items, _ := block.Value.([]any)
		for _, item := range items {
			fields, _ := item.(map[string]any)
			s.ChecklistTotal++
			if done, _ := fields["done"].(bool); done {
				s.ChecklistDone++
			}
		}
	}
	return s
}

func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// GetProjectView returns a project's categories and their cards.
func (a *RepoAPI) GetProjectView(projectID string) (*ProjectView, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	categories, err := a.v.repo.ListCategories(project.brand, project.stream, project.Slug)
	if err != nil {
		return nil, err
	}
	tags, err := a.v.repo.ListProjectTags(project.brand, project.stream, project.Slug)
	if err != nil {
		return nil, err
	}
	if tags == nil {
		tags = []core.ProjectTag{}
	}
	view := &ProjectView{Project: project.Project, Categories: make([]CategoryView, 0, len(categories)), Tags: tags}
	for _, category := range categories {
		ids, err := a.v.index.ListCardIDsInCategory(category.ID)
		if err != nil {
			return nil, err
		}
		cards := make([]CardSummary, 0, len(ids))
		for _, id := range ids {
			card, err := a.v.repo.GetCard(id)
			if err != nil {
				continue // the index is ahead of a sync; the card isn't here (yet)
			}
			cards = append(cards, summarize(card))
		}
		view.Categories = append(view.Categories, CategoryView{Category: category, Cards: cards})
	}
	return view, nil
}

// GetCard returns a card and the categories it is filed in.
func (a *RepoAPI) GetCard(id string) (*CardDetail, error) {
	card, err := a.v.repo.GetCard(id)
	if err != nil {
		return nil, err
	}
	pins, err := a.v.repo.ListCardPins(id)
	if err != nil {
		return nil, err
	}
	h, err := a.v.loaded()
	if err != nil {
		return nil, err
	}
	detail := &CardDetail{Card: *card, CategoryIDs: make([]string, 0, len(pins))}
	for _, pin := range pins {
		// A pin can outlive its category (deleted here, or not synced
		// yet); the card is not filed anywhere a client could show.
		if _, exists := h.categories[pin.CategoryID]; exists {
			detail.CategoryIDs = append(detail.CategoryIDs, pin.CategoryID)
		}
	}
	return detail, nil
}

// CreateCard creates a card, with its type's fields if the draft names a
// type, filing it at the end of a category if the draft names one.
func (a *RepoAPI) CreateCard(draft CardDraft) (*core.Card, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	cardType := draft.Type
	if err := a.v.types.CheckType(cardType); err != nil {
		return nil, err
	}
	if draft.CategoryID != "" {
		category, err := a.v.category(draft.CategoryID)
		if err != nil {
			return nil, err
		}
		if !repo.CategoryAcceptsType(&category.Category, cardType) {
			return nil, core.Errorf(core.ErrInvalid, "%s doesn't take %s cards", category.Name, cardType)
		}
	}
	var card *core.Card
	var err error
	if draft.ID != "" {
		card, err = a.v.repo.CreateCardWithID(draft.ID, cardType, strings.TrimSpace(draft.Title))
	} else {
		card, err = a.v.repo.CreateCard(cardType, strings.TrimSpace(draft.Title))
	}
	if err != nil {
		return nil, err
	}
	if cardType != "" {
		typed, _, err := a.v.types.ApplyType(card.ID, cardType)
		if err != nil {
			// A typed card without its type's fields is a half-made card:
			// undo the create so a retry starts clean.
			_ = a.v.repo.DeleteCard(card.ID)
			return nil, err
		}
		card = typed
	}
	if draft.CategoryID != "" {
		if err := a.place(card.ID, "", draft.CategoryID, ""); err != nil {
			return nil, err
		}
	}
	a.logActivity(core.ActivityCreated, "", card.ID, card.Title, draft.CategoryID)
	return card, a.cardWritten(card)
}

// UpdateCard changes a card's content. Nil fields of the edit are left
// alone; an empty due date clears it. An edit that names the revision it
// was made against is a conflict, and writes nothing, once the card has
// moved on from it.
func (a *RepoAPI) UpdateCard(id string, edit core.CardEdit) (*core.Card, error) {
	var before core.Card
	card, err := a.v.repo.MutateCard(id, func(card *core.Card) error {
		if edit.ExpectedRev != nil && *edit.ExpectedRev != card.Rev {
			return core.Errorf(core.ErrConflict, "the card has changed since it was read")
		}
		before = *card // applyEdit replaces fields, never changes them in place
		return applyEdit(card, edit)
	})
	if err != nil {
		return nil, err
	}
	if edit.Tags != nil {
		a.shareTags(card)
	}
	a.logEdit(&before, card)
	return card, a.cardWritten(card)
}

// applyEdit writes the edit's fields onto the card, or says nothing
// changed.
func applyEdit(card *core.Card, edit core.CardEdit) error {
	changed := false
	if edit.Title != nil {
		title := strings.TrimSpace(*edit.Title)
		if title == "" {
			return core.Errorf(core.ErrInvalid, "a card needs a title")
		}
		changed = changed || title != card.Title
		card.Title = title
	}
	if edit.Description != nil {
		changed = changed || *edit.Description != card.Description
		card.Description = *edit.Description
	}
	if edit.DueDate != nil {
		var due *time.Time
		if *edit.DueDate != "" {
			parsed, err := time.Parse(time.RFC3339, *edit.DueDate)
			if err != nil {
				return core.Errorf(core.ErrInvalid, "%q is not a date", *edit.DueDate)
			}
			due = &parsed
		}
		changed = changed || (due == nil) != (card.DueDate == nil) || (due != nil && !due.Equal(*card.DueDate))
		card.DueDate = due
	}
	if edit.Tags != nil {
		changed = changed || !slices.Equal(*edit.Tags, card.Tags)
		card.Tags = orEmpty(*edit.Tags)
	}
	if edit.ProjectTagIDs != nil {
		changed = changed || !slices.Equal(*edit.ProjectTagIDs, card.ProjectTagIDs)
		card.ProjectTagIDs = orEmpty(*edit.ProjectTagIDs)
	}
	if edit.Blocks != nil {
		changed = true // blocks hold arbitrary values; comparing them costs more than the write
		card.Blocks = *edit.Blocks
		if card.Blocks == nil {
			card.Blocks = []core.Block{}
		}
		// An older client (or an import) may still send a retired type.
		core.UpgradeBlocks(card.ID, card.Blocks)
	}
	if !changed {
		return repo.ErrNoChange
	}
	return nil
}

// DeleteCard deletes a card from the vault, wherever it is filed.
func (a *RepoAPI) DeleteCard(id string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	pinnedIn, err := a.removeCard(id)
	if err != nil {
		return err
	}
	a.placementChanged(pinnedIn...)
	return nil
}

// removeCard deletes a card from the vault and the index, tells every
// client it is gone, and returns the categories it was filed in. The
// caller holds the write lock and says which projects changed.
func (a *RepoAPI) removeCard(id string) ([]string, error) {
	pins, err := a.v.repo.ListCardPins(id)
	if err != nil {
		return nil, err
	}
	title := ""
	if card, err := a.v.repo.GetCard(id); err == nil {
		title = card.Title
	}
	// Its agent goes with it: the run under way, and the history kept
	// outside the vault.
	a.forgetAgent(id)
	if err := a.v.repo.DeleteCard(id); err != nil {
		return nil, err
	}
	// Where it was filed is named now: its pins are gone with it.
	a.logActivity(core.ActivityDeleted, "", id, title, a.firstOf(pins))
	if err := a.v.index.DeleteCard(id); err != nil {
		return nil, err
	}
	a.v.hub.Publish(TopicCardDeleted, CardDeleted{CardID: id})
	a.v.chatsDeleted(chat.ChatRef{Kind: chat.KindCard, ID: id})
	return categoryIDs(pins), nil
}

// CopyCard duplicates a card into a category, before the card named
// (or at the end when beforeCardID is empty).
func (a *RepoAPI) CopyCard(id, categoryID, beforeCardID string) (*core.Card, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	if _, err := a.v.category(categoryID); err != nil {
		return nil, err
	}
	copied, err := a.v.repo.DuplicateCard(id)
	if err != nil {
		return nil, err
	}
	if err := a.place(copied.ID, "", categoryID, beforeCardID); err != nil {
		return nil, err
	}
	a.logActivity(core.ActivityCreated, "", copied.ID, copied.Title, categoryID)
	return copied, a.cardWritten(copied)
}

// PinCard files a card in one more category, before the card named (or
// at the end when beforeCardID is empty).
func (a *RepoAPI) PinCard(id, categoryID, beforeCardID string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	pins, _ := a.v.repo.ListCardPins(id)
	if err := a.place(id, "", categoryID, beforeCardID); err != nil {
		return err
	}
	// Pinning a card where it already is only moves it.
	if !slices.Contains(categoryIDs(pins), categoryID) {
		a.logActivity(core.ActivityPinned, "", id, a.cardTitle(id), categoryID)
	}
	return nil
}

// UnpinCard takes a card out of a category. The card stays in the vault.
func (a *RepoAPI) UnpinCard(id, categoryID string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	if err := a.v.repo.UnpinCard(id, categoryID); err != nil {
		return err
	}
	a.logActivity(core.ActivityUnpinned, "", id, a.cardTitle(id), categoryID)
	if err := a.reindexPins(id); err != nil {
		return err
	}
	a.placementChanged(categoryID)
	return nil
}

// cardTitle is a card's title, or "" if the card can't be read.
func (a *RepoAPI) cardTitle(id string) string {
	card, err := a.v.repo.GetCard(id)
	if err != nil {
		return ""
	}
	return card.Title
}

// MoveCard moves a card from one category to another, or within one,
// to sit before the card named (or at the end when beforeCardID is
// empty).
func (a *RepoAPI) MoveCard(id, fromCategoryID, toCategoryID, beforeCardID string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	return a.place(id, fromCategoryID, toCategoryID, beforeCardID)
}

// place puts a card in category `to` before card `before` ("" = the end),
// taking it out of category `from` if one is named, then renumbers the
// category so positions run 0..n with no gaps or ties. The caller holds
// the write lock.
func (a *RepoAPI) place(cardID, from, to, before string) error {
	category, err := a.v.category(to)
	if err != nil {
		return err
	}
	card, err := a.v.repo.GetCard(cardID)
	if err != nil {
		return err
	}
	if !repo.CategoryAcceptsType(&category.Category, card.Type) {
		return core.Errorf(core.ErrInvalid, "%s doesn't take %s cards", category.Name, card.Type)
	}

	order, err := a.v.index.ListCardIDsInCategory(to)
	if err != nil {
		return err
	}
	already := slices.Contains(order, cardID)
	if already && before == cardID && (from == "" || from == to) {
		return nil // dropped on itself: it is where it was
	}
	order = slices.DeleteFunc(order, func(id string) bool { return id == cardID })
	at := len(order)
	if i := slices.Index(order, before); before != "" && i >= 0 {
		at = i
	}
	order = slices.Insert(order, at, cardID)

	switch {
	case from != "" && from != to:
		err = a.v.repo.MoveCardToCategory(cardID, from, to, at)
	case already:
		err = a.v.repo.MoveCardInCategory(cardID, to, at)
	default:
		err = a.v.repo.PinCardAt(cardID, to, at)
	}
	if err != nil {
		return err
	}
	if err := a.reindexPins(cardID); err != nil {
		return err
	}
	if err := a.renumber(to, order, cardID); err != nil {
		return err
	}
	a.placementChanged(from, to)
	return nil
}

// renumber makes each card's position in the category its place in
// order, writing only the pins that are off. `placed` was just written.
func (a *RepoAPI) renumber(categoryID string, order []string, placed string) error {
	for position, id := range order {
		if id == placed {
			continue
		}
		pins, err := a.v.repo.ListCardPins(id)
		if err != nil {
			continue // a pin without its card: Revalidate's to report
		}
		i := slices.IndexFunc(pins, func(p core.Pin) bool { return p.CategoryID == categoryID })
		if i < 0 || pins[i].Position == position {
			continue
		}
		if err := a.v.repo.MoveCardInCategory(id, categoryID, position); err != nil {
			return err
		}
		pins[i].Position = position
		if err := a.v.index.IndexPins(id, pins); err != nil {
			return err
		}
	}
	return nil
}

func (a *RepoAPI) reindexPins(cardID string) error {
	pins, err := a.v.repo.ListCardPins(cardID)
	if err != nil {
		return err
	}
	return a.v.index.IndexPins(cardID, pins)
}

// cardWritten ends a change to a card's content: index it and tell every
// client.
func (a *RepoAPI) cardWritten(card *core.Card) error {
	if err := a.v.index.IndexCard(card, time.Now().UTC(), a.v.projectContext(card.ID)); err != nil {
		return err
	}
	a.v.hub.Publish(TopicCardUpdated, CardUpdated{Card: *card, Summary: summarize(card)})
	return nil
}

// placementChanged tells every client that the projects holding these
// categories have stale views.
func (a *RepoAPI) placementChanged(categoryIDs ...string) {
	a.projectsChanged(a.projectsOf(categoryIDs...))
}

// projectsOf is the projects the categories belong to, each once.
// Categories that are not in the hierarchy are passed over.
func (a *RepoAPI) projectsOf(categoryIDs ...string) []string {
	h, err := a.v.loaded()
	if err != nil {
		return nil
	}
	var projects []string
	for _, id := range categoryIDs {
		category, ok := h.categories[id]
		if !ok || slices.Contains(projects, category.ProjectID) {
			continue
		}
		projects = append(projects, category.ProjectID)
	}
	return projects
}

// projectsChanged tells every client which projects' views are stale.
func (a *RepoAPI) projectsChanged(projectIDs []string) {
	for _, id := range projectIDs {
		a.v.hub.Publish(TopicProjectChanged, ProjectChanged{ProjectID: id})
	}
}

func categoryIDs(pins []core.Pin) []string {
	ids := make([]string, len(pins))
	for i, pin := range pins {
		ids[i] = pin.CategoryID
	}
	return ids
}
