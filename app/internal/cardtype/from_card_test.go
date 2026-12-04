package cardtype

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// newFromCardCatalog is a catalog with the built-in schemas over a real
// temp repo, as the app wires it.
func newFromCardCatalog(t *testing.T) (*Catalog, *repo.Repository) {
	t.Helper()
	r, err := repo.InitAt(t.TempDir(), "Test Repo")
	if err != nil {
		t.Fatalf("repo.InitAt: %v", err)
	}
	reg, err := NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	return New(r, reg, nil), r
}

func TestCreateTypeFromCard(t *testing.T) {
	rt, r := newFromCardCatalog(t)

	card, err := r.CreateCard("", "Episode 12")
	if err != nil {
		t.Fatalf("CreateCard: %v", err)
	}
	// Three freeform blocks (empty keys), two of which we'll templatise.
	blocks := []core.Block{
		{ID: "b1", Type: core.BlockText, Label: "Notes", Value: "draft notes"},
		{ID: "b2", Type: core.BlockSelect, Label: "Priority", Value: "High",
			Meta: map[string]any{"options": []any{"Low", "High"}}},
		{ID: "b3", Type: core.BlockChecklist, Label: "Shots", Value: []any{"intro"}},
	}
	if _, err := r.UpdateCardBlocks(card.ID, blocks); err != nil {
		t.Fatalf("UpdateCardBlocks: %v", err)
	}

	info, _, err := rt.CreateTypeFromCard(card.ID, core.UserCardType{Label: "Episode", Icon: "calendar", Color: "#ec4899"}, []string{"b1", "b2"}, nil)
	if err != nil {
		t.Fatalf("CreateTypeFromCard: %v", err)
	}

	// --- The new type ---
	if info.ID == "" || info.Label != "Episode" || info.Color != "#ec4899" {
		t.Fatalf("type info = %+v, want Episode/#ec4899 with an id", info)
	}
	if info.Icon != "calendar" {
		t.Errorf("icon = %q, want calendar", info.Icon)
	}
	if info.TemplateID == "" {
		t.Fatal("type has no template id")
	}
	var found bool
	for _, ct := range rt.ListTypes() {
		if ct.ID == info.ID {
			found = true
			if ct.Icon != "calendar" {
				t.Errorf("listed type icon = %q, want calendar", ct.Icon)
			}
		}
	}
	if !found {
		t.Error("new type not in ListCardTypes")
	}

	// --- The template: selected blocks, keys derived, values stripped ---
	templates, _ := rt.ListTemplates()
	var tmpl *core.CardTemplate
	for i := range templates {
		if templates[i].ID == info.TemplateID {
			tmpl = &templates[i]
		}
	}
	if tmpl == nil {
		t.Fatal("template not found")
	}
	if len(tmpl.Blocks) != 2 {
		t.Fatalf("template has %d blocks, want 2 (only selected)", len(tmpl.Blocks))
	}
	byKey := map[string]core.Block{}
	for _, b := range tmpl.Blocks {
		byKey[b.Key] = b
	}
	notes, ok := byKey["notes"]
	if !ok {
		t.Fatalf("template missing 'notes' field; keys = %v", keysOf(tmpl.Blocks))
	}
	if notes.Value != "" {
		t.Errorf("template 'notes' value = %#v, want empty (stripped)", notes.Value)
	}
	priority, ok := byKey["priority"]
	if !ok {
		t.Fatalf("template missing 'priority' field; keys = %v", keysOf(tmpl.Blocks))
	}
	if priority.Meta["options"] == nil {
		t.Errorf("template 'priority' lost its options meta: %+v", priority.Meta)
	}

	// --- The card: switched type, keys assigned, values kept, NO duplicates ---
	updated, err := r.GetCard(card.ID)
	if err != nil {
		t.Fatalf("GetCard: %v", err)
	}
	if updated.Type != info.ID {
		t.Errorf("card type = %q, want %q", updated.Type, info.ID)
	}
	if len(updated.Blocks) != 3 {
		t.Fatalf("card has %d blocks, want 3 (no duplicate template fields appended); blocks = %+v", len(updated.Blocks), updated.Blocks)
	}
	for _, b := range updated.Blocks {
		switch b.ID {
		case "b1":
			if b.Key != "notes" || b.Value != "draft notes" {
				t.Errorf("b1 = key %q value %#v, want notes/'draft notes' (key assigned, value kept)", b.Key, b.Value)
			}
		case "b2":
			if b.Key != "priority" || b.Value != "High" {
				t.Errorf("b2 = key %q value %#v, want priority/'High'", b.Key, b.Value)
			}
		case "b3":
			if b.Key != "" {
				t.Errorf("b3 (unselected) key = %q, want empty (untouched)", b.Key)
			}
		}
	}
}

