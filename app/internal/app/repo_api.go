package app

import (
	"strings"

	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
)

// RepoAPI is what a client can ask of one vault. Everything is addressed
// by id; where a thing lives on disk is the service's business.
type RepoAPI struct {
	v *vault
	// repos is the machine's list of vaults, for what reaches into another.
	repos *registry
	// urls signs the URLs attachments are fetched with.
	urls *urlSigner
	// llmActor, when set, is the model whose doing this API's changes
	// are: the activity log files them under it, not under the user.
	llmActor string
}

// Tree is a vault's whole hierarchy, in display order.
type Tree struct {
	Brands []BrandNode `json:"brands"`
}

// BrandNode is a brand and the streams in it.
type BrandNode struct {
	core.Brand
	Streams []StreamNode `json:"streams"`
}

// StreamNode is a stream and the projects in it.
type StreamNode struct {
	core.Stream
	Projects []ProjectNode `json:"projects"`
}

// ProjectNode is a project and its categories.
type ProjectNode struct {
	core.Project
	Categories []core.Category `json:"categories"`
}

// NodeEdit changes what every level of the hierarchy has. Nil fields are
// left alone.
type NodeEdit struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Icon        *string `json:"icon,omitempty"`
}

// BrandEdit changes a brand. Nil fields are left alone.
type BrandEdit struct {
	NodeEdit
	Logo         *string `json:"logo,omitempty"`
	Website      *string `json:"website,omitempty"`
	SystemPrompt *string `json:"system_prompt,omitempty"`
}

// CategoryEdit changes a category. Nil fields are left alone; an empty
// AcceptedTypes means every card type is accepted.
type CategoryEdit struct {
	NodeEdit
	AcceptedTypes *[]string `json:"accepted_types,omitempty"`
}

// GetTree returns the vault's whole hierarchy in one call.
func (a *RepoAPI) GetTree() (Tree, error) {
	h, err := a.v.loaded()
	if err != nil {
		return Tree{}, err
	}
	return h.tree, nil
}

// treeChanged ends a change to the hierarchy: the cached tree is stale,
// the index's project names may be, and every client should reload.
func (a *RepoAPI) treeChanged() {
	a.v.forget()
	// Read back at once rather than when next asked for: the cached tree
	// is what the file watcher holds the disk against, to tell this change
	// from one made outside the app (see treeOnDisk).
	_, _ = a.v.loaded()
	a.v.hub.Publish(TopicTreeChanged, TreeChanged{})
}

// newName is the name an edit asks for, if it asks for a different one.
func newName(edit NodeEdit, current string) (string, bool) {
	if edit.Name == nil {
		return "", false
	}
	name := strings.TrimSpace(*edit.Name)
	return name, name != current
}

func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

// ---- brands ----------------------------------------------------------------

// CreateBrand adds a brand at the end.
func (a *RepoAPI) CreateBrand(name string) (*core.Brand, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.repo.CreateBrand(strings.TrimSpace(name))
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return brand, nil
}

// UpdateBrand changes a brand's name or details.
func (a *RepoAPI) UpdateBrand(id string, edit BrandEdit) (*core.Brand, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.brand(id)
	if err != nil {
		return nil, err
	}
	defer a.treeChanged()
	slug := brand.Slug
	if name, changed := newName(edit.NodeEdit, brand.Name); changed {
		renamed, err := a.v.repo.RenameBrand(slug, name)
		if err != nil {
			return nil, err
		}
		slug = renamed.Slug
	}
	return a.v.repo.UpdateBrand(slug, func(b *core.Brand) {
		set(&b.Description, edit.Description)
		set(&b.Icon, edit.Icon)
		set(&b.Logo, edit.Logo)
		set(&b.Website, edit.Website)
		set(&b.SystemPrompt, edit.SystemPrompt)
	})
}

// DeleteBrand deletes a brand and everything in it. Cards stay in the
// vault, unfiled.
func (a *RepoAPI) DeleteBrand(id string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.brand(id)
	if err != nil {
		return err
	}
	projects := a.v.projectChats(func(p projectAt) bool { return p.brand == brand.Slug })
	if err := a.v.repo.DeleteBrand(brand.Slug); err != nil {
		return err
	}
	a.v.chatsDeleted(projects...)
	a.treeChanged()
	return a.v.refreshIndex()
}

// ReorderBrands sets the order of the brands.
func (a *RepoAPI) ReorderBrands(ids []string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	slugs, err := slugsOf(ids, a.v.brand, func(b core.Brand) string { return b.Slug })
	if err != nil {
		return err
	}
	if err := a.v.repo.ReorderBrands(slugs); err != nil {
		return err
	}
	a.treeChanged()
	return nil
}

