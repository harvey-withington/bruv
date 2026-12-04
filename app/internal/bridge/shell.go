package bridge

// Shell is what only the desktop app can do for its window: things that
// need this device rather than the server. It is bound to the frontend as
// window.go.bridge.Shell, and like the API types in internal/app its
// exported methods are part of the generated contract.
type Shell struct {
	local LocalServer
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
