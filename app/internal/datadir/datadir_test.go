package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestZones(t *testing.T) {
	root := t.TempDir()
	d := At(root)

	server, err := d.Server("chats", "repo-1", "card.messages.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "chats", "repo-1", "card.messages.json"); server != want {
		t.Errorf("Server = %s, want %s", server, want)
	}
	if _, err := os.Stat(filepath.Dir(server)); err != nil {
		t.Errorf("the folder holding a server file should exist: %v", err)
	}

	client, err := d.Client("window.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "clientdata", "window.json"); client != want {
		t.Errorf("Client = %s, want %s", client, want)
	}
	if _, err := os.Stat(filepath.Join(root, "clientdata")); err != nil {
		t.Errorf("the client zone should exist: %v", err)
	}
}

func TestDefault(t *testing.T) {
	t.Setenv(EnvOverride, "")
	d, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(d.Root()) != folderName {
		t.Errorf("Default = %s, want a folder named %s", d.Root(), folderName)
	}

	override := t.TempDir()
	t.Setenv(EnvOverride, override)
	if d, _ := Default(); d.Root() != override {
		t.Errorf("Default with %s set = %s, want %s", EnvOverride, d.Root(), override)
	}
}
