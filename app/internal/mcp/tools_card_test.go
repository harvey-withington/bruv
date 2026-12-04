package mcp

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestSettingACardsOwnProperties(t *testing.T) {
	f := newFixture(t)
	id := f.card("Draft")

	if got := f.object("set_card_title", map[string]any{"card_id": id, "title": " Final "}); got["title"] != "Final" {
		t.Errorf("set_card_title = %v", got)
	}
	if got := f.object("set_card_description", map[string]any{"card_id": id, "description": "Done & dusted"}); got["description_length"] != 13.0 {
		t.Errorf("set_card_description = %v", got)
	}
	if got := f.object("set_card_type", map[string]any{"card_id": id, "card_type": "Task"}); got["type"] != "task" {
		t.Errorf("set_card_type = %v", got)
	}
	card := f.read(id)
	if card.Title != "Final" || card.Description != "Done & dusted" || card.Type != "task" {
		t.Errorf("card = %+v", card)
	}
	if want := typeBlockCount(f, "task"); len(card.Blocks) != want {
		t.Errorf("the card has %d blocks, want the task type's %d", len(card.Blocks), want)
	}

	f.object("set_card_description", map[string]any{"card_id": id, "description": ""})
	if got := f.read(id).Description; got != "" {
		t.Errorf("description = %q, want it cleared", got)
	}
}

func TestSetCardDueDate(t *testing.T) {
	f := newFixture(t)
	id := f.card("Dated")
	local := time.Date(2027, 3, 1, 14, 35, 0, 0, time.Local)
	cases := []struct {
		in   string
		want *time.Time
	}{
		{"2027-03-01", ptr(time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC))},
		{"2027-03-01T14:35:00+10:00", ptr(time.Date(2027, 3, 1, 4, 35, 0, 0, time.UTC))},
		{"2027-03-01T14:35", &local}, // no zone: the server's
		{"", nil},
	}
	for _, c := range cases {
		got := f.object("set_card_due_date", map[string]any{"card_id": id, "due_date": c.in})
		due := f.read(id).DueDate
		if (due == nil) != (c.want == nil) || (due != nil && !due.Equal(*c.want)) {
			t.Errorf("due date after %q = %v, want %v", c.in, due, c.want)
		}
		if (got["due_date"] == nil) != (c.want == nil) {
			t.Errorf("set_card_due_date %q answered %v", c.in, got)
		}
	}
}

func ptr[T any](v T) *T { return &v }

func TestCardTags(t *testing.T) {
	f := newFixture(t)
	id := f.card("Tagged")

	added := f.object("add_card_tags", map[string]any{"card_id": id, "tags": []string{"Travel", "food"}})
	if !reflect.DeepEqual(added["tags_added"], []any{"Travel", "food"}) {
		t.Errorf("add_card_tags = %v", added)
	}
	// A tag the card has, in whatever case, is not added again.
	again := f.object("add_card_tags", map[string]any{"card_id": id, "tags": []string{"TRAVEL", "work"}})
	if !reflect.DeepEqual(again["tags_added"], []any{"work"}) || !reflect.DeepEqual(again["tags"], []any{"Travel", "food", "work"}) {
		t.Errorf("add_card_tags again = %v", again)
	}
	// The card's tags become tags of the project it is filed in.
	projectTags := must(f.vault.ProjectTags(f.project))(t)
	if got := len(projectTags); got != 3 {
		t.Errorf("the project has %d tags, want the card's 3", got)
	}

	removed := f.object("remove_card_tags", map[string]any{"card_id": id, "tags": []string{"FOOD", "nope"}})
	if !reflect.DeepEqual(removed["tags_removed"], []any{"food"}) || !reflect.DeepEqual(removed["tags"], []any{"Travel", "work"}) {
		t.Errorf("remove_card_tags = %v", removed)
	}
	cleared := f.object("remove_card_tags", map[string]any{"card_id": id, "all": true})
	if !reflect.DeepEqual(cleared["tags"], []any{}) || len(f.read(id).Tags) != 0 {
		t.Errorf("remove_card_tags all = %v", cleared)
	}
}

func TestAddCardBlocksAndChecklistItems(t *testing.T) {
	f := newFixture(t)
	id := f.card("Trip")

	added := f.object("add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{
		{"type": "checklist", "label": "Packing", "key": "packing", "value": []string{"Passport", "Charger"}},
		{"type": "list", "label": "Stops", "value": []string{"Fitzroy"}},
		{"type": "checkbox", "label": "Booked", "value": "yes"},
		{"type": "number", "label": "Nights"},
	}})
	if added["blocks_added"] != 4.0 {
		t.Errorf("add_card_blocks = %v", added)
	}
	card := f.read(id)
	if got := texts(t, block(t, card, "Stops").Value); !slices.Equal(got, []string{"Fitzroy"}) {
		t.Errorf("Stops = %v", got)
	}
	if booked := block(t, card, "Booked").Value; booked != true {
		t.Errorf("Booked = %v, want true", booked)
	}
	if nights := block(t, card, "Nights").Value; nights != 0.0 {
		t.Errorf("Nights = %v, want an empty number", nights)
	}

	// Tick an item, then add more: the items there keep ids and ticks.
	packing := block(t, card, "packing")
	items := packing.Value.([]any)
	passport := items[0].(map[string]any)
	passport["done"] = true
	f.object("update_card", map[string]any{"card_id": id, "updates": []map[string]any{{"key": "Packing", "value": items}}})

	for _, which := range []string{"packing", "PACKING", packing.ID} { // key, label, block id
		got := f.object("add_checklist_items", map[string]any{"card_id": id, "checklist": which, "items": []any{"Adapter " + which}})
		if got["checklist"] != "Packing" || got["items_added"] != 1.0 {
			t.Errorf("add_checklist_items %q = %v", which, got)
		}
	}
	after := block(t, f.read(id), "packing").Value.([]any)
	if len(after) != 5 {
		t.Fatalf("the checklist has %d items, want 5", len(after))
	}
	if first := after[0].(map[string]any); first["id"] != passport["id"] || first["done"] != true {
		t.Errorf("Passport = %v, want its id and tick kept", first)
	}
}

