package app

import (
	"github.com/harvey-withington/bruv-2.0/app/internal/blockvalue"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/slides"
)

// Slide decks and presenting. A deck is the value of a card's slide_deck
// block, and editing it is editing the card (UpdateCard). What is here
// is the rest: adding one slide without sending the whole deck, and the
// state of a presentation, which is never written to the card.

const (
	// TopicDeckLive: a deck's presentation moved (another slide, a
	// command to the output). Every console and remote follows it.
	TopicDeckLive = "deck.live"
	// TopicPresentingChanged: a card's output was switched on or off.
	TopicPresentingChanged = "presenting.changed"
)

// DeckLive is TopicDeckLive's payload: the deck, and its state now.
type DeckLive struct {
	CardID  string               `json:"card_id"`
	BlockID string               `json:"block_id"`
	State   slides.DeckLiveState `json:"state"`
}

// PresentingChanged is TopicPresentingChanged's payload.
type PresentingChanged struct {
	CardID string `json:"card_id"`
	Active bool   `json:"active"`
}

// CreateDeckSlide adds a slide to the end of a deck, in one write of the
// card as it is now, so two slides added at once (or one added during an
// edit) never lose each other. The slide gets an id, and only the fields
// its content type has are kept.
func (a *RepoAPI) CreateDeckSlide(cardID, blockID string, slide slides.Slide) (*core.Card, error) {
	card, err := a.v.repo.MutateCard(cardID, func(card *core.Card) error {
		deck, err := deckBlock(card, blockID)
		if err != nil {
			return err
		}
		value, err := blockvalue.CoerceForBlock(deck, slides.Append(deck.Value, slide))
		if err != nil {
			return err
		}
		deck.Value = value
		return nil
	})
	if err != nil {
		return nil, err
	}
	a.logActivity(core.ActivityUpdatedField, deckLabel(card, blockID), card.ID, card.Title, "")
	return card, a.cardWritten(card)
}

// deckBlock is the card's slide deck with this id.
func deckBlock(card *core.Card, blockID string) (*core.Block, error) {
	for i := range card.Blocks {
		if card.Blocks[i].ID != blockID {
			continue
		}
		if card.Blocks[i].Type != core.BlockSlideDeck {
			return nil, core.Errorf(core.ErrInvalid, "%s isn't a slide deck", card.Blocks[i].Label)
		}
		return &card.Blocks[i], nil
	}
	return nil, core.Errorf(core.ErrNotFound, "this card has no slide deck with id %q", blockID)
}

func deckLabel(card *core.Card, blockID string) string {
	if deck, err := deckBlock(card, blockID); err == nil {
		return deck.Label
	}
	return ""
}

// deck checks that a card has the deck named.
func (a *RepoAPI) deck(cardID, blockID string) error {
	card, err := a.v.repo.GetCard(cardID)
	if err != nil {
		return err
	}
	_, err = deckBlock(card, blockID)
	return err
}

// GetDeckLiveState returns where a deck's presentation is. A deck that
// hasn't been presented since the server started is at its first slide.
func (a *RepoAPI) GetDeckLiveState(cardID, blockID string) (slides.DeckLiveState, error) {
	if err := a.deck(cardID, blockID); err != nil {
		return slides.DeckLiveState{}, err
	}
	state, _ := a.v.stage.Live(cardID, blockID)
	return state, nil
}

// UpdateDeckLiveState replaces a deck's presentation state: the slide it
// is on, and the presenter's commands to the output. Nothing is written
// to the card, and every client is told at once. To start a presentation
// at a given slide, set it before switching the output on.
func (a *RepoAPI) UpdateDeckLiveState(cardID, blockID string, state slides.DeckLiveState) error {
	if err := state.Validate(); err != nil {
		return err
	}
	if err := a.deck(cardID, blockID); err != nil {
		return err
	}
	a.v.stage.SetLive(cardID, blockID, state)
	a.v.hub.Publish(TopicDeckLive, DeckLive{CardID: cardID, BlockID: blockID, State: state})
	return nil
}

// UpdatePresenting switches a card's output on or off. The output page
// (GetPresentURL) shows the card's deck only while it is on, and waits
// otherwise, so it can be set up before going live. A restart switches
// every output off.
func (a *RepoAPI) UpdatePresenting(cardID string, active bool) error {
	// Checked when switching on, so only real cards are remembered;
	// switching off a card that is gone is how it is forgotten.
	if active && !a.v.repo.CardExists(cardID) {
		return core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	}
	if a.v.stage.SetPresenting(cardID, active) {
		a.v.hub.Publish(TopicPresentingChanged, PresentingChanged{CardID: cardID, Active: active})
	}
	return nil
}

// ListPresentingCards returns the ids of the cards whose output is on.
func (a *RepoAPI) ListPresentingCards() ([]string, error) {
	ids := a.v.stage.PresentingCards()
	presenting := make([]string, 0, len(ids))
	for _, id := range ids {
		if a.v.repo.CardExists(id) {
			presenting = append(presenting, id)
			continue
		}
		// Deleted while it was presenting.
		if a.v.stage.Forget(id) {
			a.v.hub.Publish(TopicPresentingChanged, PresentingChanged{CardID: id, Active: false})
		}
	}
	return presenting, nil
}

// GetPresentURL returns the address of a card's output page, relative
// to the server: a page that shows the card's deck full screen and
// follows the presenter, for a browser source in OBS or a second
// screen. It needs no token (the address is signed) and works for
// twelve hours. Add "&bg=transparent" to lay it over video.
func (a *RepoAPI) GetPresentURL(cardID string) (string, error) {
	if !a.v.repo.CardExists(cardID) {
		return "", core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	}
	return a.urls.presentURL(a.v.repo.Manifest.ID, cardID), nil
}
