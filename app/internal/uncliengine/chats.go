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
// session). UNCLI keeps a session's meta only while it runs, so BRUV keeps
// its own record, on the computer whose UNCLI has the sessions.
type Chats struct {
	path string
	mu   sync.Mutex
}

// OpenChats is the record kept at path (made on the first change).
func OpenChats(path string) *Chats { return &Chats{path: path} }

// Get returns the chat's session; "" when it has none yet.
func (c *Chats) Get(meta string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	return all[meta], err
}

// Set records session as the chat's; "" forgets it.
func (c *Chats) Set(meta, session string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	all, err := c.read()
	if err != nil {
		return err
	}
	if session == "" {
		delete(all, meta)
	} else {
		all[meta] = session
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(c.path, data, 0o600)
}

func (c *Chats) read() (map[string]string, error) {
	all := map[string]string{}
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
