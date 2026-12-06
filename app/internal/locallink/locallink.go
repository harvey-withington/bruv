// Package locallink has the desktop app use the BRUV Server installed on
// the same computer, paired with no code: the app adds the server to its
// saved servers (internal/connections) with a token of its own from
// /auth/local-pair, as the computer's console pairs (internal/console),
// and uses it.
//
// The installer, installing the app and the server together, leaves a
// marker beside the program (InstallerMarker); each user's app links at
// its first start after that (AtStart), once. `bruv link-local-server`
// does it by hand.
package locallink

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
)

// InstallerMarker is the file the installer leaves beside the program
// when it installs the desktop app and the server together.
const InstallerMarker = "use-local-server"

// linkedFile, in a user's client zone, says their app has linked once:
// from then on which server it uses is theirs to choose.
const linkedFile = "local-server-linked.txt"

// ConnectionName is what the app calls the server on its own computer in
// its list of servers.
const ConnectionName = "BRUV Server on this computer"

// Pairer pairs a program on this computer with the server at a loopback
// URL; console.LocalPair is it.
type Pairer func(ctx context.Context, serverURL, deviceName string) (console.Identity, error)

// Checker says whether a server still knows a token; console.StillPaired
// is it.
type Checker func(ctx context.Context, serverURL, token string) (bool, error)

// Linker links the app with the local server.
type Linker struct {
	Store *connections.Store
	Pair  Pairer
	Check Checker
	// DeviceName is what the app is called on the server.
	DeviceName string
}

// NewLinker is a linker for the app's saved servers.
func NewLinker(store *connections.Store) *Linker {
	return &Linker{Store: store, Pair: console.LocalPair, Check: console.StillPaired, DeviceName: DeviceName()}
}

// DeviceName is what the desktop app is called on the server on its own
// computer: "DEVIANT desktop app".
func DeviceName() string {
	host, _ := os.Hostname()
	host = strings.TrimSpace(host)
	if host == "" {
		return "Desktop app"
	}
	return devices.CleanName(strings.ToUpper(host) + " desktop app")
}

// Link saves the server at serverURL (a loopback address) as one the app
// is paired with, pairing over loopback unless the token saved for it
// still works, and makes it the one in use when use is true. Linking
// again changes nothing but which is in use.
func (l *Linker) Link(ctx context.Context, serverURL string, use bool) (connections.ConnectionInfo, error) {
	saved, ok, err := l.Store.FindURL(serverURL)
	if err != nil {
		return connections.ConnectionInfo{}, err
	}
	var info connections.ConnectionInfo
	if ok {
		paired, err := l.Check(ctx, saved.URL, saved.DeviceToken)
		if err != nil {
			return connections.ConnectionInfo{}, err
		}
		if paired {
			info = connections.ConnectionInfo{ID: saved.ID, Name: saved.Name, URL: saved.URL, AddedAt: saved.AddedAt}
		}
	}
	if info.ID == "" {
		identity, err := l.Pair(ctx, serverURL, l.DeviceName)
		if err != nil {
			return connections.ConnectionInfo{}, err
		}
		name := ConnectionName
		if ok {
			name = saved.Name // keep what the user called it
		}
		if info, err = l.Store.Create(connections.ConnectionDraft{Name: name, URL: serverURL, DeviceToken: identity.DeviceToken}); err != nil {
			return connections.ConnectionInfo{}, err
		}
	}
	if use {
		if err := l.Store.SetActive(info.ID); err != nil {
			return connections.ConnectionInfo{}, err
		}
	}
	return info, nil
}

// Start is what the desktop app needs to link at its start.
type Start struct {
	// ProgramDir is the folder the program is in, where the installer's
	// marker is.
	ProgramDir string
	// Data is the user's own data folder.
	Data datadir.Dir
	// Locate is the URL of the server installed on this computer, ""
	// when there is none.
	Locate func() (string, error)
	// HasOwnVaults is whether the app's own server has vaults already:
	// then the local server is saved, but the app goes on using its own
	// until the user chooses.
	HasOwnVaults bool
}

// AtStart links the app with the server on its computer, the first time
// it starts after an installer that installed both, for each user once.
// It reports whether it linked. A server that isn't running is tried
// again at the next start.
func (l *Linker) AtStart(ctx context.Context, s Start) (bool, error) {
	if _, err := os.Stat(filepath.Join(s.ProgramDir, InstallerMarker)); err != nil {
		return false, nil
	}
	done, err := s.Data.Client(linkedFile)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(done); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	url, err := s.Locate()
	if err != nil || url == "" {
		return false, err
	}
	if err := console.Running(ctx, url); err != nil {
		return false, nil
	}
	if _, err := l.Link(ctx, url, !s.HasOwnVaults); err != nil {
		return false, err
	}
	return true, writeNote(done, url)
}

// writeNote marks a user's app as linked.
func writeNote(path, url string) error {
	note := fmt.Sprintf("Linked with %s on %s\n", url, time.Now().UTC().Format(time.RFC3339))
	return os.WriteFile(path, []byte(note), 0o600)
}

// InstalledURL is the loopback URL of the BRUV Server service installed
// on this computer, or "" when there is none.
func InstalledURL() (string, error) {
	addr, err := daemon.InstalledAddr()
	if err != nil || addr == "" {
		return "", err
	}
	return console.URLForAddr(addr)
}
