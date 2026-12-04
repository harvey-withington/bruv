package index

import (
	"fmt"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestListRecentCardIDs(t *testing.T) {
	idx, _ := setupTestIndex(t)
	if ids, err := idx.ListRecentCardIDs(5); err != nil || len(ids) != 0 {
		t.Fatalf("an empty index: %v, %v", ids, err)
	}
	base := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	// a..e a minute apart, e the newest; then three more in e's second.
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		card := &core.Card{ID: id, Title: id, UpdatedAt: base.Add(time.Duration(i) * time.Minute)}
		if err := idx.IndexCard(card, base, ""); err != nil {
			t.Fatal(err)
		}
	}
	list := func(limit int) string {
		t.Helper()
		ids, err := idx.ListRecentCardIDs(limit)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(ids)
	}
	if got := list(2); got != "[e d]" {
		t.Errorf("the newest two = %s", got)
	}
	if got := list(5); got != "[e d c b a]" {
		t.Errorf("all five = %s", got)
	}
	if got := list(50); got != "[e d c b a]" {
		t.Errorf("a limit past the end = %s", got)
	}
	if got := list(0); got != "[]" {
		t.Errorf("no limit = %s, want nothing", got)
	}

	// Cards sharing the last listed card's second all come back: the
	// index can't order them, so the caller must.
	newest := base.Add(4 * time.Minute)
	for i, id := range []string{"e2", "e3", "e4"} {
		card := &core.Card{ID: id, Title: id, UpdatedAt: newest.Add(time.Duration(i+1) * 100 * time.Millisecond)}
		if err := idx.IndexCard(card, base, ""); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := idx.ListRecentCardIDs(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 4 {
		t.Fatalf("with four cards in the newest second, limit 2 = %v, want all four", ids)
	}
	for _, id := range ids {
		if id == "d" {
			t.Errorf("an older card was listed: %v", ids)
		}
	}
	if ids, _ := idx.ListRecentCardIDs(5); len(ids) != 5 || ids[4] != "d" {
		t.Errorf("limit 5 = %v, want the four and d", ids)
	}

	// An edit moves a card to the front.
	if err := idx.IndexCard(&core.Card{ID: "a", Title: "a", UpdatedAt: base.Add(time.Hour)}, base, ""); err != nil {
		t.Fatal(err)
	}
	if got := list(1); got != "[a]" {
		t.Errorf("after editing a = %s", got)
	}
}
