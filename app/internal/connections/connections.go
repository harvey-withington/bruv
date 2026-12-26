// Package connections keeps the other BRUV Servers a desktop app has been
// paired with, and which of them it is using. The app's own server is
// never in the list: it is what is used when no other is chosen.
//
// They are this device's own (clientdata/connections.json, in the shape
// BRUV 1.0 used): which servers a machine knows is about the machine, not
// about any vault.
package connections

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

const fileName = "connections.json"

// Connection is a server this device is paired with, token and all. It
// stays in this package and the shell: what the window is told is a
// ConnectionInfo, and the token of the one in use.
type Connection struct {
	ID string `json:"id"`
	// Name is what this device calls it: the address's host until the
	// user names it.
	Name string `json:"name"`
	// ServerName is what the server calls itself, as last told. It is
	// shown while the user hasn't given a name of their own.
	ServerName string `json:"server_name,omitempty"`
	// URL is the server's address, with no slash at the end.
	URL string `json:"url"`
	// DeviceToken is what the server gave this device when it was paired.
	DeviceToken string    `json:"device_token"`
	AddedAt     time.Time `json:"added_at"`
}

// ConnectionInfo is a connection as the window lists it.
type ConnectionInfo struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	URL     string    `json:"url"`
	AddedAt time.Time `json:"added_at"`
}

// ConnectionList is the servers this device knows and the one in use.
type ConnectionList struct {
	// Active is the id of the connection in use; "" is the app's own server.
	Active      string           `json:"active"`
	Connections []ConnectionInfo `json:"connections"`
}

// ConnectionDraft is a server this device has just been paired with.
type ConnectionDraft struct {
	// Name is what to call it; empty, it is called by its host.
	Name        string `json:"name"`
	URL         string `json:"url"`
	DeviceToken string `json:"device_token"`
}

// stored is the file.
type stored struct {
	Active      string       `json:"active"`
	Connections []Connection `json:"connections"`
}

// Store is the connections file.
type Store struct {
	mu   sync.Mutex
	path string
	now  func() time.Time
}

// Open is the connections kept in the data folder's client zone.
func Open(data datadir.Dir) (*Store, error) {
	path, err := data.Client(fileName)
	if err != nil {
		return nil, err
	}
	return &Store{path: path, now: time.Now}, nil
}

func (s *Store) read() (stored, error) {
	var file stored
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return stored{}, core.Errorf(core.ErrInternal, "the list of servers (%s) can't be read: %v", s.path, err)
	}
	// An active id nothing answers to is the app's own server.
	if file.Active != "" && file.find(file.Active) < 0 {
		file.Active = ""
	}
	return file, nil
}

func (s *Store) write(file stored) error {
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	// It holds tokens: this user's alone.
	return fsutil.WriteFileAtomic(s.path, raw, 0o600)
}

func (f stored) find(id string) int {
	return slices.IndexFunc(f.Connections, func(c Connection) bool { return c.ID == id })
}

func info(c Connection) ConnectionInfo {
	return ConnectionInfo{ID: c.ID, Name: c.Label(), URL: c.URL, AddedAt: c.AddedAt}
}

// Label is what to call the server: the name the user gave it here, else
// the server's own, else its host.
func (c Connection) Label() string {
	if c.ServerName != "" && (c.Name == "" || c.Name == hostOf(c.URL)) {
		return c.ServerName
	}
	return c.Name
}

func hostOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

// List returns the servers this device knows, in the order they were
// added, and which is in use.
func (s *Store) List() (ConnectionList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return ConnectionList{}, err
	}
	list := ConnectionList{Active: file.Active, Connections: make([]ConnectionInfo, 0, len(file.Connections))}
	for _, c := range file.Connections {
		list.Connections = append(list.Connections, info(c))
	}
	return list, nil
}

// Active returns the connection in use, or nil when it is the app's own
// server.
func (s *Store) Active() (*Connection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil || file.Active == "" {
		return nil, err
	}
	c := file.Connections[file.find(file.Active)]
	return &c, nil
}

// Get returns one saved server.
func (s *Store) Get(id string) (ConnectionInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return ConnectionInfo{}, err
	}
	i := file.find(id)
	if i < 0 {
		return ConnectionInfo{}, noSuch(id)
	}
	return info(file.Connections[i]), nil
}