// CopyBrand duplicates a brand with its streams, projects and categories.
func (a *RepoAPI) CopyBrand(id string) (*core.Brand, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.brand(id)
	if err != nil {
		return nil, err
	}
	copied, err := a.v.repo.CopyBrand(brand.Slug)
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return copied, nil
}

// ---- streams ---------------------------------------------------------------

// CreateStream adds a stream at the end of a brand.
func (a *RepoAPI) CreateStream(brandID, name string) (*core.Stream, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.brand(brandID)
	if err != nil {
		return nil, err
	}
	stream, err := a.v.repo.CreateStream(brand.Slug, strings.TrimSpace(name))
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return stream, nil
}

// UpdateStream changes a stream's name or details.
func (a *RepoAPI) UpdateStream(id string, edit NodeEdit) (*core.Stream, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(id)
	if err != nil {
		return nil, err
	}
	defer a.treeChanged()
	slug := stream.Slug
	if name, changed := newName(edit, stream.Name); changed {
		renamed, err := a.v.repo.RenameStream(stream.brand, slug, name)
		if err != nil {
			return nil, err
		}
		slug = renamed.Slug
	}
	return a.v.repo.UpdateStream(stream.brand, slug, func(s *core.Stream) {
		set(&s.Description, edit.Description)
		set(&s.Icon, edit.Icon)
	})
}

// DeleteStream deletes a stream and everything in it. Cards stay in the
// vault, unfiled.
func (a *RepoAPI) DeleteStream(id string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(id)
	if err != nil {
		return err
	}
	projects := a.v.projectChats(func(p projectAt) bool { return p.brand == stream.brand && p.stream == stream.Slug })
	if err := a.v.repo.DeleteStream(stream.brand, stream.Slug); err != nil {
		return err
	}
	a.v.chatsDeleted(projects...)
	a.treeChanged()
	return a.v.refreshIndex()
}

// ReorderStreams sets the order of a brand's streams.
func (a *RepoAPI) ReorderStreams(brandID string, ids []string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	brand, err := a.v.brand(brandID)
	if err != nil {
		return err
	}
	slugs, err := slugsOf(ids, a.v.stream, func(s streamAt) string { return s.Slug })
	if err != nil {
		return err
	}
	if err := a.v.repo.ReorderStreams(brand.Slug, slugs); err != nil {
		return err
	}
	a.treeChanged()
	return nil
}

// MoveStream moves a stream, with everything in it, to another brand.
func (a *RepoAPI) MoveStream(id, toBrandID string) (*core.Stream, error) {
	return a.relocateStream(id, toBrandID, a.v.repo.MoveStream)
}

// CopyStream duplicates a stream, with its projects and categories, into
// a brand.
func (a *RepoAPI) CopyStream(id, toBrandID string) (*core.Stream, error) {
	return a.relocateStream(id, toBrandID, a.v.repo.CopyStream)
}

func (a *RepoAPI) relocateStream(id, toBrandID string, do func(fromBrand, stream, toBrand string) (*core.Stream, error)) (*core.Stream, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(id)
	if err != nil {
		return nil, err
	}
	to, err := a.v.brand(toBrandID)
	if err != nil {
		return nil, err
	}
	result, err := do(stream.brand, stream.Slug, to.Slug)
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return result, a.v.refreshIndex()
}

// ---- projects --------------------------------------------------------------

// CreateProject adds a project at the end of a stream, with the category
// every project starts with.
func (a *RepoAPI) CreateProject(streamID, name string) (*core.Project, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(streamID)
	if err != nil {
		return nil, err
	}
	project, _, err := a.newProject(stream, name)
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return project, nil
}

// newProject creates a project and its first category, or neither: a
// project that can't be given its category is taken away again. The
// caller holds the write lock and says the tree changed.
func (a *RepoAPI) newProject(stream streamAt, name string) (*core.Project, *core.Category, error) {
	project, err := a.v.repo.CreateProject(stream.brand, stream.Slug, strings.TrimSpace(name))
	if err != nil {
		return nil, nil, err
	}
	category, err := a.v.repo.CreateCategory(stream.brand, stream.Slug, project.Slug, a.v.firstCategoryName(), 0)
	if err != nil {
		_ = a.v.repo.DeleteProject(stream.brand, stream.Slug, project.Slug)
		return nil, nil, err
	}
	return project, category, nil
}

