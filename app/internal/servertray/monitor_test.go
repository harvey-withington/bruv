package servertray

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/devices"
)

// fakeServer is a running server with devices waiting.
type fakeServer struct {
	mu       sync.Mutex
	waiting  []devices.PairingRequest
	allowed  []string
	denied   []string
	events   chan struct{}
	address  string
	allowErr error
}

func (f *fakeServer) URL() string { return "http://127.0.0.1:9870" }
func (f *fakeServer) Version(context.Context) (console.ServerVersion, error) {
	var v console.ServerVersion
	v.Version = "2.0.0"
	return v, nil
}
func (f *fakeServer) GetPreferencesAddress(context.Context) (string, error) { return f.address, nil }
func (f *fakeServer) ListPairingRequests(context.Context) ([]devices.PairingRequest, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.waiting), nil
}
func (f *fakeServer) ApplyPairingRequest(_ context.Context, id string) (devices.Device, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.allowErr != nil {
		return devices.Device{}, f.allowErr
	}
	f.allowed = append(f.allowed, id)
	f.waiting = slices.DeleteFunc(f.waiting, func(r devices.PairingRequest) bool { return r.ID == id })
	return devices.Device{}, nil
}
func (f *fakeServer) DeletePairingRequest(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.denied = append(f.denied, id)
	f.waiting = slices.DeleteFunc(f.waiting, func(r devices.PairingRequest) bool { return r.ID == id })
	return nil
}
func (f *fakeServer) Watch(ctx context.Context, _ ...string) <-chan struct{} {
	out := make(chan struct{})
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case <-f.events:
				out <- struct{}{}
			}
		}
	}()
	return out
}

func (f *fakeServer) arrive(r devices.PairingRequest) {
	f.mu.Lock()
	f.waiting = append(f.waiting, r)
	f.mu.Unlock()
	f.events <- struct{}{}
}

// trayRig is a monitor on a fake computer.
type trayRig struct {
	*Monitor
	server *fakeServer
	mu     sync.Mutex
	state  daemon.ServiceState
	said   []string
}

func newTrayRig(state daemon.ServiceState) *trayRig {
	r := &trayRig{server: &fakeServer{events: make(chan struct{})}, state: state}
	r.Monitor = newMonitor(system{
		query: func() (daemon.ServiceState, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.state, nil
		},
		start:   func() error { return errors.New("this account isn't allowed to control BRUV Server") },
		stop:    func() error { r.mu.Lock(); r.state = daemon.Stopped; r.mu.Unlock(); return nil },
		restart: func() error { return nil },
		connect: func(context.Context) (server, error) { return r.server, nil },
		notify: func(title, body string) error {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.said = append(r.said, title+": "+body)
			return nil
		},
		open: func(string) error { return nil },
	})
	r.every = 20 * time.Millisecond
	return r
}

func (r *trayRig) notifications() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.said)
}

// await waits for the snapshot to come to what ok wants.
func (r *trayRig) await(t *testing.T, what string, ok func(Snapshot) bool) Snapshot {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		if snap := r.Snapshot(); ok(snap) {
			return snap
		}
		select {
		case <-r.Changed():
		case <-time.After(50 * time.Millisecond):
		case <-deadline:
			t.Fatalf("waiting for %s: %+v", what, r.Snapshot())
		}
	}
}

func TestTheTrayTellsOfADeviceWaitingAndAllowsIt(t *testing.T) {
	r := newTrayRig(daemon.Running)
	r.server.address = "http://ripped.tailnet:9870"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)

	snap := r.await(t, "the server described", func(s Snapshot) bool { return s.Version != "" })
	if snap.Address != "ripped.tailnet:9870" || snap.Version != "2.0.0" {
		t.Errorf("described as %+v", snap)
	}

	r.server.arrive(devices.PairingRequest{ID: "p1", Name: "Pixel 8"})
	r.await(t, "the request", func(s Snapshot) bool { return len(s.Requests) == 1 })
	if said := r.notifications(); !slices.Contains(said, "Pixel 8 wants to pair with BRUV: Allow it, or deny it, from the BRUV Server icon in the tray.") {
		t.Errorf("notifications %q", said)
	}

	r.Allow("p1", "Pixel 8")
	r.await(t, "the request answered", func(s Snapshot) bool { return len(s.Requests) == 0 })
	if !slices.Equal(r.server.allowed, []string{"p1"}) {
		t.Errorf("allowed %v", r.server.allowed)
	}
	// Told once, not again on every reload.
	if said := r.notifications(); len(said) != 1 {
		t.Errorf("notifications %q", said)
	}
}

func TestAFailureIsToldInPlainWords(t *testing.T) {
	r := newTrayRig(daemon.Stopped)
	r.Start()
	if said := r.notifications(); len(said) != 1 || said[0] != "BRUV Server: Couldn't start BRUV Server: this account isn't allowed to control BRUV Server" {
		t.Errorf("notifications %q", said)
	}
	// Allowing with no server running says so rather than nothing.
	r.Deny("p1", "Pixel 8")
	if said := r.notifications(); len(said) != 2 || said[1] != "BRUV Server: Couldn't deny Pixel 8: BRUV Server isn't running" {
		t.Errorf("notifications %q", said)
	}
}

func TestAStoppedServerIsForgotten(t *testing.T) {
	r := newTrayRig(daemon.Running)
	r.server.waiting = []devices.PairingRequest{{ID: "p1", Name: "Pixel 8"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	r.await(t, "the request", func(s Snapshot) bool { return len(s.Requests) == 1 })

	r.Stop()
	snap := r.await(t, "the stop", func(s Snapshot) bool { return s.Service == daemon.Stopped })
	// The next look at the service forgets what the server said.
	snap = r.await(t, "the server forgotten", func(s Snapshot) bool { return s.Version == "" && len(s.Requests) == 0 })
	if menu := MenuFor(snap); menu.Status != "BRUV Server: stopped" || !menu.Start || menu.Stop {
		t.Errorf("menu %+v", menu)
	}
}
