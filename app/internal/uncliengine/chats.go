package uncliengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/harvey-withington/uncli/app/uncli"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// Chats records which of the engine's sessions is each BRUV chat's, by
// the chat's meta (a card's or a project's, as the page gives it to a new
// session), and the server the chat's vault is on, on the computer whose
// UNCLI has the sessions. A chat's earlier sessions, before its New chat,
// have its meta too: the record says which is the chat's now.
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
	return c.write(all)
}

func (c *Chats) write(all map[string]Chat) error {
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(c.path, data, 0o600)
}

// take forgets the chat, and returns the record it had.
func (c *Chats) take(meta string) (Chat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	record, ok := all[meta]
	if err != nil || !ok {
		return Chat{}, err
	}
	delete(all, meta)
	return record, c.write(all)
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

// DeleteChat deletes a chat's sessions, the earlier ones its New chat left
// included, and its record; nothing for a chat that has none. The record
// goes first: a page showing the chat hears at once that its session was
// deleted, and starts another unless the record is gone. It is put back
// when a session can't be deleted, so that can still be found.
func (e *Engine) DeleteChat(ctx context.Context, chats *Chats, meta string) error {
	recorded, err := chats.Get(meta)
	if err != nil {
		return err
	}
	if e == nil || e.core == nil {
		if recorded == "" {
			return nil
		}
		return errNotRunning
	}
	record, err := chats.take(meta)
	if err != nil {
		return err
	}
	var failed error
	for _, s := range e.core.Sessions(uncli.SessionFilter{}) {
		// One made before UNCLI kept a session's meta is known by the record.
		if s.Meta == meta || s.ID == record.Session {
			failed = errors.Join(failed, e.core.DeleteSession(ctx, s.ID))
		}
	}
	if failed != nil && record.Session != "" {
		failed = errors.Join(failed, chats.Set(meta, record))
	}
	return failed
}
