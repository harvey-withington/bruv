package mcp

import (
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// Every tool's main failure: it is an answer the model can read ("error:
// ..." with IsError), never a broken call, and it leaves nothing behind.
func TestToolsSayWhatIsWrong(t *testing.T) {
	f := newFixture(t)
	id := f.card("Here")
	const missing = "00000000-0000-4000-8000-000000000000"
	must(f.vault.CreateCardAttachment(id, app.AttachmentDraft{Name: "a.txt", Data: "aGk="}))(t)
	big := strings.Repeat("x", maxAttachmentBytes+1)

	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"list_streams", nil, "brand is required"},
		{"list_streams", map[string]any{"brand": "Nope"}, `brand "Nope" not found`},
		{"list_projects", map[string]any{"brand": "Good Egg"}, "brand and stream are required"},
		{"list_projects", map[string]any{"brand": "Good Egg", "stream": "Nope"}, `stream "Nope" not found`},
		{"list_categories", map[string]any{"brand": "Good Egg", "stream": "Apps"}, "brand, stream and project are required"},
		{"list_categories", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Nope"}, `project "Nope" not found`},
		{"list_cards", map[string]any{"brand": "Good Egg"}, "brand, stream and project are required"},
		{"list_cards", with(map[string]any{"category": "Nope"}), `category "Nope" not found`},
		{"search_cards", nil, "query is required"},
		{"get_card", nil, "card_id is required"},
		{"get_card", map[string]any{"card_id": missing}, "no card"},

		{"create_brand", nil, "name is required"},
		{"create_stream", map[string]any{"name": "x"}, "brand and name are required"},
		{"create_project", map[string]any{"brand": "Good Egg", "name": "x"}, "brand, stream and name are required"},
		{"create_category", place, "brand, stream, project and name are required"},
		{"create_card", nil, "title is required"},
		{"create_card", map[string]any{"title": "x", "brand": "Good Egg"}, "provide all of brand, stream, project and category"},
		{"create_card", map[string]any{"title": "x", "due_date": "next friday"}, "is not a date"},
		{"create_card", map[string]any{"title": "x", "card_type": "Nope"}, "call create_card_type first only if the user asked"},
		{"create_card", map[string]any{"title": "x", "blocks": []map[string]any{{"type": "sparkle", "value": 1}}}, `unknown block type "sparkle"`},
		{"create_card", map[string]any{"title": "x", "blocks": []map[string]any{{"key": "k", "value": 1}, {"key": "k", "value": 2}}}, `already has a field with key "k"`},
		{"create_card_type", nil, "label is required"},
		{"create_card_type", map[string]any{"label": "task"}, "already exists"},
		{"create_card_type", map[string]any{"label": "Recipe", "color": "red"}, "not a hex colour"},

		{"set_card_title", map[string]any{"card_id": id, "title": "  "}, "card_id and title are required"},
		{"set_card_title", map[string]any{"card_id": missing, "title": "x"}, "no card"},
		{"set_card_description", map[string]any{"card_id": id}, "description is required"},
		{"set_card_type", map[string]any{"card_id": id}, "card_id and card_type are required"},
		{"set_card_type", map[string]any{"card_id": id, "card_type": "Nope"}, `unknown card type "Nope"`},
		{"set_card_due_date", map[string]any{"card_id": id}, "due_date is required"},
		{"set_card_due_date", map[string]any{"card_id": id, "due_date": "soon"}, "is not a date"},
		{"add_card_tags", map[string]any{"card_id": id, "tags": []string{" "}}, "tags is required"},
		{"add_card_tags", map[string]any{"card_id": missing, "tags": []string{"x"}}, "no card"},
		{"remove_card_tags", map[string]any{"card_id": id}, "or all=true"},
		{"add_card_blocks", map[string]any{"card_id": id}, "blocks is required"},
		{"add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{{"type": "nope"}}}, "unknown block type"},
		{"add_checklist_items", map[string]any{"card_id": id, "items": []string{"x"}}, "card_id and checklist are required"},
		{"add_checklist_items", map[string]any{"card_id": id, "checklist": "Packing"}, "items is required"},
		{"add_checklist_items", map[string]any{"card_id": id, "checklist": "Packing", "items": []string{"x"}}, `has no checklist "Packing" (its checklists: none)`},
		{"set_card_fields", map[string]any{"card_id": id}, "fields is required"},
		{"set_card_fields", map[string]any{"card_id": id, "fields": map[string]any{"nope": 1}}, "no matching field keys"},
		{"update_card", map[string]any{"updates": []any{}}, "card_id is required"},
		{"update_card", map[string]any{"card_id": id, "description": "x"}, "update_card sets only title, due_date, tags, updates"},
		{"update_card", map[string]any{"card_id": id, "due_date": "soon"}, "is not a date"},

		{"pin_card", map[string]any{"card_id": id, "brand": "Good Egg"}, "card_id, brand, stream, project and category are required"},
		{"pin_card", with(map[string]any{"card_id": missing, "category": "Brand new"}), "no card"},
		{"unpin_card", with(map[string]any{"card_id": id, "category": "Nope"}), `category "Nope" not found in Good Egg / Apps / BRUV`},
		{"unpin_card", with(map[string]any{"card_id": id, "category": "Done"}), "unpin card:"},
		{"move_card", place, "card_id is required"},
		{"move_card", with(map[string]any{"card_id": id}), "a category id or name is required"},
		{"move_card", with(map[string]any{"card_id": id, "to_category_name": "Nope"}), `no category "Nope" in BRUV`},
		{"move_card", with(map[string]any{"card_id": id, "to_category_name": "To do"}), "the card is already in To do"},
		{"update_project", place, "nothing to change"},
		{"update_project", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Nope", "name": "x"}, `project "Nope" not found`},
		{"create_project_tag", place, "name is required"},
		{"update_project_tag", place, "tag_id or tag_name is required"},
		{"update_project_tag", with(map[string]any{"tag_name": "Nope", "name": "x"}), `no tag "Nope" in BRUV`},
		{"delete_project_tag", with(map[string]any{"tag_id": "nope"}), `no tag "nope" in BRUV`},
		{"update_category", with(map[string]any{"category_name": "Done"}), "nothing to change"},
		{"update_category", with(map[string]any{"category_name": "Done", "accepted_types": []string{"Nope"}}), `unknown card type "Nope"`},
		{"delete_category", place, "a category id or name is required"},
		{"delete_category", with(map[string]any{"category_name": "Nope"}), `no category "Nope" in BRUV`},

		{"add_card_attachment", map[string]any{"card_id": id, "text": "x"}, "card_id and name are required"},
		{"add_card_attachment", map[string]any{"card_id": id, "name": "a/b.txt", "text": "x"}, "bare file name"},
		{"add_card_attachment", map[string]any{"card_id": id, "name": "a.txt"}, "exactly one of text"},
		{"add_card_attachment", map[string]any{"card_id": id, "name": "a.txt", "text": "x", "content_base64": "eA=="}, "exactly one of text"},
		{"add_card_attachment", map[string]any{"card_id": id, "name": "a.txt", "text": big}, "attachment exceeds"},
		{"add_card_attachment", map[string]any{"card_id": id, "name": "a.bin", "content_base64": "not base64!"}, "isn't valid base64"},
		{"get_card_attachment", map[string]any{"card_id": id}, "attachment_id or name are required"},
		{"get_card_attachment", map[string]any{"card_id": id, "name": "nope.txt"}, `no attachment named "nope.txt"`},
		{"get_card_attachment", map[string]any{"card_id": id, "attachment_id": "nope"}, "no attachment"},
		{"add_card_comment", map[string]any{"card_id": id}, "card_id and text are required"},
		{"add_card_comment", map[string]any{"card_id": missing, "text": "x"}, "no card"},
		{"list_card_comments", nil, "card_id is required"},
		{"list_card_comments", map[string]any{"card_id": missing}, "no card"},

		{"workspace_index", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Nope"}, `project "Nope" not found`},
		{"workspace_status", map[string]any{"brand": "Good Egg"}, "brand, stream and project are required"},
		{"workspace_read_file", place, "path is required"},
		{"read_card_file", map[string]any{"card_id": id}, "card_id and path are required"},
		{"read_card_file", map[string]any{"card_id": id, "path": "a.md"}, "names no workspace files"},
		{"template_params", nil, "template_id is required"},
		{"template_params", map[string]any{"template_id": "templates/Nope"}, "not a folder template"},

		{"get_card_agent", nil, "card_id is required"},
		{"get_card_agent", map[string]any{"card_id": missing}, "no card"},
		{"configure_card_agent", map[string]any{"goal": "x"}, "card_id is required"},
		{"configure_card_agent", map[string]any{"card_id": id}, "no agent settings given"},
		{"configure_card_agent", map[string]any{"card_id": id, "enabled": true}, "goal"},
		{"configure_card_agent", map[string]any{"card_id": id, "schedule": "whenever"}, "schedule"},
		{"configure_card_agent", map[string]any{"card_id": id, "allowed_tools": []any{"run_card_agent"}}, "must never start or reconfigure agents"},
		{"configure_card_agent", map[string]any{"card_id": id, "allowed_tools": []any{"nope"}}, "unknown allowed_tools"},
		{"configure_card_agent", map[string]any{"card_id": id, "llm": "model:nope"}, "is not a configured model or router"},
		{"run_card_agent", nil, "card_id is required"},
		{"run_card_agent", map[string]any{"card_id": id}, "agent"},
	}
	failed := map[string]bool{}
	for _, c := range cases {
		f.refused(c.tool, c.args, c.want)
		failed[c.tool] = true
	}
	// The tools with nothing to get wrong take no arguments.
	for name := range registry {
		if !failed[name] && name != "list_brands" && name != "list_card_types" && name != "recent_cards" && name != "template_list" {
			t.Errorf("%s has no failure tested", name)
		}
	}

	// None of it left a mark.
	if brands := f.list("list_brands", nil); len(brands) != 1 {
		t.Errorf("brands = %v, want only the fixture's", names(brands, "name"))
	}
	if categories := f.list("list_categories", place); len(categories) != 2 {
		t.Errorf("categories = %v, want only the fixture's", names(categories, "name"))
	}
	if recent := f.list("recent_cards", nil); len(recent) != 1 {
		t.Errorf("cards = %v, want only the fixture's", names(recent, "title"))
	}
	if card := f.read(id); card.Title != "Here" || len(card.Blocks) != 0 || len(card.Tags) != 0 || len(card.FileAttachments) != 1 {
		t.Errorf("the card changed: %+v", card)
	}
}

func TestAnUnknownToolIsAnAnswerToo(t *testing.T) {
	f := newFixture(t)
	for name := range unported {
		got := Call(f.vault, name, nil)
		if !got.IsError || got.Content[0].Text != "unknown tool: "+name {
			t.Errorf("%s = %+v", name, got)
		}
	}
}

// Two categories under one name are not guessed between.
func TestACategoryNameSharedByTwoIsRefused(t *testing.T) {
	f := newFixture(t)
	twin := must(f.vault.CreateCategory(f.project, "Done"))(t)
	f.refused("delete_category", with(map[string]any{"category_name": "Done"}), "2 categories in BRUV are called")
	// By id there is nothing to guess.
	f.object("delete_category", with(map[string]any{"category_id": twin.ID}))
}
