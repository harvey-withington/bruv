package bridge

import (
	"testing"

	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

func serverShell(t *testing.T) *Shell {
	t.Helper()
	servers, err := connections.Open(datadir.At(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	return &Shell{local: localServer{URL: "http://127.0.0.1:9870", Token: "own"}, servers: servers}
}

func TestTheWindowUsesTheAppsOwnServerUntilAnotherIsChosen(t *testing.T) {
	shell := serverShell(t)
	got, err := shell.GetActiveServer()
	if err != nil || got != (ActiveServer{URL: "http://127.0.0.1:9870", Token: "own", Local: true}) {
		t.Fatalf("active = %+v, %v", got, err)
	}

	home, err := shell.CreateConnection(connections.ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "theirs"})
	if err != nil {
		t.Fatal(err)
	}
	// Saved, not yet chosen.
	if got, _ := shell.GetActiveServer(); !got.Local {
		t.Errorf("saving a server switched to it: %+v", got)
	}

	got, err = shell.UpdateActiveConnection(home.ID)
	want := ActiveServer{URL: "http://ripped:9870", Token: "theirs", ConnectionID: home.ID, Name: "Home"}
	if err != nil || got != want {
		t.Fatalf("chosen = %+v, %v", got, err)
	}
	if again, _ := shell.GetActiveServer(); again != want {
		t.Errorf("active = %+v", again)
	}
	list, err := shell.ListConnections()
	if err != nil || list.Active != home.ID || len(list.Connections) != 1 {
		t.Errorf("list = %+v, %v", list, err)
	}

	if got, err = shell.UpdateActiveConnection(""); err != nil || !got.Local || got.Token != "own" {
		t.Errorf("back to its own = %+v, %v", got, err)
	}
	if _, err := shell.UpdateActiveConnection("nobody"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("an unknown server = %v", err)
	}
}

func TestSavedServersAreRenamedAndForgotten(t *testing.T) {
	shell := serverShell(t)
	home, err := shell.CreateConnection(connections.ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "t"})
	if err != nil {
		t.Fatal(err)
	}
	name := "Ripped"
	if got, err := shell.UpdateConnection(home.ID, ConnectionEdit{Name: &name}); err != nil || got.Name != "Ripped" {
		t.Errorf("renamed = %+v, %v", got, err)
	}
	// What the server calls itself doesn't replace the user's name for it.
	own := "RIPPED"
	if got, err := shell.UpdateConnection(home.ID, ConnectionEdit{ServerName: &own}); err != nil || got.Name != "Ripped" {
		t.Errorf("told its name = %+v, %v", got, err)
	}
	// An edit that changes nothing answers with the server as it is.
	if got, err := shell.UpdateConnection(home.ID, ConnectionEdit{}); err != nil || got.Name != "Ripped" {
		t.Errorf("unchanged = %+v, %v", got, err)
	}
	if _, err := shell.UpdateConnection("nobody", ConnectionEdit{}); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("an unknown server = %v", err)
	}

	if _, err := shell.UpdateActiveConnection(home.ID); err != nil {
		t.Fatal(err)
	}
	if err := shell.DeleteConnection(home.ID); err != nil {
		t.Fatal(err)
	}
	// Forgetting the server in use goes back to the app's own.
	if got, err := shell.GetActiveServer(); err != nil || !got.Local {
		t.Errorf("active = %+v, %v", got, err)
	}
}
