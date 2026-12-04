package app

import (
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// RepoAPI is what a client can ask of one vault. Everything is addressed
// by id; where a thing lives on disk is the service's business.
type RepoAPI struct {
	v *vault
	// repos is the machine's list of vaults, for what reaches into another.
	repos *registry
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
	if err := a.v.repo.DeleteBrand(brand.Slug); err != nil {
		return err
	}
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
	if err := a.v.repo.DeleteStream(stream.brand, stream.Slug); err != nil {
		return err
	}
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

// CreateProject adds a project at the end of a stream.
func (a *RepoAPI) CreateProject(streamID, name string) (*core.Project, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(streamID)
	if err != nil {
		return nil, err
	}
	project, err := a.v.repo.CreateProject(stream.brand, stream.Slug, strings.TrimSpace(name))
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	return project, nil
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

// DeleteCategory deletes a category. Its cards stay in the vault; those
// filed nowhere else become unfiled.
func (a *RepoAPI) DeleteCategory(id string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	category, err := a.v.category(id)
	if err != nil {
		return err
	}
	if err := a.v.repo.DeleteCategory(category.brand, category.stream, category.project, category.Slug); err != nil {
		return err
	}
	a.treeChanged()
	return a.v.refreshIndex()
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
