package bridge

import (
	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/checkout"
	"github.com/harvey-withington/bruv-2.0/app/internal/connections"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/device"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
	"github.com/harvey-withington/bruv-2.0/app/internal/update"
)

// Shell is what only the desktop app can do for its window: things that
// need this device rather than the server. It is bound to the frontend as
// window.go.bridge.Shell, and like the API types in internal/app its
// exported methods are part of the generated contract.
type Shell struct {
	local localServer
	// servers are the other servers this app has been paired with.
	servers *connections.Store
	// copies are this computer's own copies of workspaces on them.
	copies *checkout.Copies
	ui     *settings.UIStore
	// svc is the service in this process, asked where a vault's files
	// are on this machine.
	svc  *app.Service
	data datadir.Dir
	// pick is the window's dialogs; nil until the window is up.
	pick picker
	// run and check stand in for starting a program and asking the
	// releases page, in tests.
	run   func(device.Command) error
	check func(version string) update.UpdateCheck
}

// localServer is how the desktop window reaches the app's own server.
type localServer struct {
	URL   string
	Token string
}

// GetUIPreferences returns this device's own presentation settings:
// theme, language, layout. Each device keeps its own, whichever server
// it talks to; a browser without a shell keeps them in its own storage.
func (s *Shell) GetUIPreferences() (settings.UIPreferences, error) {
	return s.ui.Get()
}

// UpdateUIPreferences changes this device's presentation settings and
// returns them as saved.
func (s *Shell) UpdateUIPreferences(edit settings.UIPreferencesEdit) (settings.UIPreferences, error) {
	return s.ui.Update(edit)
}