// UpdateProject changes a project's name or details.
func (a *RepoAPI) UpdateProject(id string, edit NodeEdit) (*core.Project, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(id)
	if err != nil {
		return nil, err
	}
	defer a.treeChanged()
	slug := project.Slug
	if name, changed := newName(edit, project.Name); changed {
		renamed, err := a.v.repo.RenameProject(project.brand, project.stream, slug, name)
		if err != nil {
			return nil, err
		}
		slug = renamed.Slug
	}
	return a.v.repo.UpdateProject(project.brand, project.stream, slug, func(p *core.Project) {
		set(&p.Description, edit.Description)
		set(&p.Icon, edit.Icon)
	})
}

// DeleteProject deletes a project and its categories. Cards stay in the
// vault, unfiled.
func (a *RepoAPI) DeleteProject(id string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(id)
	if err != nil {
		return err
	}
	if err := a.v.repo.DeleteProject(project.brand, project.stream, project.Slug); err != nil {
		return err
	}
	a.v.chatsDeleted(chat.ChatRef{Kind: chat.KindProject, ID: id})
	a.treeChanged()
	return a.v.refreshIndex()
}

// ReorderProjects sets the order of a stream's projects.
func (a *RepoAPI) ReorderProjects(streamID string, ids []string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(streamID)
	if err != nil {
		return err
	}
	slugs, err := slugsOf(ids, a.v.project, func(p projectAt) string { return p.Slug })
	if err != nil {
		return err
	}
	if err := a.v.repo.ReorderProjects(stream.brand, stream.Slug, slugs); err != nil {
		return err
	}
	a.treeChanged()
	return nil
}

// MoveProject moves a project, with its categories, to another stream.
func (a *RepoAPI) MoveProject(id, toStreamID string) (*core.Project, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, to, err := a.projectAndStream(id, toStreamID)
	if err != nil {
		return nil, err
	}
	moved, err := a.v.repo.MoveProject(project.brand, project.stream, project.Slug, to.brand, to.Slug)
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return moved, a.v.refreshIndex()
}

// CopyProject duplicates a project, with its categories, into a stream.
func (a *RepoAPI) CopyProject(id, toStreamID string) (*core.Project, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, to, err := a.projectAndStream(id, toStreamID)
	if err != nil {
		return nil, err
	}
	copied, err := a.v.repo.CopyProject(project.brand, project.stream, project.Slug, to.brand, to.Slug, -1)
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return copied, nil
}

func (a *RepoAPI) projectAndStream(projectID, streamID string) (projectAt, streamAt, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return projectAt{}, streamAt{}, err
	}
	stream, err := a.v.stream(streamID)
	return project, stream, err
}

// ---- categories ------------------------------------------------------------

// CreateCategory adds a category at the end of a project.
func (a *RepoAPI) CreateCategory(projectID, name string) (*core.Category, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	existing, err := a.v.repo.ListCategories(project.brand, project.stream, project.Slug)
	if err != nil {
		return nil, err
	}
	category, err := a.v.repo.CreateCategory(project.brand, project.stream, project.Slug, strings.TrimSpace(name), len(existing))
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return category, nil
}

// UpdateCategory changes a category's name, details or accepted card
// types.
func (a *RepoAPI) UpdateCategory(id string, edit CategoryEdit) (*core.Category, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	category, err := a.v.category(id)
	if err != nil {
		return nil, err
	}
	defer a.treeChanged()
	slug := category.Slug
	if name, changed := newName(edit.NodeEdit, category.Name); changed {
		renamed, err := a.v.repo.RenameCategory(category.brand, category.stream, category.project, slug, name)
		if err != nil {
			return nil, err
		}
		slug = renamed.Slug
	}
	return a.v.repo.UpdateCategory(category.brand, category.stream, category.project, slug, func(c *core.Category) {
		set(&c.Description, edit.Description)
		set(&c.Icon, edit.Icon)
		set(&c.AcceptedTypes, edit.AcceptedTypes)
	})
}

// CategoryCardsFate says what becomes of the cards in a category that is
// being deleted. The zero value leaves them in the vault: those filed
// nowhere else become unfiled.
type CategoryCardsFate struct {
	// MoveToCategoryID files the cards at the end of another category of
	// the same project, in the order they had.
	MoveToCategoryID string `json:"move_to_category_id,omitempty"`
	// DeleteCards deletes the cards from the vault, wherever else they
	// are filed.
	DeleteCards bool `json:"delete_cards,omitempty"`
}

