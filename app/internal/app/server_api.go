package app

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// ServerAPI is what a client can ask of the machine BRUV runs on, before
// and apart from any vault.
type ServerAPI struct {
	svc *Service
}

// BuildInfo says which BRUV answered.
type BuildInfo struct {
	Version string `json:"version"`
	// Desktop is true for the desktop app's own server, false for a
	// headless BRUV Server.
	Desktop bool `json:"desktop"`
	// BuildDate is when the binary was built and CommitDate when the
	// commit it was built from was made (RFC 3339); empty in a build
	// that wasn't stamped. A client compares CommitDate with its own to
	// notice a server older than it is.
	BuildDate  string `json:"build_date,omitempty"`
	CommitDate string `json:"commit_date,omitempty"`
}

// RepoDraft is a vault to add: a folder, and the name for a new vault
// created there.
type RepoDraft struct {
	Path string `json:"path"`
	// Name names the vault when the folder doesn't hold one yet. A folder
	// that already holds a vault keeps its own name.
	Name string `json:"name"`
	// Description describes a new vault, likewise; it may be empty.
	Description string `json:"description,omitempty"`
}

// RepoEdit changes a vault's name or description, which are the vault's
// own, or whether this machine opens it. Nil fields are left alone.
type RepoEdit struct {
	Name *string `json:"name,omitempty"`
	// Description may be set to "" to clear it.
	Description *string `json:"description,omitempty"`
	Disabled    *bool   `json:"disabled,omitempty"`
}

// GetBuildInfo reports the version of the BRUV that answered.
func (a *ServerAPI) GetBuildInfo() BuildInfo {
	return a.svc.build
}

// ListRepos lists the vaults this machine knows, in the order shown.
func (a *ServerAPI) ListRepos() []RepoInfo {
	return a.svc.registry.list()
}

// CreateRepo adds a vault: the one already in the folder, or a new one
// created there.
func (a *ServerAPI) CreateRepo(draft RepoDraft) (RepoInfo, error) {
	if strings.TrimSpace(draft.Path) == "" {
		return RepoInfo{}, core.Errorf(core.ErrInvalid, "a vault needs a folder")
	}
	root, err := filepath.Abs(draft.Path)
	if err != nil {
		return RepoInfo{}, core.Errorf(core.ErrInvalid, "%q is not a usable folder", draft.Path)
	}
	manifest, err := repo.InspectAt(root)
	if err != nil {
		return RepoInfo{}, err
	}
	if manifest == nil || manifest.ID == "" {
		opened, err := openOrInit(root, manifest != nil, strings.TrimSpace(draft.Name), cleanDescription(draft.Description))
		if err != nil {
			return RepoInfo{}, err
		}
		manifest = opened.Manifest
	}

	info := RepoInfo{ID: manifest.ID, Name: manifest.Name, Description: manifest.Description, Path: root}
	err = a.svc.registry.change(func(repos []RepoInfo) ([]RepoInfo, error) {
		for _, existing := range repos {
			if existing.ID == info.ID {
				return nil, core.Errorf(core.ErrConflict, "that vault is already here, as %q", existing.Name)
			}
		}
		return append(repos, info), nil
	})
	return info, err
}

// openOrInit opens the vault at root (giving its manifest an id if it had
// none) or creates one with the name and description given.
func openOrInit(root string, exists bool, name, description string) (*repo.Repository, error) {
	if exists {
		return repo.Open(root)
	}
	if name == "" {
		return nil, core.Errorf(core.ErrInvalid, "a new vault needs a name")
	}
	created, err := repo.InitAt(root, name)
	if err != nil || description == "" {
		return created, err
	}
	return created, created.UpdateManifestDescription(description)
}

// cleanDescription is a vault description as it is stored.
func cleanDescription(text string) string {
	return strings.TrimSpace(repo.SanitizeText(text))
}

// UpdateRepo renames a vault, changes its description, or turns it on or
// off. The name and description are the vault's own, so they travel with
// the folder; on or off is this machine's choice.
func (a *ServerAPI) UpdateRepo(id string, edit RepoEdit) (RepoInfo, error) {
	current, ok := a.svc.registry.get(id)
	if !ok {
		return RepoInfo{}, core.Errorf(core.ErrNotFound, "no vault with id %q", id)
	}
	var name, description *string
	if edit.Name != nil {
		trimmed := strings.TrimSpace(*edit.Name)
		if trimmed == "" {
			return RepoInfo{}, core.Errorf(core.ErrInvalid, "a vault needs a name")
		}
		if trimmed != current.Name {
			name = &trimmed
		}
	}
	if edit.Description != nil {
		if cleaned := cleanDescription(*edit.Description); cleaned != current.Description {
			description = &cleaned
		}
	}
	if name != nil || description != nil {
		manifest, err := repo.RewriteManifest(current.Path, name, description)
		if err != nil {
			return RepoInfo{}, err
		}
		current.Name, current.Description = manifest.Name, manifest.Description
	}
	if edit.Disabled != nil {
		current.Disabled = *edit.Disabled
	}
	if err := a.svc.registry.replace(current); err != nil {
		return RepoInfo{}, err
	}
	if current.Disabled {
		a.svc.release(id)
	}
	return current, nil
}

// DeleteRepo forgets a vault. Its folder and everything in it stay.
func (a *ServerAPI) DeleteRepo(id string) error {
	err := a.svc.registry.change(func(repos []RepoInfo) ([]RepoInfo, error) {
		i := slices.IndexFunc(repos, func(e RepoInfo) bool { return e.ID == id })
		if i < 0 {
			return nil, core.Errorf(core.ErrNotFound, "no vault with id %q", id)
		}
		return slices.Delete(repos, i, i+1), nil
	})
	if err != nil {
		return err
	}
	a.svc.release(id)
	return nil
}

// ReorderRepos sets the order the vaults are listed in.
func (a *ServerAPI) ReorderRepos(ids []string) error {
	return a.svc.registry.change(func(repos []RepoInfo) ([]RepoInfo, error) {
		return reordered(repos, ids, func(e RepoInfo) string { return e.ID })
	})
}

// reordered puts items in the order of ids, which must name each exactly
// once.
func reordered[T any](items []T, ids []string, idOf func(T) string) ([]T, error) {
	if len(ids) != len(items) {
		return nil, core.Errorf(core.ErrInvalid, "the new order names %d items; there are %d", len(ids), len(items))
	}
	byID := make(map[string]T, len(items))
	for _, item := range items {
		byID[idOf(item)] = item
	}
	out := make([]T, 0, len(items))
	for _, id := range ids {
		item, ok := byID[id]
		if !ok {
			return nil, core.Errorf(core.ErrInvalid, "the new order names %q, which isn't there (or names it twice)", id)
		}
		delete(byID, id)
		out = append(out, item)
	}
	return out, nil
}
