package mcp

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Tools that file a card, and tools that change a project rather than a
// card: its name and icon, its tags and its categories. A project is
// named by brand, stream and project; a category or a tag by its id or,
// for one made earlier in the same conversation, by its name.

func pinCard(v *app.Tools, a args) (any, error) {
	cardID, loc := a.str("card_id"), a.location()
	if cardID == "" || !loc.complete() {
		return nil, errors.New("card_id, brand, stream, project and category are required")
	}
	// Before anything is made for it to go in.
	if _, err := v.GetCard(cardID); err != nil {
		return nil, err
	}
	category, breadcrumb, err := ensureCategory(v, loc)
	if err != nil {
		return nil, err
	}
	if err := v.PinCard(cardID, category.ID, ""); err != nil {
		return nil, fmt.Errorf("pin card: %w", err)
	}
	return map[string]any{"card_id": cardID, "pinned_to": breadcrumb, "category_id": category.ID}, nil
}

func unpinCard(v *app.Tools, a args) (any, error) {
	cardID, loc := a.str("card_id"), a.location()
	if cardID == "" || !loc.complete() {
		return nil, errors.New("card_id, brand, stream, project and category are required")
	}
	category, breadcrumb, err := existingCategory(v, loc)
	if err != nil {
		return nil, err
	}
	if err := v.UnpinCard(cardID, category.ID); err != nil {
		return nil, fmt.Errorf("unpin card: %w", err)
	}
	return map[string]any{"card_id": cardID, "unpinned_from": breadcrumb}, nil
}

func moveCard(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	to, err := findCategory(s.project, a.str("to_category_id"), a.str("to_category_name"))
	if err != nil {
		return nil, err
	}
	from := a.str("from_category_id")
	if from == "" {
		if from, err = currentCategory(v, s.project, cardID); err != nil {
			return nil, err
		}
	}
	if from == to.ID {
		return nil, fmt.Errorf("the card is already in %s", to.Name)
	}
	if err := v.MoveCard(cardID, from, to.ID, ""); err != nil {
		return nil, err
	}
	return map[string]any{"card_id": cardID, "moved_to": to.Name, "category_id": to.ID}, nil
}

// currentCategory is the category of the project a card is filed in: the
// first, in the project's order, if it is in several.
func currentCategory(v *app.Tools, project app.ProjectNode, cardID string) (string, error) {
	detail, err := v.GetCard(cardID)
	if err != nil {
		return "", err
	}
	for _, category := range project.Categories {
		if slices.Contains(detail.CategoryIDs, category.ID) {
			return category.ID, nil
		}
	}
	return "", fmt.Errorf("card %s isn't in any category of %s; file it with pin_card", cardID, project.Name)
}

func updateProject(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	edit, changed := nodeEdit(a)
	if len(changed) == 0 {
		return nil, errors.New("nothing to change: pass name, description or icon")
	}
	if _, err := v.UpdateProject(s.project.ID, edit); err != nil {
		return nil, err
	}
	return map[string]any{"project": s.project.Name, "updated": changed}, nil
}

// nodeEdit reads the description, icon and name a call passes, and names
// the ones it did. An empty description or icon clears it; an empty name
// is no name at all.
func nodeEdit(a args) (app.NodeEdit, []string) {
	var edit app.NodeEdit
	var changed []string
	if description, ok := a.text("description"); ok {
		edit.Description = &description
		changed = append(changed, "description")
	}
	if icon, ok := a.text("icon"); ok {
		edit.Icon = &icon
		changed = append(changed, "icon")
	}
	if name := a.str("name"); name != "" {
		edit.Name = &name
		changed = append(changed, "name")
	}
	return edit, changed
}

// findTag is one of a project's tags by id, else by name.
func findTag(v *app.Tools, project app.ProjectNode, id, name string) (core.ProjectTag, error) {
	if id == "" && name == "" {
		return core.ProjectTag{}, errors.New("tag_id or tag_name is required")
	}
	tags, err := v.ProjectTags(project.ID)
	if err != nil {
		return core.ProjectTag{}, err
	}
	for _, tag := range tags {
		if (id != "" && tag.ID == id) || (name != "" && strings.EqualFold(tag.Name, name)) {
			return tag, nil
		}
	}
	return core.ProjectTag{}, fmt.Errorf("no tag %q in %s", firstNonEmpty(name, id), project.Name)
}

