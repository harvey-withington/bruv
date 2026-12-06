package servertray

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/devices"
)

func waiting(names ...string) []devices.PairingRequest {
	out := make([]devices.PairingRequest, len(names))
	for i, name := range names {
		out[i] = devices.PairingRequest{ID: fmt.Sprintf("r%d", i+1), Name: name}
	}
	return out
}

func TestTheStatusLineSaysWhereTheServerIs(t *testing.T) {
	for _, c := range []struct {
		snap Snapshot
		want string
	}{
		{Snapshot{Service: daemon.Running, Address: "127.0.0.1:9870", Version: "2.0.0"}, "BRUV Server: running on 127.0.0.1:9870 · 2.0.0"},
		{Snapshot{Service: daemon.Running, Address: "ripped:9870"}, "BRUV Server: running on ripped:9870"},
		{Snapshot{Service: daemon.Running}, "BRUV Server: running on this computer"},
		{Snapshot{Service: daemon.Starting}, "BRUV Server: starting…"},
		{Snapshot{Service: daemon.Stopping}, "BRUV Server: stopping…"},
		{Snapshot{Service: daemon.Stopped}, "BRUV Server: stopped"},
		{Snapshot{Service: daemon.NotInstalled}, "BRUV Server: not installed"},
		{Snapshot{Unknown: true}, "BRUV Server: can't tell whether it's running"},
	} {
		if got := MenuFor(c.snap).Status; got != c.want {
			t.Errorf("%+v: %q, want %q", c.snap, got, c.want)
		}
	}
}

func TestOnlyWhatTheServiceCanDoIsOffered(t *testing.T) {
	type offered struct{ Start, Stop, Restart, Open, Pair bool }
	for state, want := range map[daemon.ServiceState]offered{
		daemon.Running:      {Stop: true, Restart: true, Open: true, Pair: true},
		daemon.Stopped:      {Start: true},
		daemon.Starting:     {},
		daemon.Stopping:     {},
		daemon.NotInstalled: {},
	} {
		m := MenuFor(Snapshot{Service: state, Requests: waiting("Pixel")})
		if got := (offered{m.Start, m.Stop, m.Restart, m.Open, m.Pair}); got != want {
			t.Errorf("%s: %+v, want %+v", state, got, want)
		}
		if state != daemon.Running && len(m.Requests) != 0 {
			t.Errorf("%s offers answers to a server that isn't running: %+v", state, m.Requests)
		}
	}
	// The service manager couldn't be asked: each may be tried, and it says why not.
	if m := MenuFor(Snapshot{Unknown: true}); !m.Start || !m.Stop || !m.Restart || m.Pair {
		t.Errorf("unknown: %+v", m)
	}
}

func TestEachWaitingDeviceGetsAllowAndDeny(t *testing.T) {
	m := MenuFor(Snapshot{Service: daemon.Running, Requests: waiting("Pixel 8", "iPad")})
	want := []RequestItem{
		{ID: "r1", Name: "Pixel 8", Allow: "Allow Pixel 8", Deny: "Deny Pixel 8"},
		{ID: "r2", Name: "iPad", Allow: "Allow iPad", Deny: "Deny iPad"},
	}
	if !reflect.DeepEqual(m.Requests, want) || m.More != "" {
		t.Errorf("requests %+v, more %q", m.Requests, m.More)
	}
}

func TestDevicesBeyondTheSlotsAreCounted(t *testing.T) {
	m := MenuFor(Snapshot{Service: daemon.Running, Requests: waiting("a", "b", "c", "d", "e", "f")})
	if len(m.Requests) != requestSlots || m.More != "1 more device is waiting: answer it in BRUV" {
		t.Errorf("%d named, more %q", len(m.Requests), m.More)
	}
	m = MenuFor(Snapshot{Service: daemon.Running, Requests: waiting("a", "b", "c", "d", "e", "f", "g")})
	if m.More != "2 more devices are waiting: answer them in BRUV" {
		t.Errorf("more %q", m.More)
	}
}

func TestArrivalsAreTheNewRequestsOnly(t *testing.T) {
	before := waiting("Pixel")
	now := append(waiting("Pixel"), devices.PairingRequest{ID: "r9", Name: "iPad"})
	if got := arrivals(before, now); len(got) != 1 || got[0].Name != "iPad" {
		t.Errorf("arrivals = %+v", got)
	}
	if got := arrivals(now, before); len(got) != 0 {
		t.Errorf("one leaving is no arrival: %+v", got)
	}
}

func TestThePairingLinkAndTheAddressShown(t *testing.T) {
	if got := PairURL("http://127.0.0.1:9870/"); got != "http://127.0.0.1:9870/#/settings/devices/pair" {
		t.Errorf("PairURL = %q", got)
	}
	for in, want := range map[string]string{
		"http://127.0.0.1:9870":      "127.0.0.1:9870",
		"https://ripped.example/":    "https://ripped.example",
		"http://ripped.tailnet:9870": "ripped.tailnet:9870",
	} {
		if got := displayAddress(in); got != want {
			t.Errorf("displayAddress(%q) = %q, want %q", in, got, want)
		}
	}
}
