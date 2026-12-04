package mcp

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// cardChat is the tools of a chat about a card of the fixture's vault.
func (f *fixture) cardChat(cardID string, mode llm.AIMode) chat.Toolset {
	projectID := ""
	if len(f.filedIn(cardID)) > 0 {
		projectID = f.project
	}
	return NewChatTools(app.ChatToolsRequest{Vault: f.vault, Chat: chat.ChatRef{Kind: chat.KindCard, ID: cardID}, ProjectID: projectID, Mode: mode})
}

// projectChat is the tools of a chat about the fixture's project.
func (f *fixture) projectChat(mode llm.AIMode, level core.ProjectChatContextLevel) chat.Toolset {
	return NewChatTools(app.ChatToolsRequest{Vault: f.vault, Chat: chat.ChatRef{Kind: chat.KindProject, ID: f.project}, ProjectID: f.project, Mode: mode, ContextLevel: level})
}

// loose makes a card filed nowhere and returns its id.
func (f *fixture) loose(title string) string {
	f.t.Helper()
	return must(f.vault.CreateCard(app.CardDraft{Title: title}))(f.t).ID
}

func toolNames(tools chat.Toolset) []string {
	var names []string
	for _, def := range tools.Definitions() {
		names = append(names, def.Name)
	}
	return names
}

func run(t *testing.T, tools chat.Toolset, name string, arguments map[string]any) chat.ToolResult {
	t.Helper()
	return tools.Call(context.Background(), llm.ToolCall{ID: "call-1", Name: name, Arguments: jsonArgs(t, arguments)})
}

func TestEveryRegisteredToolSaysHowAChatMayUseIt(t *testing.T) {
	for name := range registry {
		if scopes[name] == scopeUnclassified {
			t.Errorf("%s has no scope rule (chat_scope.go)", name)
		}
	}
	for name := range scopes {
		if _, ok := registry[name]; !ok {
			t.Errorf("%s has a scope rule but is not a tool", name)
		}
	}
}

func TestWhatAChatIsOffered(t *testing.T) {
	f := newFixture(t)
	filed, unfiled := f.card("Filed"), f.loose("Loose")

	names := toolNames(f.cardChat(filed, llm.AIModeEdit))
	for _, want := range []string{"set_fields", "add_field", "set_card_title", "get_card", "search_cards", "create_card", "read_card_file"} {
		if !slices.Contains(names, want) {
			t.Errorf("a filed card's chat is not offered %s", want)
		}
	}
	for _, not := range []string{"suggest_pin", "create_brand", "list_projects", "update_cards", "workspace_index", "web_fetch"} {
		if slices.Contains(names, not) {
			t.Errorf("a filed card's chat is offered %s", not)
		}
	}

	names = toolNames(f.cardChat(unfiled, llm.AIModeEdit))
	if !slices.Contains(names, "suggest_pin") {
		t.Error("an unfiled card's chat is not offered suggest_pin")
	}
	for _, not := range []string{"search_cards", "create_card", "move_card", "list_categories"} {
		if slices.Contains(names, not) {
			t.Errorf("an unfiled card's chat is offered %s, which needs a project", not)
		}
	}

	if names := toolNames(f.cardChat(filed, llm.AIModeChat)); !slices.Equal(names, []string{"read_card_file"}) {
		t.Errorf("a talk-only chat is offered %v, want only read_card_file", names)
	}

	names = toolNames(f.projectChat(llm.AIModeEdit, core.ProjectChatContextAll))
	for _, want := range []string{"update_cards", "add_tags_to_cards", "move_card", "workspace_read_file", "template_list"} {
		if !slices.Contains(names, want) {
			t.Errorf("a project chat is not offered %s", want)
		}
	}
	for _, not := range []string{"set_fields", "suggest_pin", "read_card_file", "create_project"} {
		if slices.Contains(names, not) {
			t.Errorf("a project chat is offered %s", not)
		}
	}
	if names := toolNames(f.projectChat(llm.AIModeEdit, core.ProjectChatContextMetadata)); slices.Contains(names, "workspace_read_file") || !slices.Contains(names, "workspace_index") {
		t.Errorf("at the metadata level a project chat should see the file tree but no contents: %v", names)
	}
	if names := toolNames(f.projectChat(llm.AIModeEdit, core.ProjectChatContextNone)); slices.Contains(names, "workspace_index") {
		t.Error("at the none level a project chat is offered workspace_index")
	}
}

