package index

import (
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestHasCard(t *testing.T) {
	idx, _ := setupTestIndex(t)
	if has, err := idx.HasCard("c1"); err != nil || has {
		t.Fatalf("HasCard on an empty index = %v, %v", has, err)
	}
	card := &core.Card{ID: "c1", Title: "A", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := idx.IndexCard(card, time.Now().UTC(), ""); err != nil {
		t.Fatal(err)
	}
	if has, err := idx.HasCard("c1"); err != nil || !has {
		t.Fatalf("HasCard after indexing = %v, %v", has, err)
	}
	if err := idx.DeleteCard("c1"); err != nil {
		t.Fatal(err)
	}
	if has, _ := idx.HasCard("c1"); has {
		t.Fatal("HasCard after deleting should be false")
	}
}

func TestCardPlacement(t *testing.T) {
	idx, _ := setupTestIndex(t)
	if placement, err := idx.CardPlacement("c1"); err != nil || len(placement) != 0 {
		t.Fatalf("placement of an unfiled card = %v, %v", placement, err)
	}
	now := time.Now().UTC()
	if err := idx.IndexPins("c1", []core.Pin{
		{CardID: "c1", ProjectID: "cat-1", CategoryID: "cat-1", Position: 3, PinnedAt: now},
		{CardID: "c1", ProjectID: "cat-2", CategoryID: "cat-2", Position: 0, PinnedAt: now},
	}); err != nil {
		t.Fatal(err)
	}
	if err := idx.IndexPins("c2", []core.Pin{{CardID: "c2", ProjectID: "cat-1", CategoryID: "cat-1", Position: 4, PinnedAt: now}}); err != nil {
		t.Fatal(err)
	}
	placement, err := idx.CardPlacement("c1")
	if err != nil {
		t.Fatal(err)
	}
	if len(placement) != 2 || placement["cat-1"] != 3 || placement["cat-2"] != 0 {
		t.Fatalf("placement = %v", placement)
	}
}
