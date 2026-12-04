package app

// ServerAPI is what a client can ask of the machine BRUV runs on, before
// and apart from any vault.
type ServerAPI struct {
	svc *Service
}

// BuildInfo says which BRUV answered.
type BuildInfo struct {
	Version string `json:"version"`
	// Desktop is true for the desktop app's own server, false for a
	// headless BRUV Server.
	Desktop bool `json:"desktop"`
}

// GetBuildInfo reports the version of the BRUV that answered.
func (a *ServerAPI) GetBuildInfo() BuildInfo {
	return a.svc.build
}
