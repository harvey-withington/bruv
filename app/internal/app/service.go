// Package app is BRUV's service layer: everything a UI can ask for. Its
// API types are the contract; their exported methods are what the
// transports offer and what the TypeScript client is generated from
// (internal/contract), so nothing else may be exported on them.
package app

// Version is stamped by the build (-ldflags -X); "dev" otherwise.
var Version = "dev"

// Service owns the app's state. The API types are views onto it.
type Service struct {
	build BuildInfo
}

// Options are what a host (the desktop bridge, the headless server) knows
// about itself.
type Options struct {
	// Desktop is true when the service runs inside the desktop app.
	Desktop bool
}

// New starts the service.
func New(opts Options) *Service {
	return &Service{build: BuildInfo{Version: Version, Desktop: opts.Desktop}}
}

// Server is the per-machine API.
func (s *Service) Server() *ServerAPI { return &ServerAPI{svc: s} }
