package mcp

import (
	"reflect"
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func names(items []map[string]any, key string) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i], _ = item[key].(string)
	}
	return out
}

func TestListingTheHierarchy(t *testing.T) {
	f := newFixture(t)
	cases := []struct {
		tool string
		args map[string]any
		want []string
	}{
		{"list_brands", nil, []string{"Good Egg"}},
		{"list_streams", map[string]any{"brand": "good egg"}, []string{"Apps"}},
		{"list_streams", map[string]any{"brand": "good-egg"}, []string{"Apps"}}, // by slug
		{"list_projects", map[string]any{"brand": "Good Egg", "stream": "apps"}, []string{"BRUV"}},
		{"list_categories", place, []string{"To do", "Done"}},
	}
	for _, c := range cases {
		if got := names(f.list(c.tool, c.args), "name"); !slices.Equal(got, c.want) {
			t.Errorf("%s %v = %v, want %v", c.tool, c.args, got, c.want)
		}
	}
	// Ids ride along: the tools that take one get it from here.
	if got := names(f.list("list_categories", place), "id"); !slices.Equal(got, []string{f.todo, f.done}) {
		t.Errorf("list_categories ids = %v", got)
	}
}

func TestListCardTypes(t *testing.T) {
	f := newFixture(t)
	ids := names(f.list("list_card_types", nil), "id")
	for _, want := range []string{"brainstorm", "task", "reference", "agent"} {
		if !slices.Contains(ids, want) {
			t.Errorf("list_card_types = %v, want it to hold %s", ids, want)
		}
	}
}

func TestListCards(t *testing.T) {
	f := newFixture(t)
	first, second := f.card("First"), f.card("Second")
	must(f.vault.UpdateCard(second, core.CardEdit{Tags: &[]string{"urgent"}}))(t)

	board := f.list("list_cards", place)
	if got := names(board, "category"); !slices.Equal(got, []string{"To do", "Done"}) {
		t.Fatalf("categories = %v", got)
	}
	if board[0]["category_id"] != f.todo {
		t.Errorf("category_id = %v, want %s", board[0]["category_id"], f.todo)
	}
	cards := board[0]["cards"].([]any)
	if len(cards) != 2 {
		t.Fatalf("To do holds %d cards, want 2", len(cards))
	}
	want := []map[string]any{
		{"card_id": first, "title": "First", "type": "", "position": 0.0},
		{"card_id": second, "title": "Second", "type": "", "position": 1.0, "tags": []any{"urgent"}},
	}
	for i, card := range cards {
		if !reflect.DeepEqual(card, want[i]) {
			t.Errorf("card %d = %v, want %v", i, card, want[i])
		}
	}
	if done := board[1]["cards"].([]any); len(done) != 0 {
		t.Errorf("Done = %v, want no cards (and an empty list, not null)", done)
	}

	one := f.list("list_cards", with(map[string]any{"category": "done"}))
	if got := names(one, "category"); !slices.Equal(got, []string{"Done"}) {
		t.Errorf("one category = %v", got)
	}
}

func TestSearchAndRecentCards(t *testing.T) {
	f := newFixture(t)
	filed := f.card("Sourdough starter")
	loose := must(f.vault.CreateCard(app.CardDraft{Title: "Rye loaf"}))(t).ID

	found := f.list("search_cards", map[string]any{"query": "sourdough"})
	if len(found) != 1 || found[0]["card_id"] != filed || found[0]["title"] != "Sourdough starter" {
		t.Fatalf("search_cards = %v", found)
	}
	if found[0]["project_context"] != "Good Egg › Apps › BRUV" {
		t.Errorf("project_context = %q", found[0]["project_context"])
	}

	recent := f.list("recent_cards", nil)
	if got := names(recent, "card_id"); !slices.Equal(got, []string{loose, filed}) {
		t.Fatalf("recent_cards = %v, want the newest first", got)
	}
	if recent[0]["project_context"] != "" || recent[1]["project_context"] != "Good Egg › Apps › BRUV" {
		t.Errorf("project contexts = %q, %q", recent[0]["project_context"], recent[1]["project_context"])
	}
	if recent[0]["updated_at"] == nil {
		t.Error("recent_cards doesn't say when the card changed")
	}
	if one := f.list("recent_cards", map[string]any{"limit": 1}); len(one) != 1 {
		t.Errorf("limit 1 returned %d cards", len(one))
	}
}

func TestGetCard(t *testing.T) {
	f := newFixture(t)
	id := f.card("Plain")
	got := f.object("get_card", map[string]any{"card_id": id})
	if got["id"] != id || got["title"] != "Plain" {
		t.Errorf("get_card = %v", got)
	}
	if _, named := got["label_names"]; named {
		t.Error("a card with no project tags has label_names")
	}

	// A project tag the card holds by id comes back named.
	tags := must(f.vault.CreateProjectTag(f.project, app.ProjectTagDraft{Name: "Urgent"}))(t)
	must(f.vault.UpdateCard(id, core.CardEdit{ProjectTagIDs: &[]string{tags[0].ID, "gone"}}))(t)
	got = f.object("get_card", map[string]any{"card_id": id})
	if want := []any{"Urgent", "gone"}; !reflect.DeepEqual(got["label_names"], want) {
		t.Errorf("label_names = %v, want %v", got["label_names"], want)
	}
}
