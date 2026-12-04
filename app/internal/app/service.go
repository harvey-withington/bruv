// Package app is BRUV's service layer: everything a UI can ask for. Its
// API types are the contract; their exported methods are what the
// transports offer and what the TypeScript client is generated from
// (internal/contract), so nothing else may be exported on them.
package app

import (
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
	return &Service{
		build:    BuildInfo{Version: Version, Desktop: opts.Desktop},
		registry: reg,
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
	return &RepoAPI{v: v, repos: s.registry}, nil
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
	return v, nil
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
