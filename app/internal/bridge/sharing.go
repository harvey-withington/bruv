package bridge

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/awake"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/remote"
	"github.com/harvey-withington/bruv/app/internal/settings"
	"github.com/harvey-withington/bruv/app/internal/signin"
	"github.com/harvey-withington/bruv/app/internal/tailnet"
	"github.com/harvey-withington/bruv/app/internal/update"
)

// errNotShared is what a device that came through a proxy is told while
// the app isn't letting other devices connect.
const errNotShared = "This computer's BRUV isn't letting other devices connect. Turn on Let other devices connect in its Settings, under Devices."

// GetSharing returns how this computer shares BRUV with its user's other
// devices.
func (s *Shell) GetSharing() (settings.Sharing, error) {
	return s.sharing.store.Get()
}

// UpdateSharing changes how this computer shares BRUV and applies it at
// once: other devices can connect, or no longer can. It fails, with
// sharing left off, when the network can't be listened on.
func (s *Shell) UpdateSharing(edit settings.SharingEdit) (settings.Sharing, error) {
	return s.sharing.update(edit)
}

// GetSharingStatus says whether other devices can connect now, and how
// Tailscale stands on this computer.
func (s *Shell) GetSharingStatus() (SharingStatus, error) {
	return s.sharing.status(context.Background()), nil
}

// ApplySharingTailscale has Tailscale Serve give this computer's BRUV an
// https address, and keeps it as the address devices use to pair.
func (s *Shell) ApplySharingTailscale() (SharingStatus, error) {
	ctx := context.Background()
	url, err := s.sharing.serveTailscale(ctx)
	if err != nil {
		return SharingStatus{}, err
	}
	if _, err := s.svc.Server().UpdatePreferences(settings.PreferencesEdit{DeviceAddress: &url}); err != nil {
		return SharingStatus{}, err
	}
	return s.sharing.status(ctx), nil
}

// SharingStatus is how the app's sharing stands now, beside its settings.
type SharingStatus struct {
	// Listening is true while other devices can reach the app's server
	// on the network.
	Listening bool `json:"listening"`
	// Port is where the app's server listens, on this computer and, while
	// sharing, on the network.
	Port int `json:"port"`
	// Error is why sharing couldn't start; "" when it did, or is off.
	Error string `json:"error"`
	// Tailscale is how Tailscale stands on this computer, for the port.
	Tailscale tailnet.TailscaleStatus `json:"tailscale"`
	// TailscaleError is why Tailscale couldn't be asked; "" when it could.
	TailscaleError string `json:"tailscale_error"`
}

// awakeKeeper is what sharing needs of awake.Keeper.
type awakeKeeper interface{ Set(mode string) }

// sharer is the desktop app sharing its server with this user's other
// devices: the server on the network as well as on this computer, the
// computer kept awake, the app started at sign-in. While it isn't
// sharing, a request that reaches the app through a proxy (Tailscale
// Serve, say) is refused, so the setting is true whatever sits in front.
type sharer struct {
	mu      sync.Mutex
	store   *settings.SharingStore
	handler http.Handler
	// local is where the app's server listens on this computer
	// (127.0.0.1:port).
	local   string
	network *remote.Server
	failed  string
	// shared is read by every request, so it is kept apart from mu.
	shared atomic.Bool
	awake  awakeKeeper
	// stopAwake lets the computer sleep again as the app quits.
	stopAwake func()
	// signIn starts the app at sign-in, or stops doing so.
	signIn func(on bool) error
	// setListen tells the service where devices may reach it.
	setListen func(addr string)
	tailnet   *tailnet.Tailnet
	listen    func(addr string, h http.Handler) (*remote.Server, error)
}

// newSharer is sharing for the app's server, which handler serves. Its
// address on this computer is set once that server listens.
func newSharer(data datadir.Dir, svc *app.Service, handler http.Handler) (*sharer, error) {
	store, err := settings.OpenSharing(data)
	if err != nil {
		return nil, err
	}
	keep := awake.New()
	return &sharer{
		store:     store,
		handler:   handler,
		awake:     keep,
		stopAwake: keep.Close,
		signIn:    startAtSignIn,
		setListen: svc.SetListenAddress,
		tailnet:   tailnet.New(),
		listen:    remote.Listen,
	}, nil
}

