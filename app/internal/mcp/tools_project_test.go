package mcp

import (
	"reflect"
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestPinUnpinAndMoveCard(t *testing.T) {
	f := newFixture(t)
	id := must(f.vault.CreateCard(app.CardDraft{Title: "Loose"}))(t).ID

	pinned := f.object("pin_card", with(map[string]any{"card_id": id, "category": "to do"}))
	if pinned["pinned_to"] != "Good Egg / Apps / BRUV / To do" || pinned["category_id"] != f.todo {
		t.Errorf("pin_card = %v", pinned)
	}
	// A place that isn't there is made, every level of it.
	elsewhere := f.object("pin_card", map[string]any{"card_id": id, "brand": "Music", "stream": "Ideas", "project": "Album", "category": "Sketches"})
	sketches := elsewhere["category_id"].(string)
	if got := f.filedIn(id); !slices.Equal(got, []string{f.todo, sketches}) && !slices.Equal(got, []string{sketches, f.todo}) {
		t.Errorf("filed in %v, want To do and Sketches", got)
	}

	// The source is where the card is in that project, unless told.
	moved := f.object("move_card", with(map[string]any{"card_id": id, "to_category_name": "DONE"}))
	if moved["moved_to"] != "Done" || moved["category_id"] != f.done {
		t.Errorf("move_card = %v", moved)
	}
	if got := f.filedIn(id); !slices.Contains(got, f.done) || slices.Contains(got, f.todo) || !slices.Contains(got, sketches) {
		t.Errorf("filed in %v, want Done and Sketches", got)
	}
	f.object("move_card", with(map[string]any{"card_id": id, "to_category_id": f.todo, "from_category_id": f.done}))
	if got := f.filedIn(id); !slices.Contains(got, f.todo) || slices.Contains(got, f.done) {
		t.Errorf("filed in %v, want To do again", got)
	}

	unpinned := f.object("unpin_card", with(map[string]any{"card_id": id, "category": "To do"}))
	if unpinned["unpinned_from"] != "Good Egg / Apps / BRUV / To do" {
		t.Errorf("unpin_card = %v", unpinned)
	}
	if got := f.filedIn(id); !slices.Equal(got, []string{sketches}) {
		t.Errorf("filed in %v, want only Sketches", got)
	}
}

func TestUpdateProject(t *testing.T) {
	f := newFixture(t)
	got := f.object("update_project", with(map[string]any{"name": "BRUV 2", "description": "The rebuild", "icon": "rocket"}))
	if got["project"] != "BRUV" || !reflect.DeepEqual(got["updated"], []any{"description", "icon", "name"}) {
		t.Errorf("update_project = %v", got)
	}
	projects := f.list("list_projects", map[string]any{"brand": "Good Egg", "stream": "Apps"})
	if p := projects[0]; p["name"] != "BRUV 2" || p["description"] != "The rebuild" || p["icon"] != "rocket" || p["id"] != f.project {
		t.Errorf("the project = %v", p)
	}
	// Only what is passed changes; an empty string clears.
	f.object("update_project", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "BRUV 2", "icon": ""})
	projects = f.list("list_projects", map[string]any{"brand": "Good Egg", "stream": "Apps"})
	if p := projects[0]; p["description"] != "The rebuild" || p["icon"] != nil {
		t.Errorf("the project = %v, want the icon cleared and the rest kept", p)
	}
}

func TestProjectTags(t *testing.T) {
	f := newFixture(t)
	tag := func(name string) core.ProjectTag {
		t.Helper()
		tags := must(f.vault.ProjectTags(f.project))(t)
		i := slices.IndexFunc(tags, func(tag core.ProjectTag) bool { return tag.Name == name })
		if i < 0 {
			t.Fatalf("the project has no tag %q: %+v", name, tags)
		}
		return tags[i]
	}

	made := f.object("create_project_tag", with(map[string]any{"name": "Urgent", "color": "#ff0000", "icon": "flame"}))
	if made["name"] != "Urgent" || made["color"] != "#ff0000" {
		t.Errorf("create_project_tag = %v", made)
	}
	if got := tag("Urgent"); got.ID != made["tag_id"] || got.Icon != "flame" {
		t.Errorf("the tag = %+v", got)
	}
	picked := f.object("create_project_tag", with(map[string]any{"name": "Later"}))
	if picked["color"] == "" {
		t.Error("a tag made without a colour got none")
	}

	byName := f.object("update_project_tag", with(map[string]any{"tag_name": "urgent", "name": "Now", "icon": ""}))
	if byName["tag_id"] != made["tag_id"] || !reflect.DeepEqual(byName["updated"], []any{"name", "icon"}) {
		t.Errorf("update_project_tag = %v", byName)
	}
	if got := tag("Now"); got.Color != "#ff0000" || got.Icon != "" {
		t.Errorf("the tag = %+v, want its colour kept and its icon cleared", got)
	}
	f.object("update_project_tag", with(map[string]any{"tag_id": made["tag_id"], "color": "#00ff00"}))
	if got := tag("Now"); got.Color != "#00ff00" {
		t.Errorf("colour = %s", got.Color)
	}

	if got := f.object("delete_project_tag", with(map[string]any{"tag_name": "Now"})); got["deleted_tag"] != "Now" {
		t.Errorf("delete_project_tag = %v", got)
	}
	if tags := must(f.vault.ProjectTags(f.project))(t); len(tags) != 1 || tags[0].Name != "Later" {
		t.Errorf("tags = %+v, want only Later", tags)
	}
}

func TestUpdateAndDeleteCategory(t *testing.T) {
	f := newFixture(t)
	got := f.object("update_category", with(map[string]any{
		"category_name": "to do", "name": "Next", "description": "Up next", "icon": "list", "accepted_types": []string{"Task"},
	}))
	if got["category_id"] != f.todo || !reflect.DeepEqual(got["updated"], []any{"description", "icon", "name", "accepted_types"}) {
		t.Errorf("update_category = %v", got)
	}
	next := f.list("list_categories", place)[0]
	if next["name"] != "Next" || next["description"] != "Up next" || !reflect.DeepEqual(next["accepted_types"], []any{"task"}) {
		t.Errorf("the category = %v", next)
	}
	// An empty list takes every type again.
	f.object("update_category", with(map[string]any{"category_id": f.todo, "accepted_types": []string{}}))
	if again := f.list("list_categories", place)[0]; again["accepted_types"] != nil {
		t.Errorf("accepted_types = %v, want none", again["accepted_types"])
	}

	// Deleting a category unfiles its cards; they stay in the vault.
	id := f.card("Kept")
	if got := f.object("delete_category", with(map[string]any{"category_id": f.todo})); got["deleted_category"] != "Next" {
		t.Errorf("delete_category = %v", got)
	}
	if filed := f.filedIn(id); len(filed) != 0 {
		t.Errorf("the card is still filed in %v", filed)
	}
	f.refused("delete_category", with(map[string]any{"category_name": "Done"}), "a project needs at least one")
}
