package uncliengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// Chats records which of the engine's sessions is each BRUV chat's, by
// the chat's meta (a card's or a project's, as the page gives it to a new
// session), and the server the chat's vault is on. UNCLI keeps a
// session's meta only while it runs, so BRUV keeps its own record, on the
// computer whose UNCLI has the sessions.
type Chats struct {
	path string
	mu   sync.Mutex
}

// Chat is one chat's record.
type Chat struct {
	Session string `json:"session"`
	// Connection is the server the chat's vault is on: a saved
	// connection's id, or "" for the desktop app's own.
	Connection string `json:"connection,omitempty"`
}

// OpenChats is the record kept at path (made on the first change).
func OpenChats(path string) *Chats { return &Chats{path: path} }

// Get returns the chat's session; "" when it has none yet.
func (c *Chats) Get(meta string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	return all[meta].Session, err
}

// Find returns the chat a session is, and its meta; false when the
// session is no chat's.
func (c *Chats) Find(session string) (meta string, chat Chat, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	if err != nil || session == "" {
		return "", Chat{}, false
	}
	for m, record := range all {
		if record.Session == session {
			return m, record, true
		}
	}
	return "", Chat{}, false
}

// Set records the chat's session and its server; a blank session forgets
// the chat.
func (c *Chats) Set(meta string, chat Chat) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	if err != nil {
		return err
	}
	if chat.Session == "" {
		delete(all, meta)
	} else {
		all[meta] = chat
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(c.path, data, 0o600)
}

func (c *Chats) read() (map[string]Chat, error) {
	all := map[string]Chat{}
	data, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return all, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("read %s: %w", c.path, err)
	}
	return all, nil
}

// DeleteChat deletes a chat's session and its record; nothing for a chat
// that has none. The record is kept when the session can't be deleted, so
// it can still be found.
func (e *Engine) DeleteChat(chats *Chats, meta string) error {
	session, err := chats.Get(meta)
	if err != nil || session == "" {
		return err
	}
	if e == nil || e.core == nil {
		return errors.New("BRUV's UNCLI isn't running")
	}
	if err := e.call(nil, "Delete", session); err != nil {
		return err
	}
	return chats.Set(meta, Chat{})
}
