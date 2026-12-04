// Package notify keeps the notifications BRUV has raised and sends each
// one out over the channels it asks for: the in-app list, the OS, email
// and a webhook.
package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// MaxNotifications is how many notifications the history keeps; older
// ones drop off the end.
const MaxNotifications = 200

// Notification is one entry of the in-app history.
type Notification struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	// Source says what raised it: "due_date", "alarm", "agent", "system".
	Source string `json:"source"`
	// RepoID is the vault the card is in; empty on entries from before
	// vaults were recorded.
	RepoID    string    `json:"repo_id,omitempty"`
	CardID    string    `json:"card_id,omitempty"`
	CardTitle string    `json:"card_title,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

// Store is the notification history: notifications.json, newest first.
// It is one list for the whole machine, whichever vault raised each.
type Store struct {
	mu   sync.Mutex
	path string
}

// OpenStore is the history kept at path.
func OpenStore(path string) *Store { return &Store{path: path} }

// List returns the history, newest first. A missing file is an empty
// history; one that can't be read or parsed is an error.
func (s *Store) List() ([]Notification, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

// Unread counts the notifications not yet read.
func (s *Store) Unread() (int, error) {
	list, err := s.List()
	return unread(list), err
}

func unread(list []Notification) int {
	count := 0
	for _, n := range list {
		if !n.Read {
			count++
		}
	}
	return count
}

// Add puts a notification at the front of the history and returns how
// many are now unread.
func (s *Store) Add(n Notification) (int, error) {
	return s.change(func(list []Notification) ([]Notification, bool) {
		list = slices.Insert(list, 0, n)
		if len(list) > MaxNotifications {
			list = list[:MaxNotifications]
		}
		return list, true
	})
}

// SetRead marks one notification read or unread and returns how many are
// now unread. An id that isn't there changes nothing: it was cleared
// meanwhile.
func (s *Store) SetRead(id string, read bool) (int, error) {
	return s.change(func(list []Notification) ([]Notification, bool) {
		i := slices.IndexFunc(list, func(n Notification) bool { return n.ID == id })
		if i < 0 || list[i].Read == read {
			return list, false
		}
		list[i].Read = read
		return list, true
	})
}

// SetAllRead marks every notification read or unread and returns how
// many are now unread.
func (s *Store) SetAllRead(read bool) (int, error) {
	return s.change(func(list []Notification) ([]Notification, bool) {
		changed := false
		for i := range list {
			changed = changed || list[i].Read != read
			list[i].Read = read
		}
		return list, changed
	})
}

// Delete removes one notification and returns how many are now unread.
// An id that isn't there changes nothing.
func (s *Store) Delete(id string) (int, error) {
	return s.change(func(list []Notification) ([]Notification, bool) {
		kept := slices.DeleteFunc(list, func(n Notification) bool { return n.ID == id })
		return kept, len(kept) != len(list)
	})
}

// Clear empties the history. It works on a history that can't be read
// too: it is the way back from a damaged file.
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write([]Notification{})
}

// change applies fn to the history and saves it if fn says it changed.
// A history that can't be read is never written over.
func (s *Store) change(fn func([]Notification) ([]Notification, bool)) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.read()
	if err != nil {
		return 0, err
	}
	next, changed := fn(list)
	if !changed {
		return unread(list), nil
	}
	if err := s.write(next); err != nil {
		return 0, err
	}
	return unread(next), nil
}

func (s *Store) read() ([]Notification, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return []Notification{}, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Notification
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("the notification history isn't valid JSON: %w", err)
	}
	if list == nil {
		list = []Notification{}
	}
	return list, nil
}

func (s *Store) write(list []Notification) error {
	out, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(s.path, out, 0o600)
}
