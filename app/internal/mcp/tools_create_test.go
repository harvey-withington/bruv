package mcp

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestCreatingTheHierarchy(t *testing.T) {
	f := newFixture(t)

	brand := f.object("create_brand", map[string]any{"name": "Side Gigs", "description": "Not the day job"})
	if brand["name"] != "Side Gigs" || brand["description"] != "Not the day job" || brand["id"] == "" {
		t.Errorf("create_brand = %v", brand)
	}

	// Each level above the new thing is made when it isn't there.
	stream := f.object("create_stream", map[string]any{"brand": "Music", "name": "Albums", "description": "Records"})
	if stream["name"] != "Albums" || stream["description"] != "Records" {
		t.Errorf("create_stream = %v", stream)
	}
	project := f.object("create_project", map[string]any{"brand": "Music", "stream": "Singles", "name": "Summer", "description": "Out in June"})
	if project["name"] != "Summer" || project["description"] != "Out in June" {
		t.Errorf("create_project = %v", project)
	}
	category := f.object("create_category", map[string]any{"brand": "Film", "stream": "Shorts", "project": "Heist", "name": "Shot"})
	if category["name"] != "Shot" {
		t.Errorf("create_category = %v", category)
	}

	if got := names(f.list("list_brands", nil), "name"); !slices.Equal(got, []string{"Good Egg", "Side Gigs", "Music", "Film"}) {
		t.Errorf("brands = %v", got)
	}
	if got := names(f.list("list_streams", map[string]any{"brand": "Music"}), "name"); !slices.Equal(got, []string{"Albums", "Singles"}) {
		t.Errorf("Music's streams = %v", got)
	}
	// An existing level is found whatever its case, never made twice.
	f.object("create_stream", map[string]any{"brand": "MUSIC", "name": "Live"})
	if got := names(f.list("list_brands", nil), "name"); len(got) != 4 {
		t.Errorf("brands = %v, want no second Music", got)
	}
}

func TestCreateCategoryAtAPosition(t *testing.T) {
	f := newFixture(t)
	made := f.object("create_category", with(map[string]any{"name": "Doing", "position": 1}))
	if made["position"] != 1.0 {
		t.Errorf("position = %v, want 1", made["position"])
	}
	f.object("create_category", with(map[string]any{"name": "Archive"}))
	if got := names(f.list("list_categories", place), "name"); !slices.Equal(got, []string{"To do", "Doing", "Done", "Archive"}) {
		t.Errorf("categories = %v", got)
	}
}

