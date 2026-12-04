package repo

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CreateCard creates a new Card in the flat cards/ directory.
func (r *Repository) CreateCard(cardType, title string) (*core.Card, error) {
	return r.createCard(uuid.New().String(), cardType, title)
}

// ErrCardExists is CreateCardWithID's answer when the id is already taken.
var ErrCardExists = core.Errorf(core.ErrConflict, "a card with that id already exists")

// CreateCardWithID creates a card under an id the caller chose — a device
// that made the card offline already links to it by that id. The id must
// be a UUID; an id already in use is ErrCardExists.
func (r *Repository) CreateCardWithID(id, cardType, title string) (*core.Card, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, core.Errorf(core.ErrInvalid, "card id %q is not a UUID", id)
	}
	unlock := lockPath(r.cardFilePath(id))
	defer unlock()
	if fileExists(r.cardFilePath(id)) {
		return nil, ErrCardExists
	}
	return r.createCard(id, cardType, title)
}

func (r *Repository) createCard(id, cardType, title string) (*core.Card, error) {
	if title == "" {
		return nil, core.Errorf(core.ErrInvalid, "a card needs a title")
	}

	now := time.Now().UTC()
	card := &core.Card{
		ID:           id,
		Type:         cardType,
		Title:        title,
		CreatedAt:    now,
		UpdatedAt:    now,
		Rev:          1,
		ContextLevel: core.ContextProject,
		Tags:         []string{},
		Blocks:       []core.Block{},
	}

	if err := writeJSON(r.cardFilePath(card.ID), card); err != nil {
		return nil, fmt.Errorf("write card: %w", err)
	}

	return card, nil
}

// GetCard reads a Card by its ID, migrating an older on-disk shape as it
// reads (see legacyCard). The next save persists the migrated shape, so
// old files heal themselves without a schema version.
func (r *Repository) GetCard(id string) (*core.Card, error) {
	path := r.cardFilePath(id)
	if !fileExists(path) {
		return nil, core.Errorf(core.ErrNotFound, "no card with id %q", id)
	}

	var legacy legacyCard
	if err := readJSON(path, &legacy); err != nil {
		return nil, err
	}
	card := legacy.migrate()
	return &card, nil
}

// CardExists reports whether a card file with this ID is on disk.
func (r *Repository) CardExists(id string) bool {
	return validID(id) == nil && fileExists(r.cardFilePath(id))
}

// ListCards returns all Cards in the repository.
func (r *Repository) ListCards() ([]core.Card, error) {
	ids, err := r.listCardIDs()
	if err != nil {
		return nil, fmt.Errorf("list card files: %w", err)
	}

	cards := make([]core.Card, 0, len(ids))
	for _, id := range ids {
		card, err := r.GetCard(id)
		if err != nil {
			continue
		}
		cards = append(cards, *card)
	}
	return cards, nil
}

// ErrNoChange, returned from a MutateCard closure, means "nothing to save":
// the card is returned as read and no write happens.
var ErrNoChange = errors.New("no change")

// UpdateCard updates a Card using an update function. The card's file lock
// is held from the read to the write, so concurrent updates never lose
// each other's changes.
func (r *Repository) UpdateCard(id string, update func(*core.Card)) (*core.Card, error) {
	return r.MutateCard(id, func(card *core.Card) error {
		update(card)
		return nil
	})
}

// MutateCard is UpdateCard with an error-returning closure, run under the
// card's file lock on a fresh read. A nil return saves the card (stamping
// UpdatedAt); ErrNoChange skips the write and returns the card with a nil
// error; any other error aborts without writing and is returned. The
// closure must not call other locking card writes for the same card.
func (r *Repository) MutateCard(id string, fn func(*core.Card) error) (*core.Card, error) {
	if err := validID(id); err != nil {
		return nil, err
	}
	path := r.cardFilePath(id)
	unlock := lockPath(path)
	defer unlock()

	card, err := r.GetCard(id)
	if err != nil {
		return nil, err
	}
	if err := fn(card); err != nil {
		if errors.Is(err, ErrNoChange) {
			return card, nil
		}
		return nil, err
	}
	card.UpdatedAt = time.Now().UTC()
	card.Rev++

	if err := writeJSON(path, card); err != nil {
		return nil, fmt.Errorf("write card: %w", err)
	}
	return card, nil
}

// UpdateCardDirect writes a pre-modified card directly to disk. It is a
// blind whole-card write: anything saved since the caller read the card is
// overwritten. Prefer MutateCard for read-modify-write; this remains for
// importers writing freshly created cards.
func (r *Repository) UpdateCardDirect(id string, card *core.Card) error {
	if err := validID(id); err != nil {
		return err
	}
	path := r.cardFilePath(id)
	unlock := lockPath(path)
	defer unlock()
	card.Rev++
	return writeJSON(path, card)
}

