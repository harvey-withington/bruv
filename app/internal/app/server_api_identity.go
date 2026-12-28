package app

import (
	"os"
	"strings"
)

// maxServerName is how long a server's name may be: it stands in
// sentences and on the sidebar's chip.
const maxServerName = 40

// ServerIdentity is what this server is called, so that every device says
// which computer it means by the same name.
type ServerIdentity struct {
	// Name is the name chosen for it (settings.Preferences.ServerName),
	// else its computer's.
	Name string `json:"name"`
	// Computer is its computer's own name; "" where that can't be read.
	Computer string `json:"computer"`
}

// GetServerIdentity returns what this server is called and the name of the computer it runs on.
func (a *ServerAPI) GetServerIdentity() (ServerIdentity, error) {
	return a.svc.Identity()
}

// Identity is what this server is called.
func (s *Service) Identity() (ServerIdentity, error) {
	host, _ := os.Hostname()
	host = strings.TrimSpace(host)
	prefs, err := s.settings.Preferences()
	if err != nil {
		return ServerIdentity{}, err
	}
	name := prefs.ServerName
	if name == "" {
		name = host
	}
	return ServerIdentity{Name: name, Computer: host}, nil
}

// Name is what this server is called; "" when that can't be read.
func (s *Service) Name() string {
	identity, err := s.Identity()
	if err != nil {
		return ""
	}
	return identity.Name
}
