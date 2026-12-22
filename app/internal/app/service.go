// Package app is BRUV's service layer: everything a UI can ask for. Its
// API types are the contract; their exported methods are what the
// transports offer and what the TypeScript client is generated from
// (internal/contract), so nothing else may be exported on them.
package app

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/events"
	"github.com/harvey-withington/bruv/app/internal/importer"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/mcpclient"
	"github.com/harvey-withington/bruv/app/internal/notify"
	"github.com/harvey-withington/bruv/app/internal/push"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// Version is stamped by the build (-ldflags -X); "dev" otherwise.
var Version = "dev"

// BuildDate and CommitDate are stamped the same way (RFC 3339): when the
// binary was built, and when the commit it was built from was made. Empty
// in a build that wasn't stamped.
var (
	BuildDate  string
	CommitDate string
)

// Service owns the app's state. The API types are views onto it.
type Service struct {
	build    BuildInfo
	registry *registry
	urls     *urlSigner // signs attachment URLs
	access   *access    // who may connect: paired devices and pairing
	data     datadir.Dir

	// trelloClient is what Trello is asked with during an import; nil
	// means the importer's own. Tests set one that answers for Trello.
	trelloClient importer.Doer

	// llm is the AI setup: accounts, models, routing (server_api_llm.go).
	llm *llm.Service
	// secrets is where API keys and MCP servers' secrets are kept.
	secrets llm.SecretStore
	// mcpApprovals is which MCP servers this machine lets run.
	mcpApprovals *mcpclient.Approvals

	settings      *settings.Store
	notifications *notify.Store
	notifier      *notify.Dispatcher
	// push sends notifications on to the browsers subscribed to them;
	// pushSend is its Send, unless a test has set another. pushing is
	// the sends under way, which Close waits for.
	push     *push.Push
	pushSend func(ctx context.Context, m push.Message) (int, error)
	pushing  sync.WaitGroup
	// clock is what the due-date scanners and notifications tell the
	// time by: time.Now, unless a test has set another (see setClock).
	clock atomic.Pointer[func() time.Time]

	// updates is what BRUV knows about newer releases (updates.go).
	updates updates
	// listen is where the HTTP server listens, once the host says
	// (SetListenAddress).
	listen atomic.Pointer[string]
	// uncli is the UNCLI this machine runs, once the host gives it
	// (UseUncli, uncli.go).
	uncli atomic.Pointer[uncliHost]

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
	// SystemNotify shows a notification through the OS of the machine the
	// service runs on. Nil when the host has no way to; the "system"
	// channel then delivers nowhere.
	SystemNotify func(title, body string) error
	// Updater installs a newer release on this computer; nil where there
	// is none, and updates are then only reported.
	Updater Updater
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
	// An assistant may sign in for a vault this server has and opens.
	access, err := openAccess(opts.Data, func(id string) (string, bool) {
		info, ok := reg.get(id)
		return info.Name, ok && !info.Disabled
	})
	if err != nil {
		return nil, err
	}
	prefs, err := settings.Open(opts.Data)
	if err != nil {
		return nil, err
	}
	history, err := opts.Data.Server("notifications.json")
	if err != nil {
		return nil, err
	}
	secrets := newSecretStore()
	models, err := llm.Open(llm.ServiceOptions{Data: opts.Data, Secrets: secrets})
	if err != nil {
		return nil, err
	}
	approvals, err := opts.Data.Server("mcp_approvals.json")
	if err != nil {
		return nil, err
	}
	pushes, err := push.Open(opts.Data)
	if err != nil {
		return nil, err
	}
	s := &Service{
		build:         buildInfo(opts.Desktop),
		registry:      reg,
		urls:          urls,
		access:        access,
		data:          opts.Data,
		llm:           models,
		secrets:       secrets,
		mcpApprovals:  mcpclient.OpenApprovals(approvals),
		settings:      prefs,
		push:          pushes,
		pushSend:      pushes.Send,
		notifications: notify.OpenStore(history),
		vaults:        map[string]*vault{},
	}
	s.initUpdates(opts.Updater)
	s.notifier = notify.NewDispatcher(notify.Options{
		Store:  s.notifications,
		Config: s.settings.NotifyConfig,
		Arrived: func(n notify.Notification, unread int) {
			s.broadcast(ServerTopicNotificationCreated, NotificationCreated{Notification: n, Unread: unread})
			s.pushNotification(n)
		},
		System: opts.SystemNotify,
		Now:    s.now,
	})
	return s, nil
}

// now is the time by the service's clock.
func (s *Service) now() time.Time {
	if clock := s.clock.Load(); clock != nil {
		return (*clock)()
	}
	return time.Now()
}

// setClock replaces the service's clock, for tests that move time.
func (s *Service) setClock(clock func() time.Time) { s.clock.Store(&clock) }

// Close releases every open vault.
func (s *Service) Close() {
	s.closeUpdates()
	s.access.hub.Close()
	s.mu.Lock()
	for id, v := range s.vaults {
		s.closeVault(id, v)
	}
	s.mu.Unlock()
	// Last: a vault's scanner may still have been raising notifications.
	s.notifier.Close()
	s.pushing.Wait()
}

// closeVault shuts an open vault. The caller holds mu.
func (s *Service) closeVault(id string, v *vault) {
	v.close()
	delete(s.vaults, id)
}

// broadcast publishes on the server's feed: what concerns the machine
// rather than one vault (notifications, settings).
func (s *Service) broadcast(topic string, payload any) {
	s.access.hub.Publish(topic, payload)
}

// user is who is using this BRUV. A profile that can't be read leaves
// the name empty; it must not stop what the name is wanted for.
func (s *Service) user() person {
	profile, err := s.settings.Profile()
	if err != nil {
		slog.Warn("couldn't read the profile", "err", err)
	}
	return person{id: s.settings.DeviceID(), name: strings.TrimSpace(profile.DisplayName)}
}

// firstCategory is the name the preferences give the category a new
// project starts with. Preferences that can't be read leave it empty,
// and the vault falls back to its own.
func (s *Service) firstCategory() string {
	prefs, err := s.settings.Preferences()
	if err != nil {
		slog.Warn("couldn't read the preferences", "err", err)
		return ""
	}
	return prefs.DefaultCategoryName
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
	v.who = s.user
	v.firstCategory = s.firstCategory
	v.trello = s.trelloAccess
	v.chat = newChatHost(s, v)
	v.capture.notify = s.notifier.Send
	s.vaults[id] = v
	s.watchDueDates(v)
	s.watchMCP(v)
	s.watchAgents(v)
	s.relist(entry, v.repo.Manifest)
	return v, nil
}

// OpenVaults opens every vault that is turned on, so what a vault does
// by the clock (its agents, its due dates) happens whether or not anyone
// has looked at it since the server started. A vault that won't open is
// left for whoever next asks for it to be told why.
func (s *Service) OpenVaults() {
	for _, entry := range s.registry.list() {
		if entry.Disabled {
			continue
		}
		if _, err := s.vault(entry.ID); err != nil {
			slog.Warn("couldn't open a vault at start", "vault", entry.ID, "err", err)
		}
	}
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
		s.closeVault(id, v)
	}
}