func TestAChatReachesOnlyItsProject(t *testing.T) {
	f := newFixture(t)
	inside, outside := f.card("Inside"), f.loose("Outside")
	other := must(f.vault.CreateProject(must(f.vault.GetProjectView(f.project))(t).Project.StreamID, "Other"))(t)
	tools := f.projectChat(llm.AIModeEdit, core.ProjectChatContextAll)

	if result := run(t, tools, "set_card_title", map[string]any{"card_id": outside, "title": "Mine now"}); !result.IsError || !strings.Contains(result.Text, "not in this project") {
		t.Errorf("a card outside the project: %+v", result)
	}
	if f.read(outside).Title != "Outside" {
		t.Error("the card outside the project was changed")
	}
	if result := run(t, tools, "list_cards", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": other.Name}); !result.IsError || !strings.Contains(result.Text, "own project") {
		t.Errorf("naming another project: %+v", result)
	}
	if result := run(t, tools, "create_brand", map[string]any{"name": "Empire"}); !result.IsError {
		t.Errorf("a vault-wide tool ran in a chat: %+v", result)
	}
	if result := run(t, tools, "create_card", map[string]any{"title": "No home"}); !result.IsError || !strings.Contains(result.Text, "needs a category") {
		t.Errorf("create_card with no category: %+v", result)
	}

	// The project is the default, and a card made in it is within reach.
	made := run(t, tools, "create_card", map[string]any{"title": "Fresh", "category": "To do"})
	if made.IsError || !strings.HasPrefix(made.Summary, "Created card 'Fresh' (ID: ") {
		t.Fatalf("create_card in the project: %+v", made)
	}
	id := strings.TrimSuffix(strings.TrimPrefix(made.Summary, "Created card 'Fresh' (ID: "), ")")
	if result := run(t, tools, "set_card_title", map[string]any{"card_id": id, "title": "Fresher"}); result.IsError {
		t.Errorf("the card the turn made is out of reach: %+v", result)
	}

	// Search answers only with the project's cards.
	found := run(t, tools, "search_cards", map[string]any{"query": "Outside"})
	if found.IsError || strings.Contains(found.Text, outside) {
		t.Errorf("search reached outside the project: %+v", found)
	}
	if found := run(t, tools, "search_cards", map[string]any{"query": "Inside"}); !strings.Contains(found.Text, inside) {
		t.Errorf("search lost a card of the project: %+v", found)
	}
}

func TestACardChatsOwnTools(t *testing.T) {
	f := newFixture(t)
	id := f.loose("Loose")
	tools := f.cardChat(id, llm.AIModeEdit)

	if result := run(t, tools, "add_field", map[string]any{"key": "todo", "label": "To-Do", "field_type": "checklist", "value": []string{"One", "Two"}}); result.IsError {
		t.Fatalf("add_field: %+v", result)
	}
	if got := texts(t, block(t, f.read(id), "todo").Value); !slices.Equal(got, []string{"One", "Two"}) {
		t.Errorf("the new checklist holds %v", got)
	}
	if result := run(t, tools, "add_field", map[string]any{"key": "notes", "label": "Notes", "field_type": "text"}); result.IsError {
		t.Fatalf("add_field with no value: %+v", result)
	}
	if result := run(t, tools, "set_fields", map[string]any{"fields": map[string]any{"notes": "Remember the milk"}}); result.IsError || !strings.Contains(result.Summary, "notes") {
		t.Fatalf("set_fields: %+v", result)
	}
	if got := block(t, f.read(id), "notes").Value; got != "Remember the milk" {
		t.Errorf("notes = %v", got)
	}
	if result := run(t, tools, "add_field", map[string]any{"key": "deck", "label": "Deck", "field_type": "slide_deck"}); !result.IsError {
		t.Errorf("add_field made a kind it shouldn't: %+v", result)
	}

	pinned := run(t, tools, "suggest_pin", map[string]any{"category_id": f.done, "reason": "It is finished"})
	if pinned.IsError || pinned.Pin == nil || pinned.Pin.Status != "accepted" || pinned.Pin.Breadcrumb != "Good Egg / Apps / BRUV / Done" {
		t.Fatalf("suggest_pin: %+v %+v", pinned, pinned.Pin)
	}
	if got := f.filedIn(id); !slices.Equal(got, []string{f.done}) {
		t.Errorf("the card is filed in %v", got)
	}
	if again := run(t, tools, "suggest_pin", map[string]any{"category_id": f.todo, "reason": "Or here"}); !again.IsError {
		t.Errorf("a filed card was pinned again: %+v", again)
	}
}

