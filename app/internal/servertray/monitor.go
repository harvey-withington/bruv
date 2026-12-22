package servertray

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/device"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/logging"
	"github.com/harvey-withington/bruv/app/internal/pairwin"
)

// serviceEvery is how often the service manager is asked where the
// service is: it tells nobody, and a few seconds is soon enough for a
// tray.
const serviceEvery = 3 * time.Second

// callTimeout bounds one call to the server.
const callTimeout = 15 * time.Second

// server is what the tray asks of the running server; console.Client is
// it.
type server interface {
	URL() string
	Version(ctx context.Context) (console.ServerVersion, error)
	GetPreferencesAddress(ctx context.Context) (string, error)
	ListPairingRequests(ctx context.Context) ([]devices.PairingRequest, error)
	ApplyPairingRequest(ctx context.Context, id string) (devices.Device, error)
	DeletePairingRequest(ctx context.Context, id string) error
	Watch(ctx context.Context, topics ...string) <-chan struct{}
}

// consoleServer is the console's client as the tray uses it.
type consoleServer struct{ *console.Client }

func (c consoleServer) GetPreferencesAddress(ctx context.Context) (string, error) {
	prefs, err := c.GetPreferences(ctx)
	return prefs.DeviceAddress, err
}

// system is how the monitor reaches the computer; tests replace it.
type system struct {
	query   func() (daemon.ServiceState, error)
	start   func() error
	stop    func() error
	restart func() error
	// connect is the running server, as this computer's console.
	connect func(ctx context.Context) (server, error)
	notify  func(title, body string) error
	open    func(target string) error
	// pair opens the pairing window, and returns once it is closed.
	pair func() error
}

// Monitor keeps where BRUV Server stands, and does what the menu asks.
type Monitor struct {
	sys system
	// every is how often the service is looked at (serviceEvery).
	every time.Duration

	mu      sync.Mutex
	snap    Snapshot
	client  server
	changed chan struct{}
}

// NewMonitor is a monitor of the BRUV Server installed on this computer.
func NewMonitor() *Monitor {
	return newMonitor(system{
		query:   daemon.QueryService,
		start:   daemon.StartService,
		stop:    daemon.StopService,
		restart: daemon.RestartService,
		connect: connectConsole,
		notify:  device.Notify,
		open:    func(target string) error { return device.Start(device.Open(runtime.GOOS, target)) },
		pair:    pairwin.Open,
	})
}

func newMonitor(sys system) *Monitor {
	return &Monitor{sys: sys, every: serviceEvery, changed: make(chan struct{}, 1)}
}

// connectConsole reaches the installed server as this computer's console,
// pairing it over loopback the first time.
func connectConsole(ctx context.Context) (server, error) {
	url, err := console.Locate("", daemon.InstalledAddr)
	if err != nil {
		return nil, err
	}
	data, err := datadir.Default()
	if err != nil {
		return nil, err
	}
	client, err := console.Connect(ctx, data, url)
	if err != nil {
		return nil, err
	}
	return consoleServer{client}, nil
}

// Installed reports whether a BRUV Server is installed on this computer.
func Installed() bool {
	state, err := daemon.QueryService()
	return err == nil && state != daemon.NotInstalled
}

// Snapshot is where things stand now.
func (m *Monitor) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	snap := m.snap
	snap.Requests = slices.Clone(m.snap.Requests)
	return snap
}

// Changed tells of each change to the snapshot. A value waiting to be
// read stands for any that come before it is.
func (m *Monitor) Changed() <-chan struct{} { return m.changed }

func (m *Monitor) update(change func(*Snapshot)) {
	m.mu.Lock()
	before := fmt.Sprint(m.snap)
	change(&m.snap)
	same := before == fmt.Sprint(m.snap)
	m.mu.Unlock()
	if !same {
		select {
		case m.changed <- struct{}{}:
		default:
		}
	}
}

