package app

import (
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// ProjectTagDraft is a tag to add to a project. An empty colour takes
// the colour the tag's name has across the vault, or picks one.
type ProjectTagDraft struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// ProjectTagEdit changes a project's tag. Nil fields are left alone; an
// empty icon clears it.
type ProjectTagEdit struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
	Icon  *string `json:"icon,omitempty"`
}

// ---- tag colours -----------------------------------------------------------

// GetTagColors returns the colour each tag name has across the vault.
func (a *RepoAPI) GetTagColors() (map[string]string, error) {
	return a.v.repo.GetTagColors()
}

// UpdateTagColor sets the colour a tag has across the vault. An empty
// colour picks one for a tag that has none, and leaves one that has.
func (a *RepoAPI) UpdateTagColor(tag, color string) (map[string]string, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return nil, core.Errorf(core.ErrInvalid, "a tag needs a name")
	}
	color = strings.TrimSpace(color)
	if color == "" {
		return a.tagColorsChanged(a.v.repo.AssignTagColor(tag))
	}
	return a.tagColorsChanged(a.v.repo.SetTagColor(tag, color))
}

// DeleteTagColor forgets the colour a tag has across the vault.
func (a *RepoAPI) DeleteTagColor(tag string) (map[string]string, error) {
	return a.tagColorsChanged(a.v.repo.DeleteTagColor(strings.TrimSpace(tag)))
}

// tagColorsChanged ends a change to the vault-wide tag colours.
func (a *RepoAPI) tagColorsChanged(colors repo.TagColors, err error) (map[string]string, error) {
	if err != nil {
		return nil, err
	}
	a.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	return colors, nil
}

// ---- project tags ----------------------------------------------------------

// CreateProjectTag adds a tag to a project and returns the project's
// tags.
func (a *RepoAPI) CreateProjectTag(projectID string, draft ProjectTagDraft) ([]core.ProjectTag, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(repo.SanitizeText(draft.Name))
	if name == "" {
		return nil, core.Errorf(core.ErrInvalid, "a tag needs a name")
	}
	color := strings.TrimSpace(draft.Color)
	tags, err := a.v.repo.CreateProjectTag(project.brand, project.stream, project.Slug, name, color)
	if err != nil {
		return nil, err
	}
	if color == "" {
		// The colour came from, or was added to, the vault-wide colours.
		a.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	}
	return a.projectTagsChanged(projectID, tags), nil
}

// UpdateProjectTag changes a project tag's name, colour or icon and
// returns the project's tags.
func (a *RepoAPI) UpdateProjectTag(projectID, tagID string, edit ProjectTagEdit) ([]core.ProjectTag, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	var name, color string
	if edit.Name != nil {
		if name = strings.TrimSpace(repo.SanitizeText(*edit.Name)); name == "" {
			return nil, core.Errorf(core.ErrInvalid, "a tag needs a name")
		}
	}
	if edit.Color != nil {
		if color = strings.TrimSpace(*edit.Color); color == "" {
			return nil, core.Errorf(core.ErrInvalid, "a tag needs a colour")
		}
	}
	// With neither a name nor a colour this changes nothing, but still
	// says so when there is no such tag.
	tags, err := a.v.repo.UpdateProjectTag(project.brand, project.stream, project.Slug, tagID, name, color)
	if err != nil {
		return nil, err
	}
	if edit.Icon != nil {
		tags, err = a.v.repo.UpdateProjectTagIcon(project.brand, project.stream, project.Slug, tagID, strings.TrimSpace(*edit.Icon))
		if err != nil {
			return nil, err
		}
	}
	return a.projectTagsChanged(projectID, tags), nil
}

// DeleteProjectTag deletes a tag from a project and returns the
// project's tags.
func (a *RepoAPI) DeleteProjectTag(projectID, tagID string) ([]core.ProjectTag, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	tags, err := a.v.repo.DeleteProjectTag(project.brand, project.stream, project.Slug, tagID)
	if err != nil {
		return nil, err
	}
	return a.projectTagsChanged(projectID, tags), nil
}

// projectTagsChanged ends a change to a project's tags: the tags and the
// project's view, which carries them, are both stale.
func (a *RepoAPI) projectTagsChanged(projectID string, tags []core.ProjectTag) []core.ProjectTag {
	a.v.hub.Publish(TopicTagsChanged, TagsChanged{ProjectID: projectID})
	a.v.hub.Publish(TopicProjectChanged, ProjectChanged{ProjectID: projectID})
	if tags == nil {
		tags = []core.ProjectTag{}
	}
	return tags
}

// shareTags makes each of a card's tags one of the tags of every project
// the card is filed in, so the project can give it a colour and offer it
// for other cards. It is a courtesy on top of a card write that has
// already happened: a project it cannot update is left for next time.
func (a *RepoAPI) shareTags(card *core.Card) {
	if len(card.Tags) == 0 {
		return
	}
	a.v.write.Lock()
	defer a.v.write.Unlock()
	pins, err := a.v.repo.ListCardPins(card.ID)
	if err != nil {
		return
	}
	h, err := a.v.loaded()
	if err != nil {
		return
	}
	seen := map[string]bool{}
	for _, pin := range pins {
		category, ok := h.categories[pin.CategoryID]
		if !ok || seen[category.ProjectID] {
			continue
		}
		seen[category.ProjectID] = true
		tags, err := a.v.repo.ListProjectTags(category.brand, category.stream, category.project)
		if err != nil {
			continue
		}
		added := false
		for _, name := range card.Tags {
			if hasTagNamed(tags, name) {
				continue
			}
			if next, err := a.v.repo.CreateProjectTag(category.brand, category.stream, category.project, name, ""); err == nil {
				tags, added = next, true
			}
		}
		if added {
			a.projectTagsChanged(category.ProjectID, tags)
		}
	}
}

func hasTagNamed(tags []core.ProjectTag, name string) bool {
	for _, tag := range tags {
		if strings.EqualFold(tag.Name, name) {
			return true
		}
	}
	return false
}
