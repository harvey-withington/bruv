package bridge

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/remote"
	"github.com/harvey-withington/bruv/app/internal/settings"
	"github.com/harvey-withington/bruv/app/internal/tailnet"
)

// sharingRig is a sharer whose network, power and Run key are recorded.
type sharingRig struct {
	*sharer
	asked   []string // the addresses it listened on
	awake   []string
	signIns []bool
	listens []string
	refuse  error
}

type recordAwake struct{ rig *sharingRig }

func (a recordAwake) Set(mode string) { a.rig.awake = append(a.rig.awake, mode) }

func newSharingRig(t *testing.T) *sharingRig {
	t.Helper()
	store, err := settings.OpenSharing(datadir.At(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	rig := &sharingRig{}
	rig.sharer = &sharer{
		store:     store,
		handler:   http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }),
		local:     "127.0.0.1:9870",
		awake:     recordAwake{rig},
		signIn:    func(on bool) error { rig.signIns = append(rig.signIns, on); return nil },
		setListen: func(addr string) { rig.listens = append(rig.listens, addr) },
		tailnet:   tailnet.With(func(context.Context, ...string) ([]byte, error) { return nil, tailnet.ErrNotInstalled }),
		listen: func(addr string, h http.Handler) (*remote.Server, error) {
			rig.asked = append(rig.asked, addr)
			if rig.refuse != nil {
				return nil, rig.refuse
			}
			return remote.Listen("127.0.0.1:0", h)
		},
	}
	t.Cleanup(rig.close)
	return rig
}

func on() *bool  { v := true; return &v }
func off() *bool { v := false; return &v }

func TestSharingListensOnTheNetworkOnTheAppsOwnPort(t *testing.T) {
	rig := newSharingRig(t)
	rig.start()
	if rig.listening() || len(rig.asked) != 0 || strings.Join(rig.awake, ",") != settings.AwakeNever {
		t.Fatalf("shared before it was asked: %+v", rig)
	}

	if _, err := rig.update(settings.SharingEdit{Enabled: on()}); err != nil {
		t.Fatal(err)
	}
	status := rig.status(context.Background())
	if !status.Listening || status.Port != 9870 || rig.asked[0] != ":9870" {
		t.Fatalf("status = %+v, listened on %v", status, rig.asked)
	}
	if last := rig.awake[len(rig.awake)-1]; last != settings.AwakePluggedIn {
		t.Errorf("awake = %v, want plugged in", rig.awake)
	}
	if len(rig.listens) != 1 || !strings.HasPrefix(rig.listens[0], "127.0.0.1:") {
		t.Errorf("the service was told %v", rig.listens)
	}

	if _, err := rig.update(settings.SharingEdit{Enabled: off()}); err != nil {
		t.Fatal(err)
	}
	if rig.listening() || rig.listens[len(rig.listens)-1] != "127.0.0.1:9870" || rig.awake[len(rig.awake)-1] != settings.AwakeNever {
		t.Fatalf("still shared: listens %v, awake %v", rig.listens, rig.awake)
	}
}

func TestSharingThatCantListenIsSavedOffWithTheReason(t *testing.T) {
	rig := newSharingRig(t)
	rig.refuse = errors.New("Only one usage of each socket address is normally permitted")
	saved, err := rig.update(settings.SharingEdit{Enabled: on()})
	if err == nil || saved.Enabled {
		t.Fatalf("update = %+v, %v", saved, err)
	}
	if again, _ := rig.store.Get(); again.Enabled {
		t.Fatal("saved as sharing")
	}
	if status := rig.status(context.Background()); status.Listening || !strings.Contains(status.Error, "Only one usage") {
		t.Fatalf("status = %+v", status)
	}
	if rig.awake[len(rig.awake)-1] != settings.AwakeNever {
		t.Errorf("held awake without sharing: %v", rig.awake)
	}
}

func TestStartAtSignInFollowsItsSetting(t *testing.T) {
	rig := newSharingRig(t)
	if _, err := rig.update(settings.SharingEdit{StartAtSignIn: on()}); err != nil {
		t.Fatal(err)
	}
	if _, err := rig.update(settings.SharingEdit{StartAtSignIn: off()}); err != nil {
		t.Fatal(err)
	}
	if len(rig.signIns) != 2 || !rig.signIns[0] || rig.signIns[1] {
		t.Fatalf("sign-ins = %v", rig.signIns)
	}
}

func TestAProxiedRequestIsRefusedUntilTheAppShares(t *testing.T) {
	rig := newSharingRig(t)
	gate := rig.gate(rig.handler)
	get := func(host string, forwarded bool) int {
		r := httptest.NewRequest(http.MethodGet, "http://"+host+"/healthz", nil)
		if forwarded {
			r.Header.Set("X-Forwarded-For", "100.64.0.7")
		}
		w := httptest.NewRecorder()
		gate.ServeHTTP(w, r)
		return w.Code
	}
	if get("127.0.0.1:9870", false) != http.StatusOK {
		t.Fatal("the window was refused")
	}
	if get("127.0.0.1:9870", true) != http.StatusForbidden || get("laptop.tail1.ts.net", false) != http.StatusForbidden {
		t.Fatal("a proxied request got in while not sharing")
	}
	if _, err := rig.update(settings.SharingEdit{Enabled: on()}); err != nil {
		t.Fatal(err)
	}
	if get("127.0.0.1:9870", true) != http.StatusOK {
		t.Fatal("a proxied request was refused while sharing")
	}
}
