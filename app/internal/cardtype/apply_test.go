package cardtype

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestANewRepoIsSeededWithTypesAndStarterTemplates(t *testing.T) {
	s, _ := newFromCardCatalog(t)
	types := s.ListTypes()
	if len(types) != len(BuiltinTypes)+len(seedTypes) {
		t.Fatalf("types = %+v", types)
	}
	for _, typ := range types {
		if typ.TemplateID == "" {
			t.Errorf("%s has no starter template", typ.ID)
		}
		if typ.Builtin && typ.Description == "" {
			t.Errorf("%s has no description from its schema", typ.ID)
		}
	}
	templates, err := s.ListTemplates()
	if err != nil {
		t.Fatal(err)
	}
	// Listing again seeds nothing more.
	s.ListTypes()
	again, _ := s.ListTemplates()
	if len(templates) != 6 || len(again) != len(templates) {
		t.Fatalf("templates = %d then %d, want 6 both times", len(templates), len(again))
	}
}

func TestApplyTypeSwitchesAndMergesInOneWrite(t *testing.T) {
	s, r := newFromCardCatalog(t)
	card, err := r.CreateCard("", "Card")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.UpdateCardBlocks(card.ID, []core.Block{{ID: "mine", Type: core.BlockText, Label: "Scratch", Value: "keep me"}}); err != nil {
		t.Fatal(err)
	}

	got, changed, err := s.ApplyType(card.ID, "task")
	if err != nil || !changed {
		t.Fatalf("ApplyType: changed=%v err=%v", changed, err)
	}
	want := 1 // its own block, and the template's: all but the description, which every card has
	for _, b := range s.TemplateBlocks("task") {
		if b.Key != "description" {
			want++
		}
	}
	if got.Type != "task" || len(got.Blocks) != want || got.Blocks[0].Value != "keep me" {
		t.Fatalf("card = %+v, want a task with its own block and the template's %d", got, want-1)
	}
	if got.Rev != card.Rev+2 { // the blocks, then the type and its fields together
		t.Errorf("rev = %d, want one write for the type and its fields", got.Rev)
	}

	// Applying the type it already has changes nothing...
	again, changed, err := s.ApplyType(card.ID, "task")
	if err != nil || changed || again.Rev != got.Rev {
		t.Fatalf("re-apply: changed=%v rev=%d err=%v, want no write", changed, again.Rev, err)
	}
	// ...until the type gains a field, which the card then picks up.
	info := findType(t, s, "task")
	if _, err := s.UpdateTemplate(info.TemplateID, func(tmpl *core.CardTemplate) {
		tmpl.Blocks = append(tmpl.Blocks, core.Block{ID: "x", Type: core.BlockURL, Label: "Link", Key: "link", Value: ""})
	}); err != nil {
		t.Fatal(err)
	}
	refreshed, changed, err := s.ApplyType(card.ID, "task")
	if err != nil || !changed || len(refreshed.Blocks) != want+1 {
		t.Fatalf("refresh: changed=%v blocks=%d err=%v, want the new field", changed, len(refreshed.Blocks), err)
	}

	// An empty type leaves the card untyped and its blocks alone.
	untyped, changed, err := s.ApplyType(card.ID, "")
	if err != nil || !changed || untyped.Type != "" || len(untyped.Blocks) != want+1 {
		t.Fatalf("untype: %+v changed=%v err=%v", untyped, changed, err)
	}
}

func TestApplyTypeRefusesWhatDoesNotExist(t *testing.T) {
	s, r := newFromCardCatalog(t)
	card, _ := r.CreateCard("", "Card")
	if _, _, err := s.ApplyType(card.ID, "made-up"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("unknown type: err = %v, want not_found", err)
	}
	if _, _, err := s.ApplyType("00000000-0000-4000-8000-000000000000", "task"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("unknown card: err = %v, want not_found", err)
	}
	if got, _ := r.GetCard(card.ID); got.Type != "" {
		t.Errorf("a refused type was written: %q", got.Type)
	}
}

func TestTypeAndTemplateEditsAnnounceThemselves(t *testing.T) {
	_, r := newMergeCatalog(t)
	announced := 0
	s := New(r, nil, func() { announced++ })

	s.ListTypes() // seeding is not a change anyone made
	if announced != 0 {
		t.Fatalf("seeding announced %d changes", announced)
	}
	tmpl, err := s.CreateTemplate("  Layout ", nil)
	if err != nil || tmpl.Name != "Layout" || tmpl.Blocks == nil {
		t.Fatalf("template = %+v, %v", tmpl, err)
	}
	typ, err := s.CreateType(core.UserCardType{ID: "ignored", Label: " Field Note ", Icon: "leaf", TemplateID: tmpl.ID})
	if err != nil || typ.ID != "field-note" || typ.Label != "Field Note" || typ.Icon != "leaf" {
		t.Fatalf("type = %+v, %v", typ, err)
	}
	second, _ := s.CreateType(core.UserCardType{Label: "Field Note"})
	if second.ID != "field-note-2" {
		t.Errorf("a taken id should be suffixed, got %q", second.ID)
	}
	updated, err := s.UpdateType(typ.ID, func(t *core.UserCardType) { t.ID, t.Color = "hijacked", "#abcdef" })
	if err != nil || updated.ID != typ.ID || updated.Color != "#abcdef" || updated.Icon != "leaf" {
		t.Fatalf("updated = %+v, %v", updated, err)
	}
	renamed, err := s.UpdateTemplate(tmpl.ID, func(t *core.CardTemplate) { t.Name = "Renamed" })
	if err != nil || renamed.ID != tmpl.ID || renamed.Name != "Renamed" {
		t.Fatalf("renamed = %+v, %v", renamed, err)
	}
	if err := s.DeleteType(second.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTemplate(tmpl.ID); err != nil {
		t.Fatal(err)
	}
	if announced != 7 {
		t.Errorf("announced %d changes, want 7", announced)
	}

	// Refusals change nothing and announce nothing.
	for name, err := range map[string]error{
		"blank type label":    second2(s.CreateType(core.UserCardType{Label: " "})),
		"blank template name": second2(s.CreateTemplate("", nil)),
		"emptied type label":  second2(s.UpdateType(typ.ID, func(t *core.UserCardType) { t.Label = " " })),
	} {
		if core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: err = %v, want invalid", name, err)
		}
	}
	for name, err := range map[string]error{
		"update a missing type":     second2(s.UpdateType("nope", func(*core.UserCardType) {})),
		"update a built-in as user": second2(s.UpdateType("task", func(*core.UserCardType) {})),
		"delete a missing type":     s.DeleteType("nope"),
		"update a missing template": second2(s.UpdateTemplate("nope", func(*core.CardTemplate) {})),
		"delete a missing template": s.DeleteTemplate("nope"),
	} {
		if core.CodeOf(err) != core.ErrNotFound {
			t.Errorf("%s: err = %v, want not_found", name, err)
		}
	}
	if announced != 7 {
		t.Errorf("refusals announced changes: %d", announced)
	}
	if !s.TypeExists("field-note") || s.TypeExists("field-note-2") {
		t.Error("the catalog does not hold what the edits left")
	}
}

func second2[T any](_ T, err error) error { return err }

func TestAnUnknownTypeErrorIsNotFound(t *testing.T) {
	s, _ := newMergeCatalog(t)
	_, err := s.ResolveType("Field Note")
	if core.CodeOf(err) != core.ErrNotFound {
		t.Fatalf("err = %v (%s), want not_found", err, core.CodeOf(err))
	}
}