// Connection returns one saved server, token and all.
func (s *Store) Connection(id string) (Connection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return Connection{}, err
	}
	i := file.find(id)
	if i < 0 {
		return Connection{}, noSuch(id)
	}
	return file.Connections[i], nil
}

// FindURL is the saved server at an address, token and all, if there is
// one.
func (s *Store) FindURL(address string) (Connection, bool, error) {
	address, err := CleanURL(address)
	if err != nil {
		return Connection{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return Connection{}, false, err
	}
	i := slices.IndexFunc(file.Connections, func(c Connection) bool { return c.URL == address })
	if i < 0 {
		return Connection{}, false, nil
	}
	return file.Connections[i], true, nil
}

// CleanURL is a server's address as it is kept: http or https, a host,
// and no path, query or slash at the end.
func CleanURL(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", core.Errorf(core.ErrInvalid, "a server needs an address")
	}
	if !strings.Contains(text, "://") {
		text = "http://" + text // what BRUV Server speaks unless something in front adds HTTPS
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", core.Errorf(core.ErrInvalid, "%q isn't a server's address: it looks like http://host:9870", raw)
	}
	if strings.Trim(parsed.Path, "/") != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return "", core.Errorf(core.ErrInvalid, "a server's address is only its host and port, as in http://host:9870")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

// Create adds a server this device has been paired with. Paired again
// with one it already has (its token was revoked, say), the entry takes
// the new token and keeps its id and name.
func (s *Store) Create(draft ConnectionDraft) (ConnectionInfo, error) {
	address, err := CleanURL(draft.URL)
	if err != nil {
		return ConnectionInfo{}, err
	}
	token := strings.TrimSpace(draft.DeviceToken)
	if token == "" {
		return ConnectionInfo{}, core.Errorf(core.ErrInvalid, "a server needs the token it gave this device")
	}
	name := strings.TrimSpace(draft.Name)

	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return ConnectionInfo{}, err
	}
	i := slices.IndexFunc(file.Connections, func(c Connection) bool { return c.URL == address })
	if i < 0 {
		if name == "" {
			name = hostOf(address)
		}
		file.Connections = append(file.Connections, Connection{ID: uuid.NewString(), Name: name, URL: address, AddedAt: s.now().UTC()})
		i = len(file.Connections) - 1
	} else if name != "" {
		file.Connections[i].Name = name
	}
	file.Connections[i].DeviceToken = token
	return info(file.Connections[i]), s.write(file)
}

// Rename changes what a server is called.
func (s *Store) Rename(id, name string) (ConnectionInfo, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return ConnectionInfo{}, core.Errorf(core.ErrInvalid, "a server needs a name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return ConnectionInfo{}, err
	}
	i := file.find(id)
	if i < 0 {
		return ConnectionInfo{}, noSuch(id)
	}
	file.Connections[i].Name = name
	return info(file.Connections[i]), s.write(file)
}

// LearnName keeps what a server calls itself, and returns the server as it
// is now called here: a name the user gave it stays.
func (s *Store) LearnName(id, name string) (ConnectionInfo, error) {
	name = strings.TrimSpace(name)
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return ConnectionInfo{}, err
	}
	i := file.find(id)
	if i < 0 {
		return ConnectionInfo{}, noSuch(id)
	}
	if file.Connections[i].ServerName == name {
		return info(file.Connections[i]), nil
	}
	file.Connections[i].ServerName = name
	return info(file.Connections[i]), s.write(file)
}

// Delete forgets a server and the token it gave. If it was the one in
// use, the app's own server is.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return err
	}
	i := file.find(id)
	if i < 0 {
		return noSuch(id)
	}
	file.Connections = slices.Delete(file.Connections, i, i+1)
	if file.Active == id {
		file.Active = ""
	}
	return s.write(file)
}

// SetActive chooses the server to use; "" is the app's own.
func (s *Store) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return err
	}
	if id != "" && file.find(id) < 0 {
		return noSuch(id)
	}
	if file.Active == id {
		return nil
	}
	file.Active = id
	return s.write(file)
}

func noSuch(id string) error {
	return core.Errorf(core.ErrNotFound, "no server with id %q", id)
}