func TestSuggestPinMakesAPlaceThatIsNotThereAndHonoursConfidence(t *testing.T) {
	f := newFixture(t)
	id := f.loose("Loose")
	unsure := NewChatTools(app.ChatToolsRequest{Vault: f.vault, Chat: chat.ChatRef{Kind: chat.KindCard, ID: id}, Mode: llm.AIModeEdit, MinConfidence: llm.ConfidenceHigh})
	result := run(t, unsure, "suggest_pin", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Side", "category": "Ideas", "reason": "Maybe", "confidence": "low"})
	if result.IsError || result.Pin == nil || result.Pin.Status != "pending" || len(f.filedIn(id)) != 0 {
		t.Fatalf("an unsure pin: %+v %+v", result, result.Pin)
	}
	if tree := must(f.vault.GetTree())(t); len(tree.Brands[0].Streams[0].Projects) != 1 {
		t.Error("an unsure pin made a project")
	}

	sure := f.cardChat(id, llm.AIModeEdit)
	result = run(t, sure, "suggest_pin", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Side", "category": "Ideas", "reason": "Yes"})
	if result.IsError || result.Pin.Status != "accepted" || len(f.filedIn(id)) != 1 {
		t.Fatalf("a pin to a new place: %+v", result)
	}
}

func TestAPinIsRefusedWhereTheCardsTypeIsNotTaken(t *testing.T) {
	f := newFixture(t)
	types := must(f.vault.ListCardTypes())(t)
	if len(types) < 2 {
		t.Skip("needs two card types")
	}
	taken, other := types[0].ID, types[1].ID
	f.call("update_category", with(map[string]any{"category_id": f.done, "accepted_types": []string{taken}}))
	id := f.loose("Loose")
	f.call("set_card_type", map[string]any{"card_id": id, "card_type": other})

	tools := f.cardChat(id, llm.AIModeSuggest)
	stage := func(name string, arguments map[string]any) chat.Staging {
		return tools.Stage(llm.ToolCall{ID: "c", Name: name, Arguments: jsonArgs(t, arguments)})
	}
	if s := stage("suggest_pin", map[string]any{"category_id": f.done, "reason": "Done"}); len(s.Edits) != 0 || !strings.Contains(s.Text, "only accepts card types") {
		t.Fatalf("a pin its category would refuse was staged: %+v", s)
	}
	// With the type change staged first, the same pin stands.
	if s := stage("set_card_type", map[string]any{"card_id": id, "card_type": taken}); len(s.Edits) != 1 {
		t.Fatalf("set_card_type: %+v", s)
	}
	if s := stage("suggest_pin", map[string]any{"category_id": f.done, "reason": "Done"}); len(s.Edits) != 1 || s.Edits[0].Label != "Pin to Good Egg / Apps / BRUV / Done" {
		t.Fatalf("the pin after the type change: %+v", s)
	}
	if s := stage("set_card_type", map[string]any{"card_id": id, "card_type": "no-such-type"}); len(s.Edits) != 0 {
		t.Errorf("an unknown type was staged: %+v", s)
	}
}

func TestStagedChangesChangeNothingUntilTheyAreCalled(t *testing.T) {
	f := newFixture(t)
	a, b := f.card("Alpha"), f.card("Beta")
	tools := f.projectChat(llm.AIModeSuggest, core.ProjectChatContextAll)

	s := tools.Stage(llm.ToolCall{Name: "update_cards", Arguments: jsonArgs(t, map[string]any{"updates": []map[string]any{
		{"card_id": a, "title": "Alpha 2", "tags_to_add": []string{"urgent"}},
		{"card_id": b, "description": "About beta"},
	}})})
	if len(s.Edits) != 2 || !strings.HasPrefix(s.Text, "Staged for the user's approval: ") {
		t.Fatalf("update_cards staged as %+v", s)
	}
	if s.Edits[0].Label != "Alpha: change title, tags added" {
		t.Errorf("label = %q", s.Edits[0].Label)
	}
	if f.read(a).Title != "Alpha" {
		t.Fatal("staging changed the card")
	}

	// Applying is calling the edit as it was kept.
	apply := f.projectChat(llm.AIModeEdit, core.ProjectChatContextAll)
	for _, edit := range s.Edits {
		if result := apply.Call(context.Background(), llm.ToolCall{Name: edit.Tool, Arguments: edit.Input}); result.IsError {
			t.Fatalf("applying %q: %+v", edit.Label, result)
		}
	}
	if card := f.read(a); card.Title != "Alpha 2" || !slices.Contains(card.Tags, "urgent") {
		t.Errorf("Alpha after applying: %q %v", card.Title, card.Tags)
	}
	if f.read(b).Description != "About beta" {
		t.Errorf("Beta's description = %q", f.read(b).Description)
	}

	tagged := tools.Stage(llm.ToolCall{Name: "add_tags_to_cards", Arguments: jsonArgs(t, map[string]any{"card_ids": []string{a, b}, "tags": []string{"later"}})})
	if len(tagged.Edits) != 2 || tagged.Edits[0].Tool != "add_card_tags" {
		t.Errorf("add_tags_to_cards staged as %+v", tagged)
	}
	if out := tools.Stage(llm.ToolCall{Name: "set_card_title", Arguments: map[string]any{"card_id": f.loose("Out"), "title": "x"}}); len(out.Edits) != 0 {
		t.Errorf("a change outside the project was staged: %+v", out)
	}
	if !tools.IsWrite("update_cards") || tools.IsWrite("get_card") || tools.IsWrite("web_search") {
		t.Error("IsWrite is wrong about update_cards, get_card or web_search")
	}
}

func TestACardChatIsRemindedOnceOfEmptyFieldsAndOfFiling(t *testing.T) {
	f := newFixture(t)
	id := f.loose("Loose")
	f.call("add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{{"type": "text", "label": "Notes", "key": "notes", "value": ""}}})
	tools := f.cardChat(id, llm.AIModeEdit)

	nudges := tools.Nudges(nil, nil)
	if len(nudges) != 2 || !strings.Contains(nudges[0], "notes") || !strings.Contains(nudges[1], "suggest_pin") {
		t.Fatalf("nudges = %v", nudges)
	}
	if again := tools.Nudges(nil, nil); len(again) != 0 {
		t.Errorf("reminded twice: %v", again)
	}

	// A turn that filled the fields and filed the card is not reminded.
	done := f.cardChat(id, llm.AIModeEdit)
	run(t, done, "set_fields", map[string]any{"fields": map[string]any{"notes": "Filled"}})
	run(t, done, "suggest_pin", map[string]any{"category_id": f.todo, "reason": "Next"})
	if nudges := done.Nudges(nil, nil); len(nudges) != 0 {
		t.Errorf("nudged after doing both: %v", nudges)
	}
	if nudges := f.projectChat(llm.AIModeEdit, core.ProjectChatContextAll).Nudges(nil, nil); len(nudges) != 0 {
		t.Errorf("a project chat was nudged: %v", nudges)
	}
}