func TestCreateCard(t *testing.T) {
	f := newFixture(t)

	loose := f.object("create_card", map[string]any{"title": "  A thought  "})
	if loose["title"] != "A thought" || loose["type"] != "brainstorm" || loose["pinned_to"] != "inbox (unfiled)" {
		t.Errorf("create_card = %v", loose)
	}
	if filed := f.filedIn(loose["card_id"].(string)); len(filed) != 0 {
		t.Errorf("an unfiled card is filed in %v", filed)
	}

	made := f.object("create_card", with(map[string]any{
		"title":       "Trip to Melbourne",
		"card_type":   "TASK", // by label, whatever the case
		"category":    "to do",
		"tags":        []string{"travel", " "},
		"description": "Three days & two nights",
		"due_date":    "2027-03-01",
		"blocks": []map[string]any{
			{"type": "checklist", "label": "Packing", "value": []any{"Passport", map[string]any{"text": "Charger", "done": true}}},
			{"type": "date", "label": "Flight", "key": "flight", "format": "date-time", "value": "2027-03-01T09:30:00+10:00"},
			{"label": "Notes", "value": "Window seat"}, // no type is a text block
		},
	}))
	if made["type"] != "task" || made["pinned_to"] != "Good Egg / Apps / BRUV / To do" {
		t.Errorf("create_card = %v", made)
	}
	id := made["card_id"].(string)
	card := f.read(id)
	if card.Description != "Three days & two nights" || !slices.Equal(card.Tags, []string{"travel"}) {
		t.Errorf("card = %+v", card)
	}
	if want := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC); card.DueDate == nil || !card.DueDate.Equal(want) {
		t.Errorf("due date = %v, want %v", card.DueDate, want)
	}
	if got := f.filedIn(id); !slices.Equal(got, []string{f.todo}) {
		t.Errorf("filed in %v, want To do", got)
	}
	packing := block(t, card, "Packing")
	if got := texts(t, packing.Value); packing.Type != core.BlockChecklist || !slices.Equal(got, []string{"Passport", "Charger"}) {
		t.Errorf("Packing = %+v", packing)
	}
	if done := packing.Value.([]any)[1].(map[string]any)["done"]; done != true {
		t.Errorf("Charger's tick = %v, want it kept", done)
	}
	if flight := block(t, card, "flight"); flight.Meta["format"] != "date-time" || !strings.HasPrefix(flight.Value.(string), "2027-03-01T09:30") {
		t.Errorf("Flight = %+v, want the time kept", flight)
	}
	if notes := block(t, card, "Notes"); notes.Type != core.BlockText || notes.Value != "Window seat" {
		t.Errorf("Notes = %+v", notes)
	}

	// Filing makes what isn't there.
	elsewhere := f.object("create_card", map[string]any{"title": "Riff", "brand": "Music", "stream": "Ideas", "project": "Album", "category": "Sketches"})
	if elsewhere["pinned_to"] != "Music / Ideas / Album / Sketches" {
		t.Errorf("pinned_to = %v", elsewhere["pinned_to"])
	}
}

// A block whose key the card's type already gave it fills that field
// rather than becoming a second block under the key.
func TestCreateCardFillsItsTypesFields(t *testing.T) {
	f := newFixture(t)
	fields := f.vault.CardTypeFields("task")
	i := slices.IndexFunc(fields, func(b core.Block) bool { return b.Key != "" && b.Type == core.BlockText })
	if i < 0 {
		t.Skip("the task type has no keyed text field")
	}
	key := fields[i].Key
	made := f.object("create_card", map[string]any{"title": "Typed", "card_type": "task", "blocks": []map[string]any{{"type": "text", "key": key, "value": "filled"}}})
	card := f.read(made["card_id"].(string))
	if n, want := len(card.Blocks), typeBlockCount(f, "task"); n != want {
		t.Errorf("the card has %d blocks, want the type's %d", n, want)
	}
	if got := block(t, card, key).Value; got != "filled" {
		t.Errorf("%s = %v, want it filled", key, got)
	}
}

// A create that is refused leaves no card behind for a retry to add to.
func TestARefusedCreateCardLeavesNothing(t *testing.T) {
	f := newFixture(t)
	fields := f.vault.CardTypeFields("task")
	i := slices.IndexFunc(fields, func(b core.Block) bool { return b.Key != "" && b.Type == core.BlockDate })
	if i < 0 {
		t.Skip("the task type has no date field to refuse a value")
	}
	f.refused("create_card", map[string]any{"title": "Half made", "card_type": "task", "blocks": []map[string]any{{"type": "date", "key": fields[i].Key, "value": "whenever"}}}, "could not parse")
	if found := f.list("search_cards", map[string]any{"query": "Half"}); len(found) != 0 {
		t.Errorf("the refused card is still there: %v", found)
	}
}

func TestCreateCardType(t *testing.T) {
	f := newFixture(t)
	made := f.object("create_card_type", map[string]any{"label": "Recipe", "description": "Things to cook", "ai_hint": "food"})
	if made["id"] != "recipe" || made["label"] != "Recipe" || !strings.HasPrefix(made["color"].(string), "#") {
		t.Errorf("create_card_type = %v", made)
	}
	// It is usable at once, by label.
	card := f.object("create_card", map[string]any{"title": "Dal", "card_type": "recipe"})
	if card["type"] != "recipe" {
		t.Errorf("type = %v", card["type"])
	}
}
