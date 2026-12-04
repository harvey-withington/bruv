// Package chat is BRUV's built-in chat engine: the conversations a person
// has with a model about a card or a project. It keeps their history,
// runs a turn (the model, its tool calls, the budget, Stop), stages the
// changes a reviewed chat proposes, and words the prompt.
//
// It knows nothing of vaults or transports. What a turn may do to a vault
// comes in as a Toolset, and what the prompt says about the vault as plain
// values (CardContext, ProjectContext); internal/app supplies both.
package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// ChatKind is what a chat is about.
type ChatKind string

const (
	KindCard    ChatKind = "card"
	KindProject ChatKind = "project"
)

// ChatRef names a chat: the card or the project it is about. There is
// one chat for each.
type ChatRef struct {
	Kind ChatKind `json:"kind"`
	ID   string   `json:"id"`
}

// projectPrefix marks a project chat's file, as BRUV 1.0 named it.
const projectPrefix = "__project__"

// FileID is the name the chat's history is filed under: a card's id, or
// the project's behind a prefix, so the two can't collide.
func (r ChatRef) FileID() (string, error) {
	id := r.ID
	switch r.Kind {
	case KindCard:
	case KindProject:
		id = projectPrefix + r.ID
	default:
		return "", core.Errorf(core.ErrInvalid, "%q is not a kind of chat: use card or project", r.Kind)
	}
	// The id becomes a file name: nothing in it may leave the folder.
	if r.ID == "" || r.ID == "." || r.ID == ".." || strings.ContainsAny(r.ID, `/\:`) || strings.ContainsRune(r.ID, 0) {
		return "", core.Errorf(core.ErrInvalid, "%q is not a chat id", r.ID)
	}
	return id, nil
}

// Store keeps the chats of one vault, in the files BRUV 1.0 kept them in
// so an older data folder carries over as it is:
//
//	<dir>/<chat-id>.messages.json  one chat's history (core.ChatFile)
//	<dir>/model_choices.json       chat id -> the model that chat uses
//
// dir is chats/<repo-id> in the data folder: chats are personal, so they
// are never in the vault, which may be shared.
type Store struct {
	dir string
	// mu serialises every write: each is read, change, save, and two at
	// once (a reply landing while a bookmark is set) would lose one.
	mu sync.Mutex
}

// NewStore is the chats kept in dir. Nothing is created until a chat is
// written.
func NewStore(dir string) *Store { return &Store{dir: dir} }

// ErrUnchanged, returned from an Update closure, means there is nothing
// to save.
var ErrUnchanged = errors.New("chat unchanged")

func (s *Store) path(ref ChatRef) (id, path string, err error) {
	id, err = ref.FileID()
	if err != nil {
		return "", "", err
	}
	return id, filepath.Join(s.dir, id+".messages.json"), nil
}

// Load reads a chat. One nobody has written to yet is empty, not an
// error.
func (s *Store) Load(ref ChatRef) (*core.ChatFile, error) {
	id, path, err := s.path(ref)
	if err != nil {
		return nil, err
	}
	file := &core.ChatFile{CardID: id}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("read chat %s: %w", id, err)
	default:
		if err := json.Unmarshal(raw, file); err != nil {
			return nil, fmt.Errorf("read chat %s: %w", id, err)
		}
	}
	tidy(file)
	return file, nil
}

// tidy makes a chat safe to send: no list in it is null.
func tidy(file *core.ChatFile) {
	if file.Messages == nil {
		file.Messages = []core.ChatMessage{}
	}
	for i := range file.Messages {
		edits := file.Messages[i].PendingEdits
		for j := range edits {
			if edits[j].Input == nil {
				edits[j].Input = map[string]any{}
			}
		}
	}
}

// Update changes a chat with fn, run on a fresh read of it under the
// store's lock. An error from fn leaves the chat as it was; ErrUnchanged
// does too, and is not an error. Keep fn short: every writer waits on it.
func (s *Store) Update(ref ChatRef, fn func(file *core.ChatFile) error) (*core.ChatFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.Load(ref)
	if err != nil {
		return nil, err
	}
	if err := fn(file); err != nil {
		if errors.Is(err, ErrUnchanged) {
			return file, nil
		}
		return nil, err
	}
	tidy(file)
	_, path, _ := s.path(ref)
	return file, writeJSON(path, file)
}

// Append adds a message to a chat.
func (s *Store) Append(ref ChatRef, message core.ChatMessage) (*core.ChatFile, error) {
	return s.Update(ref, func(file *core.ChatFile) error {
		file.Messages = append(file.Messages, message)
		return nil
	})
}

// Clear empties a chat's history. The model it uses is kept.
func (s *Store) Clear(ref ChatRef) error {
	_, err := s.Update(ref, func(file *core.ChatFile) error {
		if len(file.Messages) == 0 {
			return ErrUnchanged
		}
		file.Messages = []core.ChatMessage{}
		return nil
	})
	return err
}

func (s *Store) choicesPath() string { return filepath.Join(s.dir, "model_choices.json") }

func (s *Store) choices() (map[string]llm.ModelRef, error) {
	choices := map[string]llm.ModelRef{}
	raw, err := os.ReadFile(s.choicesPath())
	if errors.Is(err, fs.ErrNotExist) {
		return choices, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the chats' model choices: %w", err)
	}
	if err := json.Unmarshal(raw, &choices); err != nil {
		return nil, fmt.Errorf("read the chats' model choices: %w", err)
	}
	return choices, nil
}

// ModelChoice is the model or router a chat uses in place of its task's;
// empty when it has none of its own.
func (s *Store) ModelChoice(ref ChatRef) (llm.ModelRef, error) {
	id, err := ref.FileID()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	choices, err := s.choices()
	return choices[id], err
}

// SetModelChoice records the model a chat uses; empty goes back to the
// task's.
func (s *Store) SetModelChoice(ref ChatRef, choice llm.ModelRef) error {
	id, err := ref.FileID()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	choices, err := s.choices()
	if err != nil {
		return err
	}
	if choices[id] == choice {
		return nil
	}
	if choice == "" {
		delete(choices, id)
	} else {
		choices[id] = choice
	}
	return writeJSON(s.choicesPath(), choices)
}

// writeJSON saves v as BRUV 1.0 wrote it (indented), readable by this
// user alone: a chat is private.
func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, raw, 0o600)
}
