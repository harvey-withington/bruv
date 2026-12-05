package app

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// What a device needs of the vault to take home what it did offline.

func TestAnEditMadeAgainstAnOldRevisionIsAConflict(t *testing.T) {
	f := newFixture(t)
	card := must(f.api.CreateCard(CardDraft{Title: "Plan"}))(t)
	read := card.Rev

	// Someone else edits the card after the device read it.
	moved := must(f.api.UpdateCard(card.ID, core.CardEdit{Title: ptr("Plan the launch")}))(t)
	if moved.Rev == read {
		t.Fatalf("an edit left the revision at %d", read)
	}

	_, err := f.api.UpdateCard(card.ID, core.CardEdit{ExpectedRev: &read, Description: ptr("Written offline")})
	wantCode(t, err, core.ErrConflict)
	if got := must(f.api.GetCard(card.ID))(t).Card; got.Description != "" || got.Rev != moved.Rev {
		t.Errorf("a refused edit wrote: %+v", got)
	}

	// Against the revision the card is at, it lands.
	saved := must(f.api.UpdateCard(card.ID, core.CardEdit{ExpectedRev: &moved.Rev, Description: ptr("Written offline")}))(t)
	if saved.Description != "Written offline" || saved.Title != "Plan the launch" {
		t.Errorf("saved = %+v", saved)
	}
}

func TestACardMadeOfflineKeepsTheIDItsDeviceGaveIt(t *testing.T) {
	f := newFixture(t)
	const id = "0b0e5f0c-6a61-4c6e-9d0a-3f1f1b6a7e11"
	card := must(f.api.CreateCard(CardDraft{ID: id, Title: "Made on the train", Type: "task"}))(t)
	if card.ID != id || card.Type != "task" || len(card.Blocks) == 0 {
		t.Errorf("card = %+v", card)
	}
	// Sent twice (the first answer never arrived), it is not made twice.
	_, err := f.api.CreateCard(CardDraft{ID: id, Title: "Made on the train"})
	wantCode(t, err, core.ErrConflict)
	_, err = f.api.CreateCard(CardDraft{ID: "not-an-id", Title: "Nope"})
	wantCode(t, err, core.ErrInvalid)
}
