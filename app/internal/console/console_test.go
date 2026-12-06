package console

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/remote"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// serverRig is a BRUV Server on loopback, as the console finds one.
func serverRig(t *testing.T) (*app.Service, string) {
	t.Helper()
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	server := httptest.NewServer(remote.NewHandler(svc, remote.Options{LocalPair: true}))
	t.Cleanup(server.Close)
	return svc, server.URL
}

func TestTheConsolePairsOnceAndKeepsItsToken(t *testing.T) {
	svc, url := serverRig(t)
	data := datadir.At(t.TempDir())
	ctx := context.Background()

	first, err := Connect(ctx, data, url)
	if err != nil {
		t.Fatal(err)
	}
	id, name := first.Device()
	if name != DeviceName() || id == "" {
		t.Errorf("paired as %q %q", id, name)
	}
	if _, err := Connect(ctx, data, url); err != nil {
		t.Fatal(err)
	}
	if list := svc.Devices().List(); len(list) != 1 {
		t.Fatalf("connecting again paired again: %+v", list)
	}

	// Unpaired since, it pairs again and keeps the new token.
	if err := svc.Devices().Revoke(id); err != nil {
		t.Fatal(err)
	}
	again, err := Connect(ctx, data, url)
	if err != nil {
		t.Fatal(err)
	}
	if newID, _ := again.Device(); newID == id {
		t.Error("the revoked identity was kept")
	}
	if _, err := again.GetBuildInfo(ctx); err != nil {
		t.Error(err)
	}
}

func TestTheConsoleRunsPairingAndTheAddressSetting(t *testing.T) {
	svc, url := serverRig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := Connect(ctx, datadir.At(t.TempDir()), url)
	if err != nil {
		t.Fatal(err)
	}

	address := "https://ripped.example:8443"
	prefs, err := client.UpdatePreferences(ctx, settings.PreferencesEdit{DeviceAddress: &address})
	if err != nil || prefs.DeviceAddress != address {
		t.Fatalf("setting = %+v, %v", prefs, err)
	}
	listed, err := client.ListDeviceAddresses(ctx)
	if err != nil || len(listed) == 0 || listed[0].URL != address || listed[0].Kind != app.AddressSaved {
		t.Fatalf("addresses = %+v, %v", listed, err)
	}

	changes := client.Watch(ctx, devices.TopicPairingChanged)
	<-changes // connected
	pairing, err := client.CreatePairing(ctx, "")
	if err != nil || pairing.URL != address+"/#/pair/"+pairing.Code {
		t.Fatalf("pairing = %+v, %v", pairing, err)
	}
	reqID, _, err := svc.Pairer().Request("192.168.1.9", pairing.Code, "Phone", false)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes:
	case <-ctx.Done():
		t.Fatal("no word of the request")
	}
	waiting, err := client.ListPairingRequests(ctx)
	if err != nil || len(waiting) != 1 || waiting[0].Name != "Phone" || waiting[0].Address != "192.168.1.9" {
		t.Fatalf("waiting = %+v, %v", waiting, err)
	}
	device, err := client.ApplyPairingRequest(ctx, reqID)
	if err != nil || device.Name != "Phone" {
		t.Fatalf("allowed = %+v, %v", device, err)
	}
	if err := client.DeletePairingRequest(ctx, reqID); core.CodeOf(err) != core.ErrConflict {
		t.Errorf("denying an answered request = %v", err)
	}
	if err := client.DeletePairing(ctx); err != nil {
		t.Error(err)
	}
}

func TestConnectSaysWhenNoServerIsRunning(t *testing.T) {
	server := httptest.NewServer(nil)
	url := server.URL
	server.Close()
	_, err := Connect(context.Background(), datadir.At(t.TempDir()), url)
	if !errors.Is(err, ErrNotRunning) {
		t.Errorf("err = %v", err)
	}
}

func TestConnectNeedsLocalPairing(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	server := httptest.NewServer(remote.NewHandler(svc, remote.Options{}))
	defer server.Close()
	if _, err := Connect(context.Background(), datadir.At(t.TempDir()), server.URL); err == nil {
		t.Error("paired with a server that doesn't pair locally")
	}
}

func TestLocate(t *testing.T) {
	installed := func(addr string) func() (string, error) {
		return func() (string, error) { return addr, nil }
	}
	for name, c := range map[string]struct {
		override  string
		installed func() (string, error)
		want      string
	}{
		"nothing installed":          {"", installed(""), DefaultURL},
		"no way to look":             {"", nil, DefaultURL},
		"a service on every address": {"", installed("0.0.0.0:9871"), "http://127.0.0.1:9871"},
		"on IPv6's every address":    {"", installed("[::]:9871"), "http://127.0.0.1:9871"},
		"on loopback":                {"", installed("127.0.0.1:9000"), "http://127.0.0.1:9000"},
		"--url wins":                 {"http://localhost:9897/", installed("0.0.0.0:9871"), "http://localhost:9897"},
		"--url with no scheme":       {"127.0.0.1:9897", nil, "http://127.0.0.1:9897"},
	} {
		got, err := Locate(c.override, c.installed)
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %q", name, got, err, c.want)
		}
	}
	if _, err := Locate("", func() (string, error) { return "", errors.New("denied") }); err == nil {
		t.Error("a service that couldn't be read was taken for none")
	}
}

func TestAnotherProgramPairsOverLoopbackAndCanTellItIsStillPaired(t *testing.T) {
	svc, url := serverRig(t)
	ctx := context.Background()
	paired, err := LocalPair(ctx, url, "DEVIANT desktop app")
	if err != nil {
		t.Fatal(err)
	}
	if paired.DeviceName != "DEVIANT desktop app" || paired.DeviceToken == "" {
		t.Errorf("paired as %+v", paired)
	}
	if ok, err := StillPaired(ctx, url, paired.DeviceToken); !ok || err != nil {
		t.Errorf("StillPaired = %v, %v", ok, err)
	}
	if err := svc.Devices().Revoke(paired.DeviceID); err != nil {
		t.Fatal(err)
	}
	if ok, err := StillPaired(ctx, url, paired.DeviceToken); ok || err != nil {
		t.Errorf("after unpairing StillPaired = %v, %v", ok, err)
	}
}
