package repo

import (
	"errors"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Failures a user can cause carry the kind the UI reacts to, and the
// sentinels callers match on still match once wrapped.
func TestErrorKinds(t *testing.T) {
	r := setupTestRepo(t)
	card, err := r.CreateCard("note", "A card")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateBrand("Brand"); err != nil {
		t.Fatal(err)
	}

	_, missingCard := r.GetCard("00000000-0000-0000-0000-000000000000")
	_, badID := r.MutateCard("../escape", func(*core.Card) error { return nil })
	_, noTitle := r.CreateCard("note", "")
	_, duplicateBrand := r.CreateBrand("Brand")
	_, duplicateCard := r.CreateCardWithID(card.ID, "note", "Again")
	_, noAgent := r.UpdateAgentConfig(card.ID, func(*core.AgentConfig) error { return nil })
	_, missingRepo := Open(t.TempDir())

	cases := []struct {
		name string
		err  error
		want core.ErrorCode
	}{
		{"missing card", missingCard, core.ErrNotFound},
		{"unsafe id", badID, core.ErrInvalid},
		{"empty title", noTitle, core.ErrInvalid},
		{"duplicate brand", duplicateBrand, core.ErrConflict},
		{"duplicate card id", duplicateCard, core.ErrConflict},
		{"no agent", noAgent, core.ErrNotFound},
		{"unpin when not pinned", r.UnpinCard(card.ID, "cat-1"), core.ErrNotFound},
		{"missing repo", missingRepo, core.ErrNotFound},
	}
	for _, c := range cases {
		if c.err == nil {
			t.Errorf("%s: expected an error", c.name)
			continue
		}
		if got := core.CodeOf(c.err); got != c.want {
			t.Errorf("%s: kind = %q, want %q (%v)", c.name, got, c.want, c.err)
		}
	}

	if !errors.Is(duplicateCard, ErrCardExists) {
		t.Errorf("duplicate card id: %v is not ErrCardExists", duplicateCard)
	}
	if !errors.Is(noAgent, ErrAgentNotFound) {
		t.Errorf("no agent: %v is not ErrAgentNotFound", noAgent)
	}
}
