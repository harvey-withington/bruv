package cardtype

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func findType(t *testing.T, s *Catalog, id string) core.CardTypeInfo {
	t.Helper()
	for _, ct := range s.ListTypes() {
		if ct.ID == id {
			return ct
		}
	}
	t.Fatalf("card type %q not listed", id)
	return core.CardTypeInfo{}
}

// Picking an icon for a built-in type in the editor used to be dropped
// silently: the override only carried color + template, so the badge
// never showed it (Harvey, 2026-09-27).
func TestUpdateBuiltinTypePersistsIcon(t *testing.T) {
	s, _ := newMergeCatalog(t)

	if err := s.UpdateBuiltinType("task", func(ov *core.BuiltinOverride) { ov.Color, ov.Icon = "#123456", "rocket" }); err != nil {
		t.Fatal(err)
	}
	got := findType(t, s, "task")
	if got.Icon != "rocket" || got.Color != "#123456" {
		t.Fatalf("override not applied: icon=%q color=%q", got.Icon, got.Color)
	}

	// An emptied field goes back to the default, and the others stay.
	if err := s.UpdateBuiltinType("task", func(ov *core.BuiltinOverride) { ov.Icon = "" }); err != nil {
		t.Fatal(err)
	}
	if got := findType(t, s, "task"); got.Icon != "" || got.Color != "#123456" {
		t.Fatalf("icon should be cleared and the colour kept, got icon=%q color=%q", got.Icon, got.Color)
	}
}

func TestUpdateBuiltinTypeRejectsUserType(t *testing.T) {
	s, _ := newMergeCatalog(t)
	err := s.UpdateBuiltinType("not-builtin", func(ov *core.BuiltinOverride) { ov.Icon = "rocket" })
	if core.CodeOf(err) != core.ErrNotFound {
		t.Fatalf("err = %v, want not_found for a non-built-in id", err)
	}
}
