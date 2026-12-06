package console

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// identityFile is where the console's tokens are kept, in the calling
// user's client zone.
const identityFile = "console.json"

// Identity is the console as one server knows it.
type Identity struct {
	DeviceID    string    `json:"device_id"`
	DeviceName  string    `json:"device_name"`
	DeviceToken string    `json:"device_token"`
	PairedAt    time.Time `json:"paired_at"`
}

// identities is the file: one identity a server, by the server's URL.
type identities struct {
	Servers map[string]Identity `json:"servers"`
}

// Identities are the console's tokens for the servers on this machine.
type Identities struct {
	mu   sync.Mutex
	path string
}

// OpenIdentities is the console's tokens kept in a data folder's client
// zone: the calling user's own (datadir.Default), never the service's.
func OpenIdentities(data datadir.Dir) (*Identities, error) {
	path, err := data.Client(identityFile)
	if err != nil {
		return nil, err
	}
	return &Identities{path: path}, nil
}

func (s *Identities) read() (identities, error) {
	file := identities{Servers: map[string]Identity{}}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		// A file that can't be read costs only a new pairing.
		return identities{Servers: map[string]Identity{}}, nil
	}
	if file.Servers == nil {
		file.Servers = map[string]Identity{}
	}
	return file, nil
}

// Get is the identity kept for a server, if there is one.
func (s *Identities) Get(serverURL string) (Identity, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return Identity{}, false, err
	}
	id, ok := file.Servers[serverURL]
	return id, ok && id.DeviceToken != "", nil
}

// Put keeps the identity for a server, replacing any it had.
func (s *Identities) Put(serverURL string, id Identity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.read()
	if err != nil {
		return err
	}
	file.Servers[serverURL] = id
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	// It holds tokens: this user's alone.
	return fsutil.WriteFileAtomic(s.path, raw, 0o600)
}

// DeviceName is what the console calls itself when it pairs: the
// machine's name and "console" ("RIPPED console").
func DeviceName() string {
	host, _ := os.Hostname()
	host = strings.TrimSpace(host)
	if host == "" {
		return "Console"
	}
	return devices.CleanName(strings.ToUpper(host) + " console")
}
