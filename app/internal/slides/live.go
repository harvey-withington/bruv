package slides

import (
	"slices"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// DeckLiveState is where a deck's presentation is: which slide is up, and
// the presenter's last commands to the output. It is never written to
// the card: moving to the next slide is not an edit.
//
// The Seq fields are counters. A new number is a command (play or pause
// the video, page the slide, step the gallery); the output acts once on
// each number it hasn't seen. The names are camelCase because the state
// is laid over the deck's own value for the output page.
type DeckLiveState struct {
	CurrentIndex int `json:"currentIndex"`
	VideoSeq     int `json:"videoSeq,omitempty"`
	// VideoAction is "play" or "pause".
	VideoAction string `json:"videoAction,omitempty"`
	// VideoFull shows the slide's video over the whole output.
	VideoFull bool `json:"videoFull,omitempty"`
	ScrollSeq int  `json:"scrollSeq,omitempty"`
	// ScrollDir is 1 (down) or -1 (up); 0 means down.
	ScrollDir   int `json:"scrollDir,omitempty"`
	CarouselSeq int `json:"carouselSeq,omitempty"`
	// CarouselDir is 1 (next) or -1 (previous); 0 means next.
	CarouselDir int `json:"carouselDir,omitempty"`
	// ImageFull shows the slide's image over the whole output.
	ImageFull bool `json:"imageFull,omitempty"`
}

// Validate refuses a state no console sends.
func (s DeckLiveState) Validate() error {
	switch {
	case s.CurrentIndex < 0:
		return core.Errorf(core.ErrInvalid, "a deck's current slide can't be before its first")
	case s.VideoAction != "" && s.VideoAction != "play" && s.VideoAction != "pause":
		return core.Errorf(core.ErrInvalid, "a video can be told to play or pause, not %q", s.VideoAction)
	case !isDirection(s.ScrollDir) || !isDirection(s.CarouselDir):
		return core.Errorf(core.ErrInvalid, "a direction is 1 or -1")
	}
	return nil
}

func isDirection(dir int) bool { return dir >= -1 && dir <= 1 }

// overlay lays the state over a deck value for the output page.
func (s DeckLiveState) overlay(deck map[string]any) {
	deck["currentIndex"] = s.CurrentIndex
	if s.VideoSeq != 0 {
		deck["videoSeq"] = s.VideoSeq
	}
	if s.VideoAction != "" {
		deck["videoAction"] = s.VideoAction
	}
	if s.VideoFull {
		deck["videoFull"] = true
	}
	if s.ScrollSeq != 0 {
		deck["scrollSeq"] = s.ScrollSeq
	}
	if s.ScrollDir != 0 {
		deck["scrollDir"] = s.ScrollDir
	}
	if s.CarouselSeq != 0 {
		deck["carouselSeq"] = s.CarouselSeq
	}
	if s.CarouselDir != 0 {
		deck["carouselDir"] = s.CarouselDir
	}
	if s.ImageFull {
		deck["imageFull"] = true
	}
}

// Stage is what a vault is presenting, held in memory only: the live
// state of each deck, and which cards' output is switched on. A restart
// forgets both, so nothing is shown until a presenter says so again. The
// zero value is ready to use.
type Stage struct {
	mu         sync.Mutex
	live       map[deckKey]DeckLiveState
	presenting map[string]bool
}

type deckKey struct{ cardID, blockID string }

// SetLive replaces a deck's live state. The caller has checked that the
// deck exists, so the map can't be grown with made-up ids.
func (s *Stage) SetLive(cardID, blockID string, state DeckLiveState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.live == nil {
		s.live = map[deckKey]DeckLiveState{}
	}
	s.live[deckKey{cardID, blockID}] = state
}

// Live is a deck's live state; ok is false when none has been set.
func (s *Stage) Live(cardID, blockID string) (state DeckLiveState, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok = s.live[deckKey{cardID, blockID}]
	return state, ok
}

// SetPresenting switches a card's output on or off, and says whether
// that changed anything.
func (s *Stage) SetPresenting(cardID string, active bool) (changed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.presenting[cardID] == active {
		return false
	}
	if s.presenting == nil {
		s.presenting = map[string]bool{}
	}
	if active {
		s.presenting[cardID] = true
	} else {
		delete(s.presenting, cardID)
	}
	return true
}

// Presenting reports whether a card's output is switched on.
func (s *Stage) Presenting(cardID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.presenting[cardID]
}

// PresentingCards is the ids of the cards whose output is switched on,
// sorted.
func (s *Stage) PresentingCards() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.presenting))
	for id := range s.presenting {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Forget drops everything held for a card that is gone, and says whether
// its output was switched on.
func (s *Stage) Forget(cardID string) (wasPresenting bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.live {
		if key.cardID == cardID {
			delete(s.live, key)
		}
	}
	wasPresenting = s.presenting[cardID]
	delete(s.presenting, cardID)
	return wasPresenting
}
