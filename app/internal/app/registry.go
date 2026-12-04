package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// RepoInfo is one vault this machine knows: where it is, and what it is
// called here.
type RepoInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Description is the vault's own note on what it is for. Like the
	// name it lives in the vault and travels with the folder; this is the
	// copy last read from it.
	Description string `json:"description,omitempty"`
	Path        string `json:"path"`
	// Disabled vaults stay listed but are not opened.
	Disabled bool `json:"disabled,omitempty"`
}

// registryFile is repos.json: the list of vaults, in the order shown.
type registryFile struct {
	Repos []RepoInfo `json:"repos"`
}

// registry is the list of vaults this machine knows, kept in the data
// folder's server zone.
type registry struct {
	mu    sync.Mutex
	path  string
	repos []RepoInfo
}

func loadRegistry(data datadir.Dir) (*registry, error) {
	path, err := data.Server("repos.json")
	if err != nil {
		return nil, err
	}
	reg := &registry{path: path}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return reg, nil
	}
	if err != nil {
		return nil, err
	}
	var file registryFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	reg.repos = file.Repos
	return reg, nil
}

func (r *registry) list() []RepoInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.repos)
}

func (r *registry) get(id string) (RepoInfo, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.repos, func(e RepoInfo) bool { return e.ID == id })
	if i < 0 {
		return RepoInfo{}, false
	}
	return r.repos[i], true
}

// replace swaps the entry with info's id for info and saves the list.
func (r *registry) replace(info RepoInfo) error {
	return r.change(func(repos []RepoInfo) ([]RepoInfo, error) {
		i := slices.IndexFunc(repos, func(e RepoInfo) bool { return e.ID == info.ID })
		if i < 0 {
			return nil, core.Errorf(core.ErrNotFound, "no vault with id %q", info.ID)
		}
		repos[i] = info
		return repos, nil
	})
}

// change applies fn to the list and saves it; fn's error aborts the change.
func (r *registry) change(fn func(repos []RepoInfo) ([]RepoInfo, error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	next, err := fn(slices.Clone(r.repos))
	if err != nil {
		return err
	}
	if next == nil {
		next = []RepoInfo{}
	}
	raw, err := json.MarshalIndent(registryFile{Repos: next}, "", "  ")
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(r.path, raw, 0o600); err != nil {
		return err
	}
	r.repos = next
	return nil
}
