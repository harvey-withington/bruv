package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/settings"
	"github.com/harvey-withington/bruv/app/internal/update"
)

// Updates (decision 0007). A release build looks for a newer release
// shortly after it starts and every few hours after. What it does about
// one is a preference: install it by itself once BRUV is idle (no agent
// running, no chat answering, nobody using it for a while), only say it's
// there, or not look at all. Installing is the updater's (internal/update):
// BRUV starts it and follows what it says. Every device on the server
// sees the status, and any may start the install. Development builds
// never look.

// ServerTopicUpdateStatus: what BRUV knows about updates changed.
const ServerTopicUpdateStatus = "update.status"

// The states UpdateStatus.State takes.
const (
	UpdateIdle        = "idle"
	UpdateChecking    = "checking"
	UpdateDownloading = "downloading"
	UpdateInstalling  = "installing" // BRUV quits and comes back in a moment
	UpdateFailed      = "error"
)

// Why this computer can't install an update itself, as
// UpdateStatus.Blocked gives it.
const (
	// UpdateBlockedUnsupported: not Windows, or a server with no updater.
	UpdateBlockedUnsupported = "unsupported"
	// UpdateBlockedNoTask: the installer's updater task isn't there.
	UpdateBlockedNoTask = "no_task"
)

// UpdateStatus is what BRUV knows about updates.
type UpdateStatus struct {
	// Current is this build's version.
	Current string `json:"current"`
	// Dev is a development build, which never looks for updates.
	Dev   bool   `json:"dev"`
	State string `json:"state"`
	// Latest is the newest release found.
	Latest *update.Release `json:"latest,omitempty"`
	// Available is that Latest is newer than this build.
	Available bool `json:"available"`
	// Auto is that BRUV installs it by itself once idle.
	Auto    bool   `json:"auto"`
	Percent int    `json:"percent"`
	Error   string `json:"error,omitempty"`
	// CheckedAt is when it last looked (RFC 3339).
	CheckedAt string `json:"checked_at,omitempty"`
	// Blocked is why this computer can't install it (UpdateBlocked…): the
	// release's page is offered instead.
	Blocked string `json:"blocked,omitempty"`
}

// Updater is how this computer installs a release (update.System).
type Updater interface {
	// Ready is nil when it can, else why not.
	Ready() error
	// Start starts the install; it returns once it has started.
	Start() error
	// Progress is what the install last said.
	Progress() (update.Progress, bool)
	// Setup is the installer, in a release, that updates this install.
	Setup() string
}

const (
	updateFirstCheck = 30 * time.Second
	updateEvery      = 6 * time.Hour
	updateTick       = 30 * time.Second
	// updateIdleFor is how long nobody must have used BRUV before it
	// installs an update by itself.
	updateIdleFor = 10 * time.Minute
	// updateTimeout is how long the updater may take before BRUV says it
	// failed.
	updateTimeout = 30 * time.Minute
)

type updates struct {
	mu      sync.Mutex
	status  UpdateStatus
	updater Updater // nil: none
	// Where releases are listed and how; tests replace them.
	url  string
	http *http.Client
	// poll is how often an install under way is looked at.
	poll time.Duration
	// active is when BRUV was last used (Unix ms).
	active atomic.Int64

	life context.Context
	stop context.CancelFunc
	wg   sync.WaitGroup
}

func (s *Service) initUpdates(updater Updater) {
	u := &s.updates
	u.updater = updater
	u.url = update.ReleasesURL
	u.http = &http.Client{Timeout: time.Minute}
	u.poll = 2 * time.Second
	u.status = UpdateStatus{Current: s.build.Version, Dev: !update.Valid(s.build.Version), State: UpdateIdle}
	u.active.Store(s.now().UnixMilli())
	u.life, u.stop = context.WithCancel(context.Background())
}

// closeUpdates stops looking and following.
func (s *Service) closeUpdates() {
	s.updates.stop()
	s.updates.wg.Wait()
}

// NoteActivity says someone is using BRUV: an update waits until nobody
// has for a while. The transport calls it at each request.
func (s *Service) NoteActivity() { s.updates.active.Store(s.now().UnixMilli()) }

// ProgramUpdater is the updater for the program running now; nil when
// it can't be found.
func ProgramUpdater() Updater {
	u, err := update.ThisProgram()
	if err != nil {
		slog.Warn("couldn't find this program, so it can't update itself", "err", err)
		return nil
	}
	return u
}

