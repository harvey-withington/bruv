package app

import (
	"os"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

func TestAServerIsCalledByItsComputerUntilItIsNamed(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	host, err := os.Hostname()
	if err != nil {
		t.Skip("this computer has no name to read")
	}
	if got := must(api.GetServerIdentity())(t); got != (ServerIdentity{Name: host, Computer: host}) {
		t.Errorf("unnamed = %+v", got)
	}
	must(api.UpdatePreferences(settings.PreferencesEdit{ServerName: ptr("  Home  server ")}))(t)
	if got := must(api.GetServerIdentity())(t); got != (ServerIdentity{Name: "Home server", Computer: host}) {
		t.Errorf("named = %+v", got)
	}
	f.wantSettingsChanged(t, SettingsPreferences)
	must(api.UpdatePreferences(settings.PreferencesEdit{ServerName: ptr(" ")}))(t)
	if got := must(api.GetServerIdentity())(t); got.Name != host {
		t.Errorf("name taken back = %+v", got)
	}
	if _, err := api.UpdatePreferences(settings.PreferencesEdit{ServerName: ptr(strings.Repeat("x", maxServerName+1))}); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a name too long = %v", err)
	}
}