// DeleteCategory deletes a category, doing with its cards what the fate
// says: by default they stay in the vault (unfiled, if filed nowhere
// else); they can move to another category of the project, which must
// accept every one of them or nothing moves; or they can be deleted from
// the vault, wherever else they are filed. A project keeps at least one
// category: its last one can't be deleted.
func (a *RepoAPI) DeleteCategory(id string, cards CategoryCardsFate) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	category, err := a.v.category(id)
	if err != nil {
		return err
	}
	siblings, err := a.v.repo.ListCategories(category.brand, category.stream, category.project)
	if err != nil {
		return err
	}
	if len(siblings) <= 1 {
		return core.Errorf(core.ErrInvalid, "%s is the last category of %s; a project needs at least one", category.Name, category.projectName)
	}
	touched, err := a.settleCategoryCards(category, cards)
	// Named before the category goes and told after, so a client reloading
	// a project sees it without the category. Cards moved or deleted
	// before a failure stay so: clients hear of them either way.
	stale := a.projectsOf(touched...)
	defer a.projectsChanged(stale)
	if err != nil {
		return err
	}
	if err := a.v.repo.DeleteCategory(category.brand, category.stream, category.project, category.Slug); err != nil {
		return err
	}
	a.treeChanged()
	return a.v.refreshIndex()
}

// settleCategoryCards moves or deletes the cards of a category about to
// be deleted, and returns the categories whose cards changed. Nothing is
// returned, and nothing has changed, when the fate is refused.
func (a *RepoAPI) settleCategoryCards(category categoryAt, fate CategoryCardsFate) ([]string, error) {
	if fate == (CategoryCardsFate{}) {
		return nil, nil
	}
	if fate.DeleteCards && fate.MoveToCategoryID != "" {
		return nil, core.Errorf(core.ErrInvalid, "the cards of %s can be moved or deleted, not both", category.Name)
	}
	// The pin files say what the category holds; the index can lag a sync
	// and would leave cards behind.
	pins, err := a.v.repo.ListCardsInCategory(category.ID)
	if err != nil {
		return nil, err
	}
	if fate.DeleteCards {
		return a.deleteCategoryCards(category, pins)
	}
	return a.moveCategoryCards(category, fate.MoveToCategoryID, pins)
}

// moveCategoryCards appends a category's cards to another category of
// its project. Every card is checked against what the destination
// accepts first, so a refusal moves nothing.
func (a *RepoAPI) moveCategoryCards(from categoryAt, toID string, pins []core.Pin) ([]string, error) {
	to, err := a.v.category(toID)
	if err != nil {
		return nil, err
	}
	if to.ID == from.ID || to.ProjectID != from.ProjectID {
		return nil, core.Errorf(core.ErrInvalid, "the cards of %s can only move to another category of its project", from.Name)
	}
	cardIDs := make([]string, 0, len(pins))
	for _, pin := range pins {
		card, err := a.v.repo.GetCard(pin.CardID)
		if err != nil {
			continue // a pin without its card: there is nothing to move
		}
		if !repo.CategoryAcceptsType(&to.Category, card.Type) {
			return nil, core.Errorf(core.ErrInvalid, "%s doesn't take %s cards (%q); nothing was moved", to.Name, card.Type, card.Title)
		}
		cardIDs = append(cardIDs, pin.CardID)
	}
	existing, err := a.v.repo.ListCardsInCategory(to.ID)
	if err != nil {
		return nil, err
	}
	end := 0
	for _, pin := range existing {
		end = max(end, pin.Position+1)
	}
	touched := []string{from.ID, to.ID}
	for i, cardID := range cardIDs {
		if err := a.v.repo.MoveCardToCategory(cardID, from.ID, to.ID, end+i); err != nil {
			return touched, err
		}
		if err := a.reindexPins(cardID); err != nil {
			return touched, err
		}
	}
	return touched, nil
}

// deleteCategoryCards deletes a category's cards from the vault.
func (a *RepoAPI) deleteCategoryCards(category categoryAt, pins []core.Pin) ([]string, error) {
	touched := []string{category.ID}
	for _, pin := range pins {
		pinnedIn, err := a.removeCard(pin.CardID)
		if core.CodeOf(err) == core.ErrNotFound {
			continue // a pin without its card: there is nothing to delete
		}
		if err != nil {
			return touched, err
		}
		touched = append(touched, pinnedIn...)
	}
	return touched, nil
}

// ReorderCategories sets the order of a project's categories.
func (a *RepoAPI) ReorderCategories(projectID string, ids []string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return err
	}
	slugs, err := slugsOf(ids, a.v.category, func(c categoryAt) string { return c.Slug })
	if err != nil {
		return err
	}
	if err := a.v.repo.ReorderCategories(project.brand, project.stream, project.Slug, slugs); err != nil {
		return err
	}
	a.treeChanged()
	return nil
}