// updateStatus is the status now.
func (s *Service) updateStatus() UpdateStatus {
	s.updates.mu.Lock()
	st := s.updates.status
	s.updates.mu.Unlock()
	st.Auto = s.updateMode() == settings.UpdatesAuto
	return st
}

// setUpdate changes the status and tells every device.
func (s *Service) setUpdate(change func(*UpdateStatus)) UpdateStatus {
	s.updates.mu.Lock()
	change(&s.updates.status)
	s.updates.mu.Unlock()
	st := s.updateStatus()
	s.broadcast(ServerTopicUpdateStatus, st)
	return st
}

// updateMode is the preference; auto when it can't be read.
func (s *Service) updateMode() string {
	prefs, err := s.settings.Preferences()
	if err != nil {
		return settings.UpdatesAuto
	}
	return prefs.Updates
}

// updateSetup is the installer this install updates from: the desktop
// app's where there is no updater to say.
func (s *Service) updateSetup() string {
	if s.updates.updater == nil {
		return update.DesktopSetup
	}
	return s.updates.updater.Setup()
}

// updateBlocked is why this computer can't install an update, or "".
func (s *Service) updateBlocked() string {
	if s.updates.updater == nil {
		return UpdateBlockedUnsupported
	}
	switch err := s.updates.updater.Ready(); {
	case err == nil:
		return ""
	case errors.Is(err, update.ErrNoTask):
		return UpdateBlockedNoTask
	default:
		return UpdateBlockedUnsupported
	}
}

var errDevBuild = core.Errorf(core.ErrUnavailable, "this is a development build: it isn't updated from releases")

// checkForUpdates looks for a newer release now.
func (s *Service) checkForUpdates(ctx context.Context) (UpdateStatus, error) {
	cur := s.updateStatus()
	switch cur.State {
	case UpdateChecking, UpdateDownloading, UpdateInstalling:
		return cur, nil
	}
	if cur.Dev {
		return cur, errDevBuild
	}
	s.setUpdate(func(u *UpdateStatus) { u.State, u.Error = UpdateChecking, "" })
	rel, err := update.Latest(ctx, s.updates.http, s.updates.url, s.updateSetup())
	checked := s.now().UTC().Format(time.RFC3339)
	if err != nil {
		st := s.setUpdate(func(u *UpdateStatus) { u.State, u.Error, u.CheckedAt = UpdateFailed, err.Error(), checked })
		return st, core.Errorf(core.ErrUnavailable, "%v", err)
	}
	available := update.Compare(rel.Version, cur.Current) > 0
	blocked := ""
	if available {
		blocked = s.updateBlocked()
	}
	return s.setUpdate(func(u *UpdateStatus) {
		u.State, u.CheckedAt, u.Latest = UpdateIdle, checked, &rel
		u.Available, u.Blocked = available, blocked
	}), nil
}

// installUpdate starts the updater, and follows it until it is done or
// BRUV is ended to be replaced.
func (s *Service) installUpdate() (UpdateStatus, error) {
	cur := s.updateStatus()
	switch {
	case cur.State == UpdateDownloading || cur.State == UpdateInstalling:
		return cur, nil
	case cur.Dev:
		return cur, errDevBuild
	case !cur.Available:
		return cur, core.Errorf(core.ErrInvalid, "there's no newer release to install")
	}
	// Looked at again: what was fine at the last check may not be now.
	if why := s.updateBlocked(); why != "" {
		st := s.setUpdate(func(u *UpdateStatus) { u.Blocked = why })
		return st, core.Errorf(core.ErrUnavailable, "this computer can't install updates itself: download the release instead")
	}
	started := s.now()
	if err := s.updates.updater.Start(); err != nil {
		st := s.setUpdate(func(u *UpdateStatus) { u.State, u.Error, u.Percent = UpdateFailed, err.Error(), 0 })
		return st, core.Errorf(core.ErrUnavailable, "%v", err)
	}
	st := s.setUpdate(func(u *UpdateStatus) { u.State, u.Error, u.Percent = UpdateDownloading, "", 0 })
	s.updates.wg.Add(1)
	go func() {
		defer s.updates.wg.Done()
		s.followUpdate(started)
	}()
	return st, nil
}

