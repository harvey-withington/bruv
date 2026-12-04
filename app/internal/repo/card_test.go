package repo

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// --- Card CRUD ---

func TestCardCRUD(t *testing.T) {
	r := setupTestRepo(t)

	// Create
	card, err := r.CreateCard("feature", "Multi-board pinning")
	if err != nil {
		t.Fatalf("CreateCard: %v", err)
	}
	if card.Title != "Multi-board pinning" {
		t.Errorf("title = %q", card.Title)
	}
	if card.Type != "feature" {
		t.Errorf("type = %q", card.Type)
	}
	if card.ID == "" {
		t.Error("expected non-empty ID")
	}

	// Get
	got, err := r.GetCard(card.ID)
	if err != nil {
		t.Fatalf("GetCard: %v", err)
	}
	if got.Title != card.Title {
		t.Errorf("title mismatch")
	}

	// Update
	updated, err := r.UpdateCard(card.ID, func(c *core.Card) {
		c.Description = "Cards pinnable to multiple boards"
		c.Tags = []string{"core", "architecture"}
	})
	if err != nil {
		t.Fatalf("UpdateCard: %v", err)
	}
	if updated.Description != "Cards pinnable to multiple boards" {
		t.Error("description not updated")
	}
	if len(updated.Tags) != 2 {
		t.Errorf("tags count = %d, want 2", len(updated.Tags))
	}

	// List
	cards, err := r.ListCards()
	if err != nil {
		t.Fatalf("ListCards: %v", err)
	}
	if len(cards) != 1 {
		t.Fatalf("count = %d, want 1", len(cards))
	}

	// ListByType
	features, err := r.ListCardsByType("feature")
	if err != nil {
		t.Fatalf("ListCardsByType: %v", err)
	}
	if len(features) != 1 {
		t.Errorf("features count = %d, want 1", len(features))
	}
	brainstorms, _ := r.ListCardsByType("brainstorm")
	if len(brainstorms) != 0 {
		t.Errorf("brainstorms count = %d, want 0", len(brainstorms))
	}

	// Delete
	if err := r.DeleteCard(card.ID); err != nil {
		t.Fatalf("DeleteCard: %v", err)
	}
	cards, _ = r.ListCards()
	if len(cards) != 0 {
		t.Errorf("after delete, count = %d, want 0", len(cards))
	}
}
