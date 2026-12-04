package repo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// PinCard pins a Card to a specific Category.
//
// The Pin record on disk also carries a ProjectID field. It is kept for
// on-disk format compatibility and written equal to CategoryID; lookups
// key purely on CategoryID, because older pins may hold a real project
// ID there.
//
// The new pin goes to the end of the category: one past the highest
// position any card holds there (0 for an empty category).
func (r *Repository) PinCard(cardID, categoryID string) error {
	existing, err := r.ListCardsInCategory(categoryID)
	if err != nil {
		return err
	}
	position := 0
	for _, p := range existing {
		if p.Position >= position {
			position = p.Position + 1
		}
	}
	return r.PinCardAt(cardID, categoryID, position)
}

// PinCardAt pins a Card to a specific Category with an explicit position.
func (r *Repository) PinCardAt(cardID, categoryID string, position int) error {
	if _, err := r.GetCard(cardID); err != nil {
		return err
	}

	return r.mutatePinFile(cardID, func(pinFile *core.PinFile) error {
		// Check for duplicate pin (category-keyed; same card can't be
		// pinned twice to the same category).
		for _, p := range pinFile.Pins {
			if p.CategoryID == categoryID {
				return core.Errorf(core.ErrConflict, "card %q is already pinned to category %q", cardID, categoryID)
			}
		}

		pinFile.Pins = append(pinFile.Pins, core.Pin{
			CardID:     cardID,
			ProjectID:  categoryID, // see PinCard
			CategoryID: categoryID,
			Position:   position,
			PinnedAt:   time.Now().UTC(),
		})
		return nil
	})
}

// UnpinCard removes a Card's pin from a specific Category. Matches on
// CategoryID alone, whatever the pin's ProjectID holds.
func (r *Repository) UnpinCard(cardID, categoryID string) error {
	return r.mutatePinFile(cardID, func(pinFile *core.PinFile) error {
		found := false
		filtered := make([]core.Pin, 0, len(pinFile.Pins))
		for _, p := range pinFile.Pins {
			if p.CategoryID == categoryID {
				found = true
				continue
			}
			filtered = append(filtered, p)
		}

		if !found {
			return core.Errorf(core.ErrNotFound, "card %q is not pinned to category %q", cardID, categoryID)
		}
		pinFile.Pins = filtered
		return nil
	})
}

// ListCardPins returns all pins for a Card.
func (r *Repository) ListCardPins(cardID string) ([]core.Pin, error) {
	pinFile, err := r.loadPinFile(cardID)
	if err != nil {
		return nil, err
	}
	return pinFile.Pins, nil
}

// ListCardsInCategory returns all pin records for the given category,
// keyed on CategoryID alone (see PinCard).
//
// This scans every pin file; the SQLite index answers the same question
// fast.
func (r *Repository) ListCardsInCategory(categoryID string) ([]core.Pin, error) {
	cardDirs, err := listSubdirs(r.pinsBasePath())
	if err != nil {
		return nil, fmt.Errorf("list pin directories: %w", err)
	}

	var matched []core.Pin
	for _, cardID := range cardDirs {
		pinFile, err := r.loadPinFile(cardID)
		if err != nil {
			continue
		}
		for _, p := range pinFile.Pins {
			if p.CategoryID == categoryID {
				matched = append(matched, p)
			}
		}
	}

	// Sort by position
	for i := 0; i < len(matched); i++ {
		for j := i + 1; j < len(matched); j++ {
			if matched[j].Position < matched[i].Position {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
	}

	return matched, nil
}

// MoveCardInCategory updates a card's position within a category.
func (r *Repository) MoveCardInCategory(cardID, categoryID string, newPosition int) error {
	return r.mutatePinFile(cardID, func(pinFile *core.PinFile) error {
		for i := range pinFile.Pins {
			if pinFile.Pins[i].CategoryID == categoryID {
				pinFile.Pins[i].Position = newPosition
				return nil
			}
		}
		return core.Errorf(core.ErrNotFound, "card %q is not pinned to category %q", cardID, categoryID)
	})
}

// MoveCardToCategory moves a card from one category to another. The
// pin's ProjectID follows its CategoryID (see PinCard).
func (r *Repository) MoveCardToCategory(cardID, fromCategoryID, toCategoryID string, newPosition int) error {
	unlock := lockPath(r.pinsFilePath(cardID))
	defer unlock()

	pinFile, err := r.loadPinFile(cardID)
	if err != nil {
		return err
	}

	// A card already pinned to the destination (pinned there by the AI,
	// say, then dragged across on a board that hadn't caught up) must end
	// up there ONCE: the source pin is dropped and the existing
	// destination pin takes the new position. Rewriting the source pin in
	// place would leave two pins to the same category, which the index's
	// unique key refuses and a board renders twice.
	alreadyThere := -1
	for i := range pinFile.Pins {
		if pinFile.Pins[i].CategoryID == toCategoryID {
			alreadyThere = i
			break
		}
	}

	found := false
	kept := pinFile.Pins[:0]
	for i := range pinFile.Pins {
		p := pinFile.Pins[i]
		if p.CategoryID == fromCategoryID && fromCategoryID != toCategoryID {
			found = true
			if alreadyThere >= 0 {
				continue // destination pin exists — this one goes
			}
			p.ProjectID = toCategoryID
			p.CategoryID = toCategoryID
			p.Position = newPosition
		} else if i == alreadyThere {
			found = found || fromCategoryID == toCategoryID
			p.Position = newPosition
		}
		kept = append(kept, p)
	}
	pinFile.Pins = kept

	if !found {
		return core.Errorf(core.ErrNotFound, "card %q is not pinned to category %q", cardID, fromCategoryID)
	}

	return r.savePinFile(pinFile)
}

// Internal helpers

func (r *Repository) pinsBasePath() string {
	return filepath.Join(r.Root, pinsDir)
}

func (r *Repository) loadPinFile(cardID string) (*core.PinFile, error) {
	path := r.pinsFilePath(cardID)
	if !fileExists(path) {
		return &core.PinFile{
			CardID: cardID,
			Pins:   []core.Pin{},
		}, nil
	}

	var pf core.PinFile
	if err := readJSON(path, &pf); err != nil {
		return nil, fmt.Errorf("read pin file for card %q: %w", cardID, err)
	}
	return &pf, nil
}

// mutatePinFile runs fn on a fresh read of the card's pin file under its
// lock and saves the result; a pin file left with no pins is removed
// along with its directory. ErrNoChange from fn skips the write (nil
// error); any other error aborts without writing.
func (r *Repository) mutatePinFile(cardID string, fn func(pf *core.PinFile) error) error {
	unlock := lockPath(r.pinsFilePath(cardID))
	defer unlock()

	pinFile, err := r.loadPinFile(cardID)
	if err != nil {
		return err
	}
	if err := fn(pinFile); err != nil {
		if errors.Is(err, ErrNoChange) {
			return nil
		}
		return err
	}
	if len(pinFile.Pins) == 0 {
		pinsDir := r.pinsDirPath(cardID)
		if fileExists(pinsDir) {
			return os.RemoveAll(pinsDir)
		}
		return nil
	}
	return r.savePinFile(pinFile)
}

// savePinFile writes a pin file. Callers hold lockPath(pinsFilePath)
// across their load → save (see mutatePinFile).
func (r *Repository) savePinFile(pf *core.PinFile) error {
	dir := r.pinsDirPath(pf.CardID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create pin directory: %w", err)
	}
	return writeJSON(r.pinsFilePath(pf.CardID), pf)
}