// Run keeps the snapshot current until ctx ends: the service's state
// every few seconds, and, while it runs, the server's version and the
// devices waiting, from its own event feed.
func (m *Monitor) Run(ctx context.Context) {
	var stopFollowing func()
	defer func() {
		if stopFollowing != nil {
			stopFollowing()
		}
	}()
	ticker := time.NewTicker(m.every)
	defer ticker.Stop()
	for {
		state, err := m.sys.query()
		if err != nil {
			slog.Debug("the tray couldn't ask where BRUV Server is", "error", err)
		}
		m.update(func(s *Snapshot) { s.Service, s.Unknown = state, err != nil })
		switch {
		case state == daemon.Running && stopFollowing == nil:
			stopFollowing = m.startFollowing(ctx)
		case state != daemon.Running && stopFollowing != nil:
			stopFollowing()
			stopFollowing = nil
			m.forgetServer()
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// startFollowing follows the running server until the returned func is
// called.
func (m *Monitor) startFollowing(ctx context.Context) func() {
	following, stop := context.WithCancel(ctx)
	go m.follow(following)
	return stop
}

// forgetServer drops what was known of a server that has stopped.
func (m *Monitor) forgetServer() {
	m.mu.Lock()
	m.client = nil
	m.mu.Unlock()
	m.update(func(s *Snapshot) { s.Address, s.Version, s.Requests = "", "", nil })
}

// follow reaches the running server and keeps up with it until ctx ends.
func (m *Monitor) follow(ctx context.Context) {
	var client server
	for client == nil {
		connecting, cancel := context.WithTimeout(ctx, callTimeout)
		c, err := m.sys.connect(connecting)
		cancel()
		if err == nil {
			client = c
			break
		}
		// Just started, it may not answer yet.
		slog.Debug("the tray couldn't reach BRUV Server yet", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(m.every):
		}
	}
	m.mu.Lock()
	m.client = client
	m.mu.Unlock()
	m.describe(ctx, client)
	for range client.Watch(ctx, devices.TopicPairingChanged, app.ServerTopicSettingsChanged) {
		m.describe(ctx, client)
	}
}

// describe asks the server what it is, where devices reach it, and who
// is waiting, telling of anyone new.
func (m *Monitor) describe(ctx context.Context, client server) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	address := client.URL()
	if chosen, err := client.GetPreferencesAddress(ctx); err == nil && chosen != "" {
		address = chosen
	}
	version, _ := client.Version(ctx)
	requests, err := client.ListPairingRequests(ctx)
	if err != nil {
		slog.Warn("the tray couldn't list the devices waiting to pair", "error", err)
		return
	}
	var before []devices.PairingRequest
	m.update(func(s *Snapshot) {
		before = s.Requests
		s.Address, s.Version, s.Requests = displayAddress(address), version.Version, requests
	})
	for _, r := range arrivals(before, requests) {
		m.say(fmt.Sprintf(notifyWaiting, r.Label()), notifyWaitingBody)
	}
}

// say shows a Windows notification; one that can't be shown is only
// logged, since the menu says the same.
func (m *Monitor) say(title, body string) {
	if err := m.sys.notify(title, body); err != nil {
		slog.Warn("the tray couldn't show a notification", "title", title, "error", err)
	}
}

// fail tells of something the menu asked for that didn't happen.
func (m *Monitor) fail(message string) {
	slog.Warn("the tray: " + message)
	m.say(notifyFailed, message)
}

// Start starts the service; a failure is told in a notification.
func (m *Monitor) Start() { m.control(m.sys.start, failStart) }

// Stop stops the service.
func (m *Monitor) Stop() { m.control(m.sys.stop, failStop) }

// Restart stops the service and starts it again.
func (m *Monitor) Restart() { m.control(m.sys.restart, failRestart) }

func (m *Monitor) control(action func() error, failure string) {
	if err := action(); err != nil {
		m.fail(fmt.Sprintf(failure, err))
	}
	if state, err := m.sys.query(); err == nil {
		m.update(func(s *Snapshot) { s.Service, s.Unknown = state, false })
	}
}

// Allow lets a waiting device in, as the computer's console.
func (m *Monitor) Allow(id, name string) {
	m.answer(name, failAllow, func(ctx context.Context, c server) error {
		_, err := c.ApplyPairingRequest(ctx, id)
		return err
	})
}

// Deny turns a waiting device away.
func (m *Monitor) Deny(id, name string) {
	m.answer(name, failDeny, func(ctx context.Context, c server) error {
		return c.DeletePairingRequest(ctx, id)
	})
}

func (m *Monitor) answer(name, failure string, call func(context.Context, server) error) {
	m.mu.Lock()
	client := m.client
	m.mu.Unlock()
	if client == nil {
		m.fail(fmt.Sprintf(failure, name, console.ErrNotRunning))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	if err := call(ctx, client); err != nil {
		m.fail(fmt.Sprintf(failure, name, err))
		return
	}
	// The event feed says so too; this is sooner.
	m.describe(ctx, client)
}

// OpenBRUV opens the server's own page in the default browser, on
// loopback: there the page can pair this browser with no code.
func (m *Monitor) OpenBRUV() { m.openPage("/") }

// PairDevice opens the pairing window, and returns once it is closed.
func (m *Monitor) PairDevice() {
	if err := m.sys.pair(); err != nil {
		m.fail(fmt.Sprintf(failOpen, whatPairing, err))
	}
}

func (m *Monitor) openPage(path string) {
	url, err := console.Locate("", daemon.InstalledAddr)
	if err == nil {
		err = m.sys.open(url + path)
	}
	if err != nil {
		m.fail(fmt.Sprintf(failOpen, whatPage, err))
	}
}

// OpenLogs opens the service's logs folder.
func (m *Monitor) OpenLogs() { m.openFolder(whatLogs, true) }

// OpenData opens the service's data folder.
func (m *Monitor) OpenData() { m.openFolder(whatData, false) }

func (m *Monitor) openFolder(what string, logs bool) {
	folder, err := daemon.InstalledDataFolder(os.Getenv)
	if err == nil && folder == "" {
		err = errNotInstalled
	}
	if err == nil && logs {
		folder = logging.Dir(datadir.At(folder))
	}
	if err == nil {
		err = m.sys.open(folder)
	}
	if err != nil {
		m.fail(fmt.Sprintf(failOpen, what, err))
	}
}
