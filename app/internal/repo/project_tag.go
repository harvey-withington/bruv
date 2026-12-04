package repo

import (
	"path/filepath"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// projectTagsFileName is the file holding a project's tag definitions.
const projectTagsFileName = "tags.json"

// projectTagsFile is the on-disk format for per-project tag definitions.
// The key is "tags" on disk, the name tags had when the format was set.
type projectTagsFile struct {
	Tags []core.ProjectTag `json:"labels"`
}

func (r *Repository) projectTagsPath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectPath(brandSlug, streamSlug, projectSlug), projectTagsFileName)
}

// ListProjectTags loads a project's tags. Returns an empty slice if
// the file doesn't exist; any other read/parse failure is an error, so a
// caller never mistakes an unreadable file for "no tags".
func (r *Repository) ListProjectTags(brandSlug, streamSlug, projectSlug string) ([]core.ProjectTag, error) {
	path := r.projectTagsPath(brandSlug, streamSlug, projectSlug)
	if !fileExists(path) {
		return []core.ProjectTag{}, nil
	}
	var f projectTagsFile
	if err := readJSON(path, &f); err != nil {
		return nil, err
	}
	if f.Tags == nil {
		f.Tags = []core.ProjectTag{}
	}
	return f.Tags, nil
}

// mutateProjectTags runs fn on a fresh read of the project's tags
// under the file lock and saves what it returns. A failed read aborts
// before fn runs — writing back only fn's result would erase every
// existing tag.
func (r *Repository) mutateProjectTags(brandSlug, streamSlug, projectSlug string, fn func([]core.ProjectTag) ([]core.ProjectTag, error)) ([]core.ProjectTag, error) {
	path := r.projectTagsPath(brandSlug, streamSlug, projectSlug)
	unlock := lockPath(path)
	defer unlock()

	tags, err := r.ListProjectTags(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	tags, err = fn(tags)
	if err != nil {
		return nil, err
	}
	if err := writeJSON(path, projectTagsFile{Tags: tags}); err != nil {
		return nil, err
	}
	return tags, nil
}

// CreateProjectTag appends a new tag to the project and returns the updated list.
// If no color is provided, the repo-wide tag color for that name is used for
// consistency; failing that a palette color is assigned and recorded repo-wide.
func (r *Repository) CreateProjectTag(brandSlug, streamSlug, projectSlug, name, color string) ([]core.ProjectTag, error) {
	return r.mutateProjectTags(brandSlug, streamSlug, projectSlug, func(tags []core.ProjectTag) ([]core.ProjectTag, error) {
		if color == "" {
			// Prefer an existing global color so the same tag looks the
			// same everywhere; otherwise pick one and persist it back to
			// the global tag colors for future consistency.
			if _, err := r.mutateTagColors(func(tc TagColors) (bool, error) {
				if c, ok := tc[name]; ok && c != "" {
					color = c
					return false, nil
				}
				color = assignProjectTagColor(tags)
				tc[name] = color
				return true, nil
			}); err != nil {
				return nil, err
			}
		}

		return append(tags, core.ProjectTag{
			ID:    uuid.New().String(),
			Name:  name,
			Color: color,
		}), nil
	})
}

// DeleteProjectTag removes a tag by ID and returns the updated list.
func (r *Repository) DeleteProjectTag(brandSlug, streamSlug, projectSlug, tagID string) ([]core.ProjectTag, error) {
	return r.mutateProjectTags(brandSlug, streamSlug, projectSlug, func(tags []core.ProjectTag) ([]core.ProjectTag, error) {
		filtered := make([]core.ProjectTag, 0, len(tags))
		for _, l := range tags {
			if l.ID != tagID {
				filtered = append(filtered, l)
			}
		}
		if len(filtered) == len(tags) {
			return nil, core.Errorf(core.ErrNotFound, "no project tag with id %q", tagID)
		}
		return filtered, nil
	})
}

// UpdateProjectTagIcon sets or clears the icon on a project tag by ID.
func (r *Repository) UpdateProjectTagIcon(brandSlug, streamSlug, projectSlug, tagID, icon string) ([]core.ProjectTag, error) {
	return r.mutateProjectTags(brandSlug, streamSlug, projectSlug, func(tags []core.ProjectTag) ([]core.ProjectTag, error) {
		for i, l := range tags {
			if l.ID == tagID {
				tags[i].Icon = icon
				return tags, nil
			}
		}
		return nil, core.Errorf(core.ErrNotFound, "no project tag with id %q", tagID)
	})
}

// UpdateProjectTag updates a tag's name and/or color by ID and returns the updated list.
func (r *Repository) UpdateProjectTag(brandSlug, streamSlug, projectSlug, tagID, name, color string) ([]core.ProjectTag, error) {
	return r.mutateProjectTags(brandSlug, streamSlug, projectSlug, func(tags []core.ProjectTag) ([]core.ProjectTag, error) {
		for i, l := range tags {
			if l.ID == tagID {
				if name != "" {
					tags[i].Name = name
				}
				if color != "" {
					tags[i].Color = color
				}
				return tags, nil
			}
		}
		return nil, core.Errorf(core.ErrNotFound, "no project tag with id %q", tagID)
	})
}

// assignProjectTagColor picks the next unused palette color for a project tag.
func assignProjectTagColor(tags []core.ProjectTag) string {
	usage := make(map[string]int, len(TagPalette))
	for _, l := range tags {
		usage[l.Color]++
	}
	for _, c := range TagPalette {
		if usage[c] == 0 {
			return c
		}
	}
	// All used — return least-used
	chosen := TagPalette[0]
	minCount := usage[TagPalette[0]]
	for _, c := range TagPalette {
		if usage[c] < minCount {
			minCount = usage[c]
			chosen = c
		}
	}
	return chosen
}
