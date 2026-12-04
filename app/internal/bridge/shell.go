package bridge

import "github.com/harvey-withington/bruv-2.0/app/internal/settings"

// Shell is what only the desktop app can do for its window: things that
// need this device rather than the server. It is bound to the frontend as
// window.go.bridge.Shell, and like the API types in internal/app its
// exported methods are part of the generated contract.
type Shell struct {
	local LocalServer
	ui    *settings.UIStore
}

// LocalServer is how the desktop window reaches the app's own server.
type LocalServer struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// GetLocalServer returns the address and token of the server inside this
// desktop app.
func (s *Shell) GetLocalServer() LocalServer {
	return s.local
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
