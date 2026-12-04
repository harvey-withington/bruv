package repo

import (
	"fmt"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ListProjectMembers reads the project-scoped members.json registry.
// If the file doesn't exist, it returns an empty slice and no error.
func (r *Repository) ListProjectMembers(brandSlug, streamSlug, projectSlug string) ([]core.ProjectMember, error) {
	path := r.projectMembersFilePath(brandSlug, streamSlug, projectSlug)
	if !fileExists(path) {
		return []core.ProjectMember{}, nil
	}

	var members []core.ProjectMember
	if err := readJSON(path, &members); err != nil {
		return nil, fmt.Errorf("read project members: %w", err)
	}
	return members, nil
}

// SaveProjectMembers writes the project-scoped members.json registry.
func (r *Repository) SaveProjectMembers(brandSlug, streamSlug, projectSlug string, members []core.ProjectMember) error {
	path := r.projectMembersFilePath(brandSlug, streamSlug, projectSlug)
	unlock := lockPath(path)
	defer unlock()
	if err := writeJSON(path, members); err != nil {
		return fmt.Errorf("write project members: %w", err)
	}
	return nil
}
