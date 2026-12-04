package repo

import (
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CreateProject creates a new Project within a Stream.
func (r *Repository) CreateProject(brandSlug, streamSlug, name string) (*core.Project, error) {
	stream, err := r.GetStream(brandSlug, streamSlug)
	if err != nil {
		return nil, err
	}

	brand, err := r.GetBrand(brandSlug)
	if err != nil {
		return nil, err
	}

	baseSlug := Slugify(name)
	if baseSlug == "" {
		return nil, core.Errorf(core.ErrInvalid, "%q is not a usable project name", name)
	}
	slug := uniqueSlug(baseSlug, func(s string) bool { return fileExists(r.projectPath(brandSlug, streamSlug, s)) })

	projectDir := r.projectPath(brandSlug, streamSlug, slug)

	// Count existing projects so the new one is appended at the end
	existingProjects, _ := r.ListProjects(brandSlug, streamSlug)
	position := len(existingProjects)

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return nil, fmt.Errorf("create project directory: %w", err)
	}

	now := time.Now().UTC()
	project := &core.Project{
		ID:        uuid.New().String(),
		StreamID:  stream.ID,
		BrandID:   brand.ID,
		Name:      name,
		Slug:      slug,
		Position:  position,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := writeJSON(r.projectFilePath(brandSlug, streamSlug, slug), project); err != nil {
		os.RemoveAll(projectDir)
		return nil, fmt.Errorf("write project: %w", err)
	}

	// Create the categories subdirectory
	if err := os.MkdirAll(r.categoriesPath(brandSlug, streamSlug, slug), 0755); err != nil {
		return nil, fmt.Errorf("create categories directory: %w", err)
	}

	return project, nil
}

// GetProject reads a Project by its slug path.
func (r *Repository) GetProject(brandSlug, streamSlug, projectSlug string) (*core.Project, error) {
	path := r.projectFilePath(brandSlug, streamSlug, projectSlug)
	if !fileExists(path) {
		return nil, core.Errorf(core.ErrNotFound, "no project with slug %q", projectSlug)
	}

	var project core.Project
	if err := readJSON(path, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

// ListProjects returns all Projects within a Stream.
func (r *Repository) ListProjects(brandSlug, streamSlug string) ([]core.Project, error) {
	slugs, err := listSubdirs(r.projectsPath(brandSlug, streamSlug))
	if err != nil {
		return nil, fmt.Errorf("list project directories: %w", err)
	}

	projects := make([]core.Project, 0, len(slugs))
	for _, slug := range slugs {
		project, err := r.GetProject(brandSlug, streamSlug, slug)
		if err != nil {
			continue
		}
		projects = append(projects, *project)
	}

	// Sort by position
	for i := 0; i < len(projects); i++ {
		for j := i + 1; j < len(projects); j++ {
			if projects[j].Position < projects[i].Position {
				projects[i], projects[j] = projects[j], projects[i]
			}
		}
	}

	return projects, nil
}

// UpdateProject updates a Project's mutable fields.
func (r *Repository) UpdateProject(brandSlug, streamSlug, projectSlug string, update func(*core.Project)) (*core.Project, error) {
	unlock := lockPath(r.projectFilePath(brandSlug, streamSlug, projectSlug))
	defer unlock()
	project, err := r.GetProject(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}

	update(project)
	project.UpdatedAt = time.Now().UTC()

	if err := writeJSON(r.projectFilePath(brandSlug, streamSlug, projectSlug), project); err != nil {
		return nil, fmt.Errorf("write project: %w", err)
	}
	return project, nil
}

// ReorderProjects updates the position of all projects within a stream based on the given ordered slug list.
func (r *Repository) ReorderProjects(brandSlug, streamSlug string, orderedSlugs []string) error {
	for i, slug := range orderedSlugs {
		_, err := r.UpdateProject(brandSlug, streamSlug, slug, func(p *core.Project) {
			p.Position = i
		})
		if err != nil {
			return fmt.Errorf("reorder project %q: %w", slug, err)
		}
	}
	return nil
}

// RenameProject renames a Project and moves its directory if the slug changes.
func (r *Repository) RenameProject(brandSlug, streamSlug, projectSlug, newName string) (*core.Project, error) {
	unlock := lockPath(r.projectFilePath(brandSlug, streamSlug, projectSlug))
	defer unlock()
	project, err := r.GetProject(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}

	newSlug := Slugify(newName)
	if newSlug == "" {
		return nil, core.Errorf(core.ErrInvalid, "%q is not a usable project name", newName)
	}

	project.Name = newName
	project.UpdatedAt = time.Now().UTC()

	if newSlug != projectSlug {
		newSlug = uniqueSlug(newSlug, func(s string) bool { return s != projectSlug && fileExists(r.projectPath(brandSlug, streamSlug, s)) })
		project.Slug = newSlug
		oldDir := r.projectPath(brandSlug, streamSlug, projectSlug)
		cleanup := r.withDirOp(oldDir)
		err := os.Rename(oldDir, r.projectPath(brandSlug, streamSlug, newSlug))
		cleanup()
		if err != nil {
			return nil, fmt.Errorf("rename project directory: %w", err)
		}
	}

	if err := writeJSON(r.projectFilePath(brandSlug, streamSlug, project.Slug), project); err != nil {
		return nil, fmt.Errorf("write project: %w", err)
	}
	return project, nil
}

// UpdateProjectDescription sets or clears the description on a Project.
func (r *Repository) UpdateProjectDescription(brandSlug, streamSlug, projectSlug, description string) (*core.Project, error) {
	return r.UpdateProject(brandSlug, streamSlug, projectSlug, func(p *core.Project) { p.Description = description })
}

// UpdateProjectIcon sets or clears the icon on a Project.
func (r *Repository) UpdateProjectIcon(brandSlug, streamSlug, projectSlug, icon string) (*core.Project, error) {
	return r.UpdateProject(brandSlug, streamSlug, projectSlug, func(p *core.Project) { p.Icon = icon })
}

// DeleteProject removes a Project and all its contents.
func (r *Repository) DeleteProject(brandSlug, streamSlug, projectSlug string) error {
	projectDir := r.projectPath(brandSlug, streamSlug, projectSlug)
	if !fileExists(projectDir) {
		return core.Errorf(core.ErrNotFound, "no project with slug %q", projectSlug)
	}
	cleanup := r.withDirOp(projectDir)
	defer cleanup()
	return os.RemoveAll(projectDir)
}
