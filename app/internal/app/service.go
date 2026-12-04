// Package app is BRUV's service layer: everything a UI can ask for. Its
// API types are the contract; their exported methods are what the
// transports offer and what the TypeScript client is generated from
// (internal/contract), so nothing else may be exported on them.
package app

import (
	"log/slog"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

// Version is stamped by the build (-ldflags -X); "dev" otherwise.
var Version = "dev"

// Service owns the app's state. The API types are views onto it.
type Service struct {
	build    BuildInfo
	registry *registry
	urls     *urlSigner // signs attachment URLs

	mu     sync.Mutex // guards vaults, and serialises opening one
	vaults map[string]*vault
}

// Options are what a host (the desktop bridge, the headless server) knows
// about itself.
type Options struct {
	// Desktop is true when the service runs inside the desktop app.
	Desktop bool
	// Data is where BRUV keeps what isn't in a vault.
	Data datadir.Dir
}

// New starts the service.
func New(opts Options) (*Service, error) {
	reg, err := loadRegistry(opts.Data)
	if err != nil {
		return nil, err
	}
	urls, err := loadURLSigner(opts.Data)
	if err != nil {
		return nil, err
	}
	return &Service{
		build:    BuildInfo{Version: Version, Desktop: opts.Desktop},
		registry: reg,
		urls:     urls,
		vaults:   map[string]*vault{},
	}, nil
}

// Close releases every open vault.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, v := range s.vaults {
		v.close()
		delete(s.vaults, id)
	}
}

// Server is the per-machine API.
func (s *Service) Server() *ServerAPI { return &ServerAPI{svc: s} }

// Repo is the API of one vault, opening it on first use.
func (s *Service) Repo(id string) (*RepoAPI, error) {
	v, err := s.vault(id)
	if err != nil {
		return nil, err
	}
	return &RepoAPI{v: v, repos: s.registry, urls: s.urls}, nil
}

// Events is the feed of what changes in one vault.
func (s *Service) Events(id string) (*events.Hub, error) {
	v, err := s.vault(id)
	if err != nil {
		return nil, err
	}
	return v.hub, nil
}

// vault returns the open vault with this id, opening it if need be.
func (s *Service) vault(id string) (*vault, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.vaults[id]; ok {
		return v, nil
	}
	entry, ok := s.registry.get(id)
	if !ok {
		return nil, core.Errorf(core.ErrNotFound, "no vault with id %q", id)
	}
	if entry.Disabled {
		return nil, core.Errorf(core.ErrUnavailable, "the vault %q is turned off", entry.Name)
	}
	v, err := openVault(entry.Path)
	if err != nil {
		return nil, err
	}
	s.vaults[id] = v
	s.relist(entry, v.repo.Manifest)
	return v, nil
}

// relist brings the list's copy of a vault's name and description in
// line with the vault's own, which a sync or another machine may have
// changed since it was last read. The vault is what counts, so a list
// that can't be saved is no reason to refuse to open it.
func (s *Service) relist(entry RepoInfo, manifest *core.Manifest) {
	if manifest == nil || (entry.Name == manifest.Name && entry.Description == manifest.Description) {
		return
	}
	entry.Name, entry.Description = manifest.Name, manifest.Description
	if err := s.registry.replace(entry); err != nil {
		slog.Warn("couldn't update the vault list from the vault", "vault", entry.ID, "err", err)
	}
}

// release closes the vault with this id if it is open.
func (s *Service) release(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.vaults[id]; ok {
		v.close()
		delete(s.vaults, id)
	}
}