func TestSetCardFields(t *testing.T) {
	f := newFixture(t)
	id := f.card("Fields")
	f.object("add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{
		{"type": "text", "label": "Venue", "key": "venue", "value": ""},
		{"type": "number", "label": "Seats", "key": "seats", "value": 0},
	}})

	got := f.object("set_card_fields", map[string]any{"card_id": id, "fields": map[string]any{
		"venue": "Forum", "seats": "12", "description": "Sold out", "typo": 1,
	}})
	if !reflect.DeepEqual(got["updated_fields"], []any{"venue", "seats"}) || got["description_set"] != true || !reflect.DeepEqual(got["skipped_unknown_keys"], []any{"typo"}) {
		t.Errorf("set_card_fields = %v", got)
	}
	card := f.read(id)
	if block(t, card, "venue").Value != "Forum" || block(t, card, "seats").Value != 12.0 || card.Description != "Sold out" {
		t.Errorf("card = %+v", card)
	}
}

// A field of the card's type that the card never got can still be filled.
func TestSetCardFieldsAddsAFieldOfTheCardsType(t *testing.T) {
	f := newFixture(t)
	fields := f.vault.CardTypeFields("task")
	i := slices.IndexFunc(fields, func(b core.Block) bool { return b.Key != "" && b.Type == core.BlockText })
	if i < 0 {
		t.Skip("the task type has no keyed text field")
	}
	key := fields[i].Key
	id := must(f.vault.CreateCard(app.CardDraft{Title: "Typed", Type: "task"}))(t).ID
	must(f.vault.UpdateCard(id, core.CardEdit{Blocks: &[]core.Block{}}))(t) // the card loses its fields

	f.object("set_card_fields", map[string]any{"card_id": id, "fields": map[string]any{key: "back"}})
	card := f.read(id)
	if len(card.Blocks) != 1 || block(t, card, key).Value != "back" {
		t.Errorf("blocks = %+v, want just %s, filled", card.Blocks, key)
	}
}

func TestUpdateCard(t *testing.T) {
	f := newFixture(t)
	id := f.card("Before")
	f.object("add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{
		{"type": "list", "label": "Flight Options", "key": "flights", "value": []string{"QF1"}},
	}})

	got := f.object("update_card", map[string]any{
		"card_id":  id,
		"title":    "After",
		"due_date": "2027-03-01",
		"tags":     []string{"travel"},
		"updates": []map[string]any{
			{"key": "flight options", "value": []string{"QF1", "VA2"}}, // by label
			{"key": "description", "value": "Booked"},                  // the card's own, never a block
			{"key": "Seat Notes", "value": "Aisle"},                    // a new key adds a text block
		},
	})
	if want := []any{"title", "description", "due_date", "tags", "blocks"}; !reflect.DeepEqual(got["updated"], want) {
		t.Errorf("updated = %v, want %v", got["updated"], want)
	}
	card := f.read(id)
	if card.Title != "After" || card.Description != "Booked" || card.DueDate == nil || !slices.Equal(card.Tags, []string{"travel"}) {
		t.Errorf("card = %+v", card)
	}
	if got := texts(t, block(t, card, "flights").Value); !slices.Equal(got, []string{"QF1", "VA2"}) {
		t.Errorf("flights = %v", got)
	}
	if notes := block(t, card, "seat_notes"); notes.Type != core.BlockText || notes.Label != "Seat Notes" || notes.Value != "Aisle" {
		t.Errorf("Seat Notes = %+v", notes)
	}

	// Saying again what is already so changes nothing, and says so.
	same := f.object("update_card", map[string]any{"card_id": id, "title": "After"})
	if !reflect.DeepEqual(same["updated"], []any{}) {
		t.Errorf("updated = %v, want nothing", same["updated"])
	}
}

// An update a block refuses leaves the whole card as it was.
func TestARefusedUpdateChangesNothing(t *testing.T) {
	f := newFixture(t)
	id := f.card("Steady")
	f.object("add_card_blocks", map[string]any{"card_id": id, "blocks": []map[string]any{{"type": "date", "label": "When", "key": "when", "value": "2027-03-01"}}})
	f.refused("update_card", map[string]any{"card_id": id, "title": "Changed", "updates": []map[string]any{{"key": "when", "value": "whenever"}}}, `block "when"`)
	if card := f.read(id); card.Title != "Steady" || block(t, card, "when").Value != "2027-03-01" {
		t.Errorf("card = %+v, want it untouched", card)
	}
}
