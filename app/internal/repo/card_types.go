package repo

// Repo-scoped card types / templates / built-in overrides.
//
// Card types live in the repo — at <root>/card_types.json — so that a
// BRUV repo is self-contained and shareable. Types, reusable templates,
// and the per-repo customisations of built-in types all travel with the
// project data that references them.

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// GetUserTypeStore reads the repo-scoped card types store. Returns an
// empty store (not an error) only when the file does not exist — that's
// the normal state for a fresh repo before anything has been saved. Any
// other read/parse failure is returned, and callers must not save (or
// reseed) over a store they failed to read.
func (r *Repository) GetUserTypeStore() (core.UserTypeStore, error) {
	var store core.UserTypeStore
	data, err := fsutil.ReadFile(r.cardTypesPath())
	if err != nil {
		if os.IsNotExist(err) {
			return store, nil
		}
		return store, err
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return core.UserTypeStore{}, err
	}
	upgradeTemplates(&store)
	return store, nil
}

// upgradeTemplates brings the templates' retired block types up to date,
// as a card's are when it is read; the next save keeps them so.
func upgradeTemplates(store *core.UserTypeStore) {
	for i := range store.Templates {
		core.UpgradeBlocks("", store.Templates[i].Blocks)
	}
}

// SaveUserTypeStore atomically writes the repo-scoped card types store.
// It is a blind replace; for a read-modify-write use UpdateUserTypeStore
// so concurrent edits aren't lost.
func (r *Repository) SaveUserTypeStore(store core.UserTypeStore) error {
	unlock := lockPath(r.cardTypesPath())
	defer unlock()
	return r.writeUserTypeStoreLocked(store)
}

// UpdateUserTypeStore loads the card types store under its file lock,
// applies fn and saves the result. A failed load aborts before fn runs,
// so an unreadable store is never overwritten. An error from fn aborts
// without writing; ErrNoChange from fn skips the write (nil error).
func (r *Repository) UpdateUserTypeStore(fn func(store *core.UserTypeStore) error) (core.UserTypeStore, error) {
	unlock := lockPath(r.cardTypesPath())
	defer unlock()

	store, err := r.GetUserTypeStore()
	if err != nil {
		return core.UserTypeStore{}, err
	}
	if err := fn(&store); err != nil {
		if errors.Is(err, ErrNoChange) {
			return store, nil
		}
		return core.UserTypeStore{}, err
	}
	if err := r.writeUserTypeStoreLocked(store); err != nil {
		return core.UserTypeStore{}, err
	}
	return store, nil
}

func (r *Repository) writeUserTypeStoreLocked(store core.UserTypeStore) error {
	upgradeTemplates(&store) // a template written by an older client
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return writeKnown(r.cardTypesPath(), data)
}