func TestCreateTypeFromCard_RequiresName(t *testing.T) {
	rt, r := newFromCardCatalog(t)
	card, _ := r.CreateCard("", "x")
	if _, _, err := rt.CreateTypeFromCard(card.ID, core.UserCardType{Label: "   ", Color: "#fff"}, nil, nil); err == nil {
		t.Error("expected error for blank name")
	}
}

func TestCreateTypeFromCard_KeepsChecklistItems(t *testing.T) {
	rt, r := newFromCardCatalog(t)

	card, err := r.CreateCard("", "Release checklist")
	if err != nil {
		t.Fatalf("CreateCard: %v", err)
	}
	blocks := []core.Block{
		{ID: "b1", Type: core.BlockChecklist, Label: "Steps", Value: []any{
			map[string]any{"id": "i1", "text": "Tag the release", "done": true},
			map[string]any{"id": "i2", "text": "Publish notes", "done": false},
		}},
		{ID: "b2", Type: core.BlockChecklist, Label: "Blank", Value: []any{
			map[string]any{"id": "j1", "text": "scratch", "done": false},
		}},
	}
	if _, err := r.UpdateCardBlocks(card.ID, blocks); err != nil {
		t.Fatalf("UpdateCardBlocks: %v", err)
	}

	// Keep b1's items as a starting structure; b2 is included but cleared.
	info, _, err := rt.CreateTypeFromCard(card.ID, core.UserCardType{Label: "Release", Color: "#22c55e"},
		[]string{"b1", "b2"}, []string{"b1"})
	if err != nil {
		t.Fatalf("CreateTypeFromCard: %v", err)
	}

	templates, _ := rt.ListTemplates()
	var tmpl *core.CardTemplate
	for i := range templates {
		if templates[i].ID == info.TemplateID {
			tmpl = &templates[i]
		}
	}
	if tmpl == nil {
		t.Fatal("template not found")
	}
	byKey := map[string]core.Block{}
	for _, b := range tmpl.Blocks {
		byKey[b.Key] = b
	}

	// b1 ("steps") keeps its items, but every item is reset to unchecked.
	steps, ok := byKey["steps"]
	if !ok {
		t.Fatalf("template missing 'steps' field; keys = %v", keysOf(tmpl.Blocks))
	}
	items, ok := steps.Value.([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("steps value = %#v, want 2 kept items", steps.Value)
	}
	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			t.Fatalf("checklist item is not a map: %#v", it)
		}
		if m["done"] != false {
			t.Errorf("kept checklist item done = %#v, want false (reset)", m["done"])
		}
	}

	// b2 ("blank") was not in keepValueIDs, so it's cleared to no items.
	blank, ok := byKey["blank"]
	if !ok {
		t.Fatalf("template missing 'blank' field; keys = %v", keysOf(tmpl.Blocks))
	}
	if got, ok := blank.Value.([]any); !ok || len(got) != 0 {
		t.Errorf("blank value = %#v, want empty slice (cleared)", blank.Value)
	}
}

func keysOf(blocks []core.Block) []string {
	out := make([]string, len(blocks))
	for i, b := range blocks {
		out[i] = b.Key
	}
	return out
}