func createProjectTag(v *app.Tools, a args) (any, error) {
	name := a.str("name")
	if name == "" {
		return nil, errors.New("name is required")
	}
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	if _, err := findTag(v, s.project, "", name); err == nil {
		return nil, fmt.Errorf("%s already has a tag %q; change it with update_project_tag", s.project.Name, name)
	}
	tags, err := v.CreateProjectTag(s.project.ID, app.ProjectTagDraft{Name: name, Color: a.str("color")})
	if err != nil {
		return nil, err
	}
	if len(tags) == 0 {
		return nil, errors.New("the tag was not recorded on the project")
	}
	tag := tags[len(tags)-1] // a new tag goes at the end
	if icon := a.str("icon"); icon != "" {
		if _, err := v.UpdateProjectTag(s.project.ID, tag.ID, app.ProjectTagEdit{Icon: &icon}); err != nil {
			return nil, fmt.Errorf("icon: %w", err)
		}
	}
	return map[string]any{"tag_id": tag.ID, "name": tag.Name, "color": tag.Color}, nil
}

func updateProjectTag(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	tag, err := findTag(v, s.project, a.str("tag_id"), a.str("tag_name"))
	if err != nil {
		return nil, err
	}
	var edit app.ProjectTagEdit
	var changed []string
	// An empty name or colour keeps the one it has.
	if name := a.str("name"); name != "" {
		edit.Name = &name
		changed = append(changed, "name")
	}
	if color := a.str("color"); color != "" {
		edit.Color = &color
		changed = append(changed, "color")
	}
	if icon, ok := a.text("icon"); ok {
		edit.Icon = &icon
		changed = append(changed, "icon")
	}
	if len(changed) == 0 {
		return nil, errors.New("nothing to change: pass name, color or icon")
	}
	if _, err := v.UpdateProjectTag(s.project.ID, tag.ID, edit); err != nil {
		return nil, err
	}
	return map[string]any{"tag_id": tag.ID, "updated": changed}, nil
}

func deleteProjectTag(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	tag, err := findTag(v, s.project, a.str("tag_id"), a.str("tag_name"))
	if err != nil {
		return nil, err
	}
	if _, err := v.DeleteProjectTag(s.project.ID, tag.ID); err != nil {
		return nil, err
	}
	return map[string]any{"deleted_tag": tag.Name}, nil
}

func updateCategory(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	category, err := findCategory(s.project, a.str("category_id"), a.str("category_name"))
	if err != nil {
		return nil, err
	}
	var edit app.CategoryEdit
	var changed []string
	edit.NodeEdit, changed = nodeEdit(a)
	if a.has("accepted_types") {
		types := []string{}
		for _, name := range a.strs("accepted_types") {
			id, err := v.ResolveCardType(name)
			if err != nil {
				return nil, typeError(err)
			}
			types = append(types, id)
		}
		edit.AcceptedTypes = &types
		changed = append(changed, "accepted_types")
	}
	if len(changed) == 0 {
		return nil, errors.New("nothing to change: pass name, description, icon or accepted_types")
	}
	if _, err := v.UpdateCategory(category.ID, edit); err != nil {
		return nil, err
	}
	return map[string]any{"category_id": category.ID, "updated": changed}, nil
}

// deleteCategory deletes a category; its cards stay in the vault, unfiled
// if they were filed nowhere else. The service keeps a project's last
// category.
func deleteCategory(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	category, err := findCategory(s.project, a.str("category_id"), a.str("category_name"))
	if err != nil {
		return nil, err
	}
	if err := v.DeleteCategory(category.ID, app.CategoryCardsFate{}); err != nil {
		return nil, err
	}
	return map[string]any{"deleted_category": category.Name}, nil
}
