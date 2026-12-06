package pairwin

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// fakeServer is a server with a saved address (or none), some addresses
// it can see, and the calls made of it.
type fakeServer struct {
	mu       sync.Mutex
	saved    string
	found    []string
	waiting  []devices.PairingRequest
	calls    []string
	changes  chan struct{}
	failNext error
}

func newFakeServer(saved string, found ...string) *fakeServer {
	return &fakeServer{saved: saved, found: found, changes: make(chan struct{}, 1)}
}

func (s *fakeServer) record(call string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
	err := s.failNext
	s.failNext = nil
	return err
}

func (s *fakeServer) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.calls)
}

func (s *fakeServer) GetPreferences(context.Context) (settings.Preferences, error) {
	return settings.Preferences{DeviceAddress: s.saved}, nil
}

func (s *fakeServer) UpdatePreferences(_ context.Context, edit settings.PreferencesEdit) (settings.Preferences, error) {
	s.saved = *edit.DeviceAddress
	return settings.Preferences{DeviceAddress: s.saved}, s.record("save " + s.saved)
}

func (s *fakeServer) ListDeviceAddresses(context.Context) ([]app.DeviceAddress, error) {
	var out []app.DeviceAddress
	for _, url := range s.found {
		out = append(out, app.DeviceAddress{URL: url})
	}
	return out, nil
}

func (s *fakeServer) CreatePairing(_ context.Context, address string) (devices.Pairing, error) {
	if err := s.record("code " + address); err != nil {
		return devices.Pairing{}, err
	}
	if address == "" {
		address = s.saved
	}
	p := devices.Pairing{Code: "ABCD-1234", ExpiresAt: time.Now().Add(5 * time.Minute)}
	if address != "" {
		p.URL = address + "/#/pair/ABCD-1234"
	}
	return p, nil
}

func (s *fakeServer) DeletePairing(context.Context) error { return s.record("close code") }

func (s *fakeServer) ListPairingRequests(context.Context) ([]devices.PairingRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.waiting), nil
}

func (s *fakeServer) ApplyPairingRequest(_ context.Context, id string) (devices.Device, error) {
	return devices.Device{Name: "Pixel 8"}, s.record("allow " + id)
}

func (s *fakeServer) DeletePairingRequest(_ context.Context, id string) error {
	return s.record("deny " + id)
}

func (s *fakeServer) Watch(ctx context.Context, _ ...string) <-chan struct{} { return s.changes }

// arrive is a device using the code.
func (s *fakeServer) arrive(name string) {
	s.mu.Lock()
	s.waiting = append(s.waiting, devices.PairingRequest{ID: "req-1", Name: name, Address: "192.168.1.30"})
	s.mu.Unlock()
	s.changes <- struct{}{}
}

// fakeView keeps what the window would show.
type fakeView struct {
	mu       sync.Mutex
	choices  []string
	chosen   string
	remember bool
	pairing  devices.Pairing
	qr       bool
	said     []string
	ask      bool
}

func (v *fakeView) addresses(choices []string, chosen string, remember bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.choices, v.chosen, v.remember = choices, chosen, remember
}

func (v *fakeView) code(p devices.Pairing, qr [][]bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.pairing, v.qr = p, qr != nil
}

func (v *fakeView) say(text string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.said = append(v.said, text)
}

func (v *fakeView) asking(on bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.ask = on
}

func (v *fakeView) busy(bool) {}

func (v *fakeView) last() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.said) == 0 {
		return ""
	}
	return v.said[len(v.said)-1]
}

// rig runs a flow against a server until the test ends.
type rig struct {
	t      *testing.T
	server *fakeServer
	view   *fakeView
	events chan Event
	done   chan struct{}
}

func start(t *testing.T, fake *fakeServer, connectErr error) *rig {
	t.Helper()
	r := &rig{t: t, server: fake, view: &fakeView{}, events: make(chan Event), done: make(chan struct{})}
	f := &flow{
		view: r.view,
		connect: func(context.Context) (server, error) {
			if connectErr != nil {
				return nil, connectErr
			}
			return fake, nil
		},
		events: r.events,
		now:    time.Now,
	}
	go func() {
		defer close(r.done)
		f.run(context.Background())
	}()
	t.Cleanup(func() {
		select {
		case <-r.done:
		default:
			r.events <- Event{Kind: Closed}
			<-r.done
		}
	})
	return r
}

// until waits for the view to say something containing text.
func (r *rig) until(text string) {
	r.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(r.view.last(), text) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.t.Fatalf("the window never said %q; it said %q", text, r.view.said)
}

func TestWithTheAddressSavedTheCodeComesAtOnce(t *testing.T) {
	r := start(t, newFakeServer("https://bruv.example", "http://192.168.1.20:9870"), nil)
	r.until("Waiting for the device")
	if r.view.chosen != "https://bruv.example" || !r.view.remember {
		t.Errorf("address box = %q, remember %v", r.view.chosen, r.view.remember)
	}
	if r.view.pairing.URL != "https://bruv.example/#/pair/ABCD-1234" || !r.view.qr {
		t.Errorf("code = %+v, qr %v", r.view.pairing, r.view.qr)
	}
	if calls := r.server.Calls(); !slices.Equal(calls, []string{"code "}) {
		t.Errorf("calls = %q", calls)
	}
}

