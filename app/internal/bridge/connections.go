package bridge

import (
	"log/slog"

	"github.com/harvey-withington/bruv/app/internal/connections"
)

// The servers the desktop app can use: its own, inside this process, and
// any other BRUV Server it has been paired with. The window asks which
// one is in use when it loads, and loads again after choosing another.

// ActiveServer is the server the window uses and how it reaches it.
type ActiveServer struct {
	URL   string `json:"url"`
	Token string `json:"token"`
	// Local is true for the app's own server, whose vaults are on this
	// computer.
	Local bool `json:"local"`
	// ConnectionID is the saved server in use; "" for the app's own.
	ConnectionID string `json:"connection_id"`
	// Name is what the saved server is called; "" for the app's own.
	Name string `json:"name"`
	// LocalName is what the app's own server is called, whichever is in
	// use: this computer's name, unless it was given another.
	LocalName string `json:"local_name"`
}

// ConnectionEdit changes a saved server. Nil fields are left alone.
type ConnectionEdit struct {
	Name *string `json:"name,omitempty"`
	// ServerName is what the server says it is called, shown for one the
	// user hasn't named.
	ServerName *string `json:"server_name,omitempty"`
}

// GetActiveServer returns the address and token of the server the window is to use: the saved server that was chosen, else the one inside this desktop app.
func (s *Shell) GetActiveServer() (ActiveServer, error) {
	active, err := s.servers.Active()
	if err != nil {
		return ActiveServer{}, err
	}
	if active == nil {
		return ActiveServer{URL: s.local.URL, Token: s.local.Token, Local: true, LocalName: s.localName()}, nil
	}
	return ActiveServer{URL: active.URL, Token: active.DeviceToken, ConnectionID: active.ID, Name: active.Label(), LocalName: s.localName()}, nil
}

// localName is what the app's own server is called; "" when that can't be
// read, which must not keep the window from its server.
func (s *Shell) localName() string {
	if s.svc == nil {
		return ""
	}
	identity, err := s.svc.Identity()
	if err != nil {
		slog.Warn("couldn't read what this server is called", "error", err)
	}
	return identity.Name
}

// ListConnections lists the other BRUV Servers this desktop app has been paired with, and which is in use. The app's own server is not in the list: it is in use when none is.
func (s *Shell) ListConnections() (connections.ConnectionList, error) {
	return s.servers.List()
}

// CreateConnection saves a server this desktop app has just been paired with, with the token it gave. Paired again with a server already saved, the entry takes the new token.
func (s *Shell) CreateConnection(draft connections.ConnectionDraft) (connections.ConnectionInfo, error) {
	return s.servers.Create(draft)
}

// UpdateConnection renames a saved server, or keeps what it says it is called.
func (s *Shell) UpdateConnection(id string, edit ConnectionEdit) (connections.ConnectionInfo, error) {
	if edit.ServerName != nil {
		if _, err := s.servers.LearnName(id, *edit.ServerName); err != nil {
			return connections.ConnectionInfo{}, err
		}
	}
	if edit.Name == nil {
		return s.servers.Get(id)
	}
	return s.servers.Rename(id, *edit.Name)
}

// DeleteConnection forgets a saved server and the token it gave. The server still lists this device until it is unpaired there. If it was the server in use, the app's own is.
func (s *Shell) DeleteConnection(id string) error {
	return s.servers.Delete(id)
}

// UpdateActiveConnection chooses the server the window uses from its next load: a saved server by its id, or "" for the one inside this desktop app.
func (s *Shell) UpdateActiveConnection(id string) (ActiveServer, error) {
	if err := s.servers.SetActive(id); err != nil {
		return ActiveServer{}, err
	}
	return s.GetActiveServer()
}
