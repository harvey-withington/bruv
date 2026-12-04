package repo

import (
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CategoryAcceptsType returns true if the category allows the given card type.
// An empty or nil AcceptedTypes means all types are accepted.
// Untyped cards (empty string) are always accepted — they haven't been classified yet.
func CategoryAcceptsType(cat *core.Category, cardType string) bool {
	if cardType == "" {
		return true
	}
	if len(cat.AcceptedTypes) == 0 {
		return true
	}
	for _, t := range cat.AcceptedTypes {
		if t == cardType {
			return true
		}
	}
	return false
}

// CreateCategory creates a new Category within a Project.
func (r *Repository) CreateCategory(brandSlug, streamSlug, projectSlug, name string, position int) (*core.Category, error) {
	project, err := r.GetProject(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}

	baseSlug := Slugify(name)
	if baseSlug == "" {
		return nil, core.Errorf(core.ErrInvalid, "%q is not a usable category name", name)
	}
	slug := uniqueSlug(baseSlug, func(s string) bool { return fileExists(r.categoryFilePath(brandSlug, streamSlug, projectSlug, s)) })

	now := time.Now().UTC()
	category := &core.Category{
		ID:        uuid.New().String(),
		ProjectID: project.ID,
		Name:      name,
		Slug:      slug,
		Position:  position,
		CreatedAt: now,
		UpdatedAt: now,
	}

	catDir := r.categoriesPath(brandSlug, streamSlug, projectSlug)
	if err := os.MkdirAll(catDir, 0755); err != nil {
		return nil, fmt.Errorf("create categories directory: %w", err)
	}

	if err := writeJSON(r.categoryFilePath(brandSlug, streamSlug, projectSlug, slug), category); err != nil {
		return nil, fmt.Errorf("write category: %w", err)
	}

	return category, nil
}

// GetCategory reads a Category by its slug.
func (r *Repository) GetCategory(brandSlug, streamSlug, projectSlug, categorySlug string) (*core.Category, error) {
	path := r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug)
	if !fileExists(path) {
		return nil, core.Errorf(core.ErrNotFound, "no category with slug %q in project %q", categorySlug, projectSlug)
	}

	var category core.Category
	if err := readJSON(path, &category); err != nil {
		return nil, err
	}
	return &category, nil
}

// ListCategories returns all Categories within a Project, sorted by position.
func (r *Repository) ListCategories(brandSlug, streamSlug, projectSlug string) ([]core.Category, error) {
	slugs, err := listJSONFiles(r.categoriesPath(brandSlug, streamSlug, projectSlug))
	if err != nil {
		return nil, fmt.Errorf("list category files: %w", err)
	}

	categories := make([]core.Category, 0, len(slugs))
	for _, slug := range slugs {
		cat, err := r.GetCategory(brandSlug, streamSlug, projectSlug, slug)
		if err != nil {
			continue
		}
		categories = append(categories, *cat)
	}

	// Sort by position
	for i := 0; i < len(categories); i++ {
		for j := i + 1; j < len(categories); j++ {
			if categories[j].Position < categories[i].Position {
				categories[i], categories[j] = categories[j], categories[i]
			}
		}
	}

	return categories, nil
}

// UpdateCategory updates a Category's mutable fields.
func (r *Repository) UpdateCategory(brandSlug, streamSlug, projectSlug, categorySlug string, update func(*core.Category)) (*core.Category, error) {
	unlock := lockPath(r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug))
	defer unlock()
	category, err := r.GetCategory(brandSlug, streamSlug, projectSlug, categorySlug)
	if err != nil {
		return nil, err
	}

	update(category)
	category.UpdatedAt = time.Now().UTC()

	if err := writeJSON(r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug), category); err != nil {
		return nil, fmt.Errorf("write category: %w", err)
	}
	return category, nil
}

// ReorderCategories updates the position of all categories based on the given ordered slug list.
func (r *Repository) ReorderCategories(brandSlug, streamSlug, projectSlug string, orderedSlugs []string) error {
	for i, slug := range orderedSlugs {
		_, err := r.UpdateCategory(brandSlug, streamSlug, projectSlug, slug, func(c *core.Category) {
			c.Position = i
		})
		if err != nil {
			return fmt.Errorf("reorder category %q: %w", slug, err)
		}
	}
	return nil
}

// RenameCategory renames a Category and moves its file if the slug changes.
func (r *Repository) RenameCategory(brandSlug, streamSlug, projectSlug, categorySlug, newName string) (*core.Category, error) {
	unlock := lockPath(r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug))
	defer unlock()
	category, err := r.GetCategory(brandSlug, streamSlug, projectSlug, categorySlug)
	if err != nil {
		return nil, err
	}

	newSlug := Slugify(newName)
	if newSlug == "" {
		return nil, core.Errorf(core.ErrInvalid, "%q is not a usable category name", newName)
	}

	category.Name = newName
	category.UpdatedAt = time.Now().UTC()

	if newSlug != categorySlug {
		newSlug = uniqueSlug(newSlug, func(s string) bool {
			return s != categorySlug && fileExists(r.categoryFilePath(brandSlug, streamSlug, projectSlug, s))
		})
		category.Slug = newSlug
	}

	// Write the new file BEFORE removing the old one: a failed write must
	// leave the category on disk under its old slug, not delete it.
	newPath := r.categoryFilePath(brandSlug, streamSlug, projectSlug, category.Slug)
	if err := writeJSON(newPath, category); err != nil {
		return nil, fmt.Errorf("write category: %w", err)
	}
	if category.Slug != categorySlug {
		if err := os.Remove(r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug)); err != nil && !os.IsNotExist(err) {
			// Two files with one ID would show the category (and its
			// pins) twice — roll the new file back.
			_ = os.Remove(newPath)
			return nil, fmt.Errorf("remove old category file: %w", err)
		}
	}
	return category, nil
}

// UpdateCategoryDescription sets or clears the description on a Category.
func (r *Repository) UpdateCategoryDescription(brandSlug, streamSlug, projectSlug, categorySlug, description string) (*core.Category, error) {
	return r.UpdateCategory(brandSlug, streamSlug, projectSlug, categorySlug, func(c *core.Category) { c.Description = description })
}

// UpdateCategoryIcon sets or clears the icon on a Category.
func (r *Repository) UpdateCategoryIcon(brandSlug, streamSlug, projectSlug, categorySlug, icon string) (*core.Category, error) {
	return r.UpdateCategory(brandSlug, streamSlug, projectSlug, categorySlug, func(c *core.Category) { c.Icon = icon })
}

// DeleteCategory removes a Category.
func (r *Repository) DeleteCategory(brandSlug, streamSlug, projectSlug, categorySlug string) error {
	path := r.categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug)
	if !fileExists(path) {
		return core.Errorf(core.ErrNotFound, "no category with slug %q", categorySlug)
	}
	return os.Remove(path)
}
