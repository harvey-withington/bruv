package bridge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

func TestShellKeepsThisDevicesUIPreferences(t *testing.T) {
	data := datadir.At(t.TempDir())
	ui, err := settings.OpenUI(data)
	if err != nil {
		t.Fatal(err)
	}
	shell := &Shell{ui: ui}

	got, err := shell.GetUIPreferences()
	if err != nil || got.Theme != "dark" || got.SidebarWidth != 260 || got.DocumentLayouts == nil {
		t.Fatalf("defaults = %+v, %v", got, err)
	}
	theme, width := "light", 320
	got, err = shell.UpdateUIPreferences(settings.UIPreferencesEdit{Theme: &theme, SidebarWidth: &width})
	if err != nil || got.Theme != "light" || got.SidebarWidth != 320 || got.Locale != "en" {
		t.Fatalf("saved = %+v, %v", got, err)
	}
	// In this device's own zone, not the server's.
	if _, err := os.Stat(filepath.Join(data.Root(), "clientdata", "ui_preferences.json")); err != nil {
		t.Errorf("ui_preferences.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(data.Root(), "preferences.json")); !os.IsNotExist(err) {
		t.Errorf("the server's preferences.json was written (%v)", err)
	}
	if reread, _ := shell.GetUIPreferences(); reread.Theme != "light" {
		t.Errorf("reread = %+v", reread)
	}

	bad := "sepia"
	if _, err := shell.UpdateUIPreferences(settings.UIPreferencesEdit{Theme: &bad}); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("err = %v, want invalid", err)
	}
}