// followUpdate reads what the updater says until it is done. Usually BRUV
// is ended first, by the installer.
func (s *Service) followUpdate(started time.Time) {
	// The updater's clock is the same one, but what it wrote before this
	// install started is an earlier install's.
	since := started.Add(-5 * time.Second).UTC().Format(time.RFC3339)
	deadline := started.Add(updateTimeout)
	tick := time.NewTicker(s.updates.poll)
	defer tick.Stop()
	for {
		select {
		case <-s.updates.life.Done():
			return
		case <-tick.C:
		}
		if s.now().After(deadline) {
			s.setUpdate(func(u *UpdateStatus) {
				u.State, u.Error, u.Percent = UpdateFailed, "the updater didn't finish within 30 minutes", 0
			})
			return
		}
		p, ok := s.updates.updater.Progress()
		if !ok || p.At < since {
			continue
		}
		switch p.State {
		case update.ProgressChecking, update.ProgressDownloading:
			s.setUpdate(func(u *UpdateStatus) { u.State, u.Percent = UpdateDownloading, p.Percent })
		case update.ProgressInstalling:
			s.setUpdate(func(u *UpdateStatus) { u.State, u.Percent = UpdateInstalling, 0 })
		case update.ProgressFailed:
			s.setUpdate(func(u *UpdateStatus) { u.State, u.Error, u.Percent = UpdateFailed, p.Error, 0 })
			return
		default: // done or current: whatever was installed, this build is no longer behind it
			s.setUpdate(func(u *UpdateStatus) { u.State, u.Available, u.Percent = UpdateIdle, false, 0 })
			return
		}
	}
}

// idle is whether nobody is using BRUV: nobody has for a while, no agent
// is running and no chat is answering or waiting for one, its own or a
// CLI's.
func (s *Service) idle() bool {
	if s.now().Sub(time.UnixMilli(s.updates.active.Load())) < updateIdleFor {
		return false
	}
	if h := s.uncliHost(); h != nil && h.engine.Busy() {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.vaults {
		if v.agents != nil && v.agents.sched.Claimed() > 0 {
			return false
		}
		if v.chat.busy() {
			return false
		}
	}
	return true
}

// WatchUpdates looks for updates shortly after start and every few hours
// after, and installs one by itself once BRUV is idle, as the
// preferences say. Close stops it.
func (s *Service) WatchUpdates() {
	if s.updateStatus().Dev {
		return
	}
	s.updates.wg.Add(1)
	go func() {
		defer s.updates.wg.Done()
		next := s.now().Add(updateFirstCheck)
		tick := time.NewTicker(updateTick)
		defer tick.Stop()
		for {
			select {
			case <-s.updates.life.Done():
				return
			case <-tick.C:
			}
			next = s.updateTick(next)
		}
	}()
}

// updateTick does what is due: a check at next, and an install once
// idle. It returns when the next check is due.
func (s *Service) updateTick(next time.Time) time.Time {
	mode := s.updateMode()
	if mode == settings.UpdatesOff {
		return next
	}
	if now := s.now(); !now.Before(next) {
		ctx, cancel := context.WithTimeout(s.updates.life, time.Minute)
		if _, err := s.checkForUpdates(ctx); err != nil {
			slog.Warn("couldn't check for updates", "err", err)
		}
		cancel()
		next = now.Add(updateEvery)
	}
	st := s.updateStatus()
	if mode == settings.UpdatesAuto && st.Available && st.Blocked == "" && st.State == UpdateIdle && s.idle() {
		slog.Info("installing an update while BRUV is idle", "version", st.Latest.Version)
		if _, err := s.installUpdate(); err != nil {
			slog.Warn("couldn't install the update", "err", err)
		}
	}
	return next
}

// GetUpdateStatus returns what BRUV knows about updates: this build, the
// newest release, and how installing it is going.
func (a *ServerAPI) GetUpdateStatus() (UpdateStatus, error) {
	return a.svc.updateStatus(), nil
}

// ApplyUpdateCheck looks for a newer release now.
func (a *ServerAPI) ApplyUpdateCheck() (UpdateStatus, error) {
	ctx, cancel := context.WithTimeout(a.svc.updates.life, time.Minute)
	defer cancel()
	return a.svc.checkForUpdates(ctx)
}

// ApplyUpdateInstall installs the newer release now: BRUV quits, and
// comes back on it in a minute or so.
func (a *ServerAPI) ApplyUpdateInstall() (UpdateStatus, error) {
	return a.svc.installUpdate()
}