func TestWithoutOneTheFirstFoundIsOfferedAndRememberedWhenTicked(t *testing.T) {
	r := start(t, newFakeServer("", "http://192.168.1.20:9870", "http://deviant:9870"), nil)
	r.until("Choose or type")
	if r.view.chosen != "http://192.168.1.20:9870" || len(r.view.choices) != 2 {
		t.Fatalf("address box = %q of %q", r.view.chosen, r.view.choices)
	}
	r.events <- Event{Kind: ShowCode, Address: "deviant:9870", Remember: true}
	r.until("Waiting for the device")
	want := []string{"save http://deviant:9870", "code http://deviant:9870"}
	if calls := r.server.Calls(); !slices.Equal(calls, want) {
		t.Errorf("calls = %q, want %q", calls, want)
	}
}

func TestAnAddressNotRememberedIsUsedOnce(t *testing.T) {
	r := start(t, newFakeServer("", "http://192.168.1.20:9870"), nil)
	r.until("Choose or type")
	r.events <- Event{Kind: ShowCode, Address: "http://192.168.1.20:9870"}
	r.until("Waiting for the device")
	if calls := r.server.Calls(); !slices.Equal(calls, []string{"code http://192.168.1.20:9870"}) {
		t.Errorf("calls = %q", calls)
	}
}

func TestTheDeviceThatUsesTheCodeIsAllowed(t *testing.T) {
	r := start(t, newFakeServer("https://bruv.example"), nil)
	r.until("Waiting for the device")
	r.server.arrive("Pixel 8")
	r.until("Allow Pixel 8 (from 192.168.1.30)")
	if !r.view.ask {
		t.Fatal("Allow and Turn away aren't shown")
	}
	r.events <- Event{Kind: Allow}
	r.until("Pixel 8 is paired")
	if r.view.ask || r.view.pairing.Code != "" {
		t.Errorf("after allowing: asking %v, code %q", r.view.ask, r.view.pairing.Code)
	}
	r.events <- Event{Kind: Closed}
	<-r.done
	// The code was used: there is nothing to close.
	if calls := r.server.Calls(); !slices.Equal(calls, []string{"code ", "allow req-1"}) {
		t.Errorf("calls = %q", calls)
	}
}

func TestTheDeviceThatUsesTheCodeCanBeTurnedAway(t *testing.T) {
	r := start(t, newFakeServer("https://bruv.example"), nil)
	r.until("Waiting for the device")
	r.server.arrive("Stranger")
	r.until("Allow Stranger")
	r.events <- Event{Kind: Deny}
	r.until("Stranger was turned away")
	if calls := r.server.Calls(); !slices.Equal(calls, []string{"code ", "deny req-1"}) {
		t.Errorf("calls = %q", calls)
	}
}

func TestClosingTheWindowClosesTheCodeAndTurnsAwayADeviceAsking(t *testing.T) {
	r := start(t, newFakeServer("https://bruv.example"), nil)
	r.until("Waiting for the device")
	r.server.arrive("Pixel 8")
	r.until("Allow Pixel 8")
	r.events <- Event{Kind: Closed}
	<-r.done
	want := []string{"code ", "close code", "deny req-1"}
	if calls := r.server.Calls(); !slices.Equal(calls, want) {
		t.Errorf("calls = %q, want %q", calls, want)
	}
}

func TestTheWindowSaysWhatWentWrong(t *testing.T) {
	r := start(t, nil, fmt.Errorf("%w: nothing answers at http://127.0.0.1:9870", console.ErrNotRunning))
	r.until("BRUV Server isn't running")

	server := newFakeServer("", "http://192.168.1.20:9870")
	r = start(t, server, nil)
	r.until("Choose or type")
	r.events <- Event{Kind: ShowCode, Address: "not an address at all"}
	r.until("Couldn't pair a device")
	server.mu.Lock()
	server.failNext = errors.New("the server said no")
	server.mu.Unlock()
	r.events <- Event{Kind: ShowCode, Address: "http://192.168.1.20:9870"}
	r.until("Couldn't pair a device: the server said no")
}

func TestAServerJustStartedIsWaitedFor(t *testing.T) {
	notYet := 2
	fake := newFakeServer("https://bruv.example")
	view := &fakeView{}
	events := make(chan Event, 1)
	f := &flow{
		view: view,
		connect: func(context.Context) (server, error) {
			if notYet > 0 {
				notYet--
				return nil, console.ErrNotRunning
			}
			return fake, nil
		},
		events: events, now: time.Now, patience: time.Minute,
	}
	done := make(chan struct{})
	go func() { defer close(done); f.run(context.Background()) }()
	r := &rig{t: t, server: fake, view: view}
	r.until("Waiting for the device")
	events <- Event{Kind: Closed}
	<-done
}