// DeleteCard removes a Card and its associated pins.
func (r *Repository) DeleteCard(id string) error {
	cardPath := r.cardFilePath(id)
	// Held so an in-flight MutateCard can't re-create the file after
	// the delete.
	unlock := lockPath(cardPath)
	defer unlock()
	if !fileExists(cardPath) {
		return core.Errorf(core.ErrNotFound, "no card with id %q", id)
	}

	// Remove the card file
	if err := os.Remove(cardPath); err != nil {
		return fmt.Errorf("delete card file: %w", err)
	}
	// Should a sync bring the card back just as it was, that is news.
	known.forget(cardPath)

	// Remove pins directory for this card if it exists
	pinsDir := r.pinsDirPath(id)
	if fileExists(pinsDir) {
		if err := os.RemoveAll(pinsDir); err != nil {
			return fmt.Errorf("delete card pins: %w", err)
		}
	}

	// Chat history is not stored in the repo (it is personal, keyed by
	// repo ID outside it), so deleting it is the caller's job.

	// Remove comments file if it exists
	_ = os.Remove(r.commentsFilePath(id))

	// Remove agent file if it exists, under the agent lock so an agent
	// config write in flight can't re-create it after the delete.
	unlockAgent := r.lockAgent(id)
	_ = os.Remove(r.agentFilePath(id))
	unlockAgent()

	// Remove the card's attachment files: nothing else names them.
	_ = os.RemoveAll(r.attachmentsDirPath(id))

	return nil
}

// DuplicateCard creates a copy of an existing card with a new ID.
//
// Attachments need a deep copy: each file lives at
// <repo>/attachments/<cardID>/<attachmentID>, so reusing the source's
// attachment IDs against the new card's ID would resolve to a path
// that doesn't exist. We copy the bytes to the new card's attachment
// directory under fresh IDs and rewrite the metadata to match. If any
// step fails we remove the partially-populated directory so the next
// retry starts clean.
func (r *Repository) DuplicateCard(srcCardID string) (*core.Card, error) {
	src, err := r.GetCard(srcCardID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	newCard := *src
	newCard.ID = uuid.New().String()
	newCard.CreatedAt = now
	newCard.UpdatedAt = now
	newCard.Rev = 1

	if len(src.FileAttachments) > 0 {
		copies, err := r.duplicateAttachmentFiles(src.ID, newCard.ID, src.FileAttachments)
		if err != nil {
			_ = os.RemoveAll(r.attachmentsDirPath(newCard.ID))
			return nil, fmt.Errorf("duplicate attachments: %w", err)
		}
		newCard.FileAttachments = copies
	}

	if err := writeJSON(r.cardFilePath(newCard.ID), &newCard); err != nil {
		_ = os.RemoveAll(r.attachmentsDirPath(newCard.ID))
		return nil, fmt.Errorf("write duplicated card: %w", err)
	}
	return &newCard, nil
}

// UpdateCardBlocks replaces a card's blocks.
func (r *Repository) UpdateCardBlocks(cardID string, blocks []core.Block) (*core.Card, error) {
	return r.UpdateCard(cardID, func(card *core.Card) {
		card.Blocks = blocks
	})
}

// ListCardsByType returns all Cards of a specific type.
func (r *Repository) ListCardsByType(cardType string) ([]core.Card, error) {
	allCards, err := r.ListCards()
	if err != nil {
		return nil, err
	}

	var filtered []core.Card
	for _, card := range allCards {
		if card.Type == cardType {
			filtered = append(filtered, card)
		}
	}
	return filtered, nil
}

// ListCardFiles returns the raw file paths of all card JSON files.
// Useful for index rebuilding.
func (r *Repository) ListCardFiles() ([]string, error) {
	ids, err := r.listCardIDs()
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(ids))
	for _, id := range ids {
		paths = append(paths, r.cardFilePath(id))
	}
	return paths, nil
}

// listCardIDs returns the IDs of every card file in the cards directory,
// sorted. The directory also holds per-card sidecars (<id>.comments.json,
// <id>.agent.json) and temp files, so names go through the same predicate
// the index uses — otherwise sidecars parse as empty phantom cards.
func (r *Repository) listCardIDs() ([]string, error) {
	entries, err := os.ReadDir(r.cardsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if id, ok := core.CardIDFromFileName(e.Name()); ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, nil
}
