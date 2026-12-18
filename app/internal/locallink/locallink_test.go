package locallink

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/remote"
)

// serverRig is a BRUV Server on loopback, as the installer leaves one.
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

func linker(t *testing.T, data datadir.Dir) (*Linker, *connections.Store) {
	t.Helper()
	store, err := connections.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLinker(store)
	l.DeviceName = "DEVIANT desktop app"
	return l, store
}

func TestLinkingPairsOnceAndUsesTheServer(t *testing.T) {
	svc, url := serverRig(t)
	l, store := linker(t, datadir.At(t.TempDir()))
	ctx := context.Background()

	info, err := l.Link(ctx, url, true)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != ConnectionName || info.URL != url {
		t.Errorf("saved %+v", info)
	}
	active, err := store.Active()
	if err != nil || active == nil || active.ID != info.ID || active.DeviceToken == "" {
		t.Fatalf("in use: %+v, %v", active, err)
	}
	if list := svc.Devices().List(); len(list) != 1 || list[0].Name != "DEVIANT desktop app" {
		t.Fatalf("devices %+v", list)
	}

	// Again: nothing new on the server or in the list.
	if again, err := l.Link(ctx, url, true); err != nil || again.ID != info.ID {
		t.Fatalf("again %+v, %v", again, err)
	}
	if list := svc.Devices().List(); len(list) != 1 {
		t.Errorf("linking again paired again: %+v", list)
	}

	// Unpaired on the server since: paired again, same entry, the user's name kept.
	if _, err := store.Rename(info.ID, "Home server"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Devices().Revoke(svc.Devices().List()[0].ID); err != nil {
		t.Fatal(err)
	}
	again, err := l.Link(ctx, url, true)
	if err != nil || again.ID != info.ID || again.Name != "Home server" {
		t.Errorf("after unpairing %+v, %v", again, err)
	}
}

func TestTheAppLinksAtItsFirstStartWithAServerInstalledOnly(t *testing.T) {
	_, url := serverRig(t)
	data := datadir.At(t.TempDir())
	l, store := linker(t, data)
	ctx := context.Background()
	installed := ""
	start := Start{Data: data, Locate: func() (string, error) { return installed, nil }}

	// No server installed on the computer: nothing to link.
	if linked, err := l.AtStart(ctx, start); linked || err != nil {
		t.Fatalf("with no server: %v, %v", linked, err)
	}
	installed = url
	if linked, err := l.AtStart(ctx, start); !linked || err != nil {
		t.Fatalf("first start: %v, %v", linked, err)
	}
	if active, _ := store.Active(); active == nil || active.URL != url {
		t.Fatalf("in use: %+v", active)
	}

	// The user goes back to the app's own server: the next start leaves that be.
	if err := store.SetActive(""); err != nil {
		t.Fatal(err)
	}
	if linked, err := l.AtStart(ctx, start); linked || err != nil {
		t.Errorf("second start: %v, %v", linked, err)
	}
	if active, _ := store.Active(); active != nil {
		t.Errorf("the user's choice was undone: %+v", active)
	}
}

func TestAnAppUsingAnotherServerKeepsUsingIt(t *testing.T) {
	_, url := serverRig(t)
	_, elsewhere := serverRig(t)
	data := datadir.At(t.TempDir())
	l, store := linker(t, data)
	other, err := l.Link(context.Background(), elsewhere, true)
	if err != nil {
		t.Fatal(err)
	}
	start := Start{Data: data, Locate: func() (string, error) { return url, nil }}
	if linked, err := l.AtStart(context.Background(), start); !linked || err != nil {
		t.Fatalf("%v, %v", linked, err)
	}
	if active, _ := store.Active(); active == nil || active.ID != other.ID {
		t.Errorf("in use: %+v; want the server it used before", active)
	}
}

func TestAnAppWithVaultsOfItsOwnKeepsUsingThem(t *testing.T) {
	_, url := serverRig(t)
	data := datadir.At(t.TempDir())
	l, store := linker(t, data)
	start := Start{Data: data, Locate: func() (string, error) { return url, nil }, HasOwnVaults: true}
	if linked, err := l.AtStart(context.Background(), start); !linked || err != nil {
		t.Fatalf("%v, %v", linked, err)
	}
	list, _ := store.List()
	if list.Active != "" || len(list.Connections) != 1 {
		t.Errorf("list %+v: the server should be saved, not in use", list)
	}
}

func TestAServerNotRunningIsTriedAgainNextStart(t *testing.T) {
	data := datadir.At(t.TempDir())
	l, _ := linker(t, data)
	stopped := httptest.NewServer(nil)
	url := stopped.URL
	stopped.Close()
	start := Start{Data: data, Locate: func() (string, error) { return url, nil }}
	if linked, err := l.AtStart(context.Background(), start); linked || err != nil {
		t.Fatalf("%v, %v", linked, err)
	}
	done, _ := data.Client(linkedFile)
	if _, err := os.Stat(done); err == nil {
		t.Error("a start that couldn't link was marked as done")
	}
}
