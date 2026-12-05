// Package checkout is this device's own copies of workspaces whose files
// are on another machine: cloned from the server that publishes them,
// then kept in step with it (get, send, merge).
//
// Everything here runs on the device that holds the copy. The server's
// part is only to speak git (internal/remote); every byte travels by
// git's own transport. Nothing is written to a vault: which folder holds
// this device's copy is the device's own business
// (clientdata/workspace-checkouts.json, in the shape BRUV 1.0 used).
package checkout

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

const fileName = "workspace-checkouts.json"

// defaultFolder is where copies go, under the user's home, until they
// choose somewhere else.
const defaultFolder = "bruv-workspaces"

// Source is a published workspace and how this device reaches it.
type Source struct {
	// ConnectionID is the saved server it is on. The same workspace
	// reached through two servers is two copies.
	ConnectionID string
	RepoID       string
	WorkspaceID  string
	// URL is the server's address; Token is this device's token there.
	URL   string
	Token string
}

func (s Source) key() string {
	return s.ConnectionID + "|" + s.RepoID + "|" + s.WorkspaceID
}

// record is one copy on this device.
type record struct {
	WorkspaceID    string    `json:"workspace_id"`
	ConnectionID   string    `json:"connection_id"`
	RepoID         string    `json:"repo_id"`
	LocalPath      string    `json:"local_path"`
	Branch         string    `json:"branch,omitempty"`
	MaterializedAt time.Time `json:"materialized_at"`
}

// stored is the file.
type stored struct {
	// Root is the folder new copies are made in; "" is the default.
	Root      string            `json:"root,omitempty"`
	Checkouts map[string]record `json:"checkouts"`
}

// store is the file of this device's copies.
type store struct {
	mu   sync.Mutex
	path string
	now  func() time.Time
	// home finds the user's home folder; a seam for tests.
	home func() (string, error)
}

func openStore(data datadir.Dir) (*store, error) {
	path, err := data.Client(fileName)
	if err != nil {
		return nil, err
	}
	return &store{path: path, now: time.Now, home: os.UserHomeDir}, nil
}

func (s *store) read() (stored, error) {
	file := stored{Checkouts: map[string]record{}}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return stored{}, core.Errorf(core.ErrInternal, "the list of this device's copies (%s) can't be read: %v", s.path, err)
	}
	if file.Checkouts == nil {
		file.Checkouts = map[string]record{}
	}
	return file, nil
}

// change reads the file, lets edit change it, and writes it back.
func (s *store) change(edit func(*stored)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return err
	}
	edit(&file)
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(s.path, raw, 0o644)
}

// get returns this device's copy of a workspace. A copy whose folder has
// been moved or deleted counts as none: what the user wants next is a
// copy, not an error about a path they tidied away.
func (s *store) get(src Source) (record, bool) {
	s.mu.Lock()
	file, err := s.read()
	s.mu.Unlock()
	if err != nil {
		return record{}, false
	}
	rec, ok := file.Checkouts[src.key()]
	if !ok {
		return record{}, false
	}
	if info, err := os.Stat(rec.LocalPath); err != nil || !info.IsDir() {
		return record{}, false
	}
	return rec, true
}

func (s *store) save(src Source, path, branch string) error {
	return s.change(func(file *stored) {
		file.Checkouts[src.key()] = record{
			WorkspaceID: src.WorkspaceID, ConnectionID: src.ConnectionID, RepoID: src.RepoID,
			LocalPath: path, Branch: branch, MaterializedAt: s.now().UTC(),
		}
	})
}

// forget drops the record. The files are never touched.
func (s *store) forget(src Source) error {
	return s.change(func(file *stored) { delete(file.Checkouts, src.key()) })
}

// root is the folder new copies are made in: the one last chosen, else
// one predictable folder under the user's home.
func (s *store) root() (string, error) {
	s.mu.Lock()
	file, err := s.read()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	if file.Root != "" {
		return file.Root, nil
	}
	home, err := s.home()
	if err != nil {
		return "", core.Errorf(core.ErrUnavailable, "this computer has no home folder to keep copies in: choose a folder")
	}
	return filepath.Join(home, defaultFolder), nil
}

// setRoot changes where copies are made from now on. Copies that exist
// stay where they are.
func (s *store) setRoot(root string) error {
	return s.change(func(file *stored) { file.Root = root })
}