// startAtSignIn starts the app in the tray when its user signs in, or
// stops doing so.
func startAtSignIn(on bool) error {
	if !on {
		return signin.Unregister(signin.App)
	}
	program, err := os.Executable()
	if err != nil {
		return err
	}
	return signin.Register(signin.App, program, update.TrayFlag)
}

// gate is the handler for the app's server on this computer: everything,
// except what came through a proxy while the app isn't sharing.
func (s *sharer) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.shared.Load() && remote.Proxied(r) {
			http.Error(w, errNotShared, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// start applies the saved settings, as the app starts. A failure is
// logged and shown in Settings: the app runs on regardless.
func (s *sharer) start() {
	saved, err := s.store.Get()
	if err != nil {
		slog.Warn("couldn't read how this computer shares BRUV", "error", err)
		return
	}
	if err := s.apply(saved); err != nil {
		slog.Warn("couldn't share BRUV with other devices", "error", err)
	}
}

// update saves an edit and applies it. When the network can't be listened
// on, sharing is saved off again and the reason returned.
func (s *sharer) update(edit settings.SharingEdit) (settings.Sharing, error) {
	saved, err := s.store.Update(edit)
	if err != nil {
		return saved, err
	}
	if err := s.apply(saved); err != nil {
		if saved.Enabled && !s.listening() {
			off := false
			if undone, undoErr := s.store.Update(settings.SharingEdit{Enabled: &off}); undoErr == nil {
				saved = undone
			}
		}
		return saved, err
	}
	return saved, nil
}

func (s *sharer) listening() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.network != nil
}

// apply makes the computer match the settings.
func (s *sharer) apply(want settings.Sharing) error {
	listenErr := s.share(want.Enabled)
	mode := settings.AwakeNever
	if want.Enabled && listenErr == nil {
		mode = want.KeepAwake
	}
	s.awake.Set(mode)
	return errors.Join(listenErr, s.signIn(want.StartAtSignIn))
}

// share opens or closes the server on the network.
func (s *sharer) share(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case on && s.network == nil:
		_, port, _ := net.SplitHostPort(s.local)
		server, err := s.listen(":"+port, s.handler)
		if err != nil {
			s.failed = err.Error()
			return err
		}
		s.network, s.failed = server, ""
		s.setListen(server.Addr())
		slog.Info("other devices can connect", "address", server.Addr())
	case !on && s.network != nil:
		if err := s.network.Close(); err != nil {
			slog.Warn("closing the server to other devices", "error", err)
		}
		s.network, s.failed = nil, ""
		s.setListen(s.local)
		slog.Info("other devices can no longer connect")
	case !on:
		s.failed = ""
	}
	s.shared.Store(s.network != nil)
	return nil
}

// close stops sharing as the app quits.
func (s *sharer) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.network != nil {
		_ = s.network.Close()
		s.network = nil
	}
	s.shared.Store(false)
	if s.stopAwake != nil {
		s.stopAwake()
	}
}

// status says how sharing stands, and how Tailscale does.
func (s *sharer) status(ctx context.Context) SharingStatus {
	s.mu.Lock()
	out := SharingStatus{Listening: s.network != nil, Error: s.failed, Port: s.port()}
	s.mu.Unlock()
	ts, err := s.tailnet.Inspect(ctx, out.Port)
	out.Tailscale = ts
	if err != nil {
		out.TailscaleError = err.Error()
	}
	return out
}

// serveTailscale has Tailscale Serve give the app an https address.
func (s *sharer) serveTailscale(ctx context.Context) (string, error) {
	return s.tailnet.Serve(ctx, s.port())
}

// port is the port the app's server listens on.
func (s *sharer) port() int {
	_, text, _ := net.SplitHostPort(s.local)
	n, _ := strconv.Atoi(text)
	return n
}
