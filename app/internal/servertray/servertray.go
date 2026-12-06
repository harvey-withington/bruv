// Package servertray is BRUV Server's icon in the Windows tray: where it
// stands, Start / Stop / Restart, Open BRUV, Pair a phone…, and Allow or
// Deny for each device waiting to pair. It runs as `bruv tray` beside a
// server installed without the desktop app, and the desktop app's own
// tray carries the same items when a server is installed on its
// computer.
//
// It controls the service only with the rights the install gave the
// signed-in user (daemon), and talks to the server as the computer's
// console (console): no administrator, no code and no token.
//
// This file is what the menu shows, worked out from where things stand;
// monitor.go keeps that current, and tray_windows.go is the menu itself.
package servertray

import (
	"errors"
	"fmt"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/signin"
)

// The tray's own words, as the desktop app's tray keeps its own: they are
// shown outside any window, so outside the frontend's strings.
const (
	trayTitle   = "BRUV Server"
	trayTooltip = "BRUV Server"

	statusRunning      = "BRUV Server: running on %s · %s"
	statusRunningBare  = "BRUV Server: running on %s"
	statusStarting     = "BRUV Server: starting…"
	statusStopping     = "BRUV Server: stopping…"
	statusStopped      = "BRUV Server: stopped"
	statusNotInstalled = "BRUV Server: not installed"
	statusUnknown      = "BRUV Server: can't tell whether it's running"

	itemStart       = "Start"
	itemStartHint   = "Start BRUV Server"
	itemStop        = "Stop"
	itemStopHint    = "Stop BRUV Server: devices can't reach your vaults until it is started again"
	itemRestart     = "Restart"
	itemRestartHint = "Stop BRUV Server and start it again"
	itemOpen        = "Open BRUV"
	itemOpenHint    = "Open BRUV Server's own page in your browser"
	itemPair        = "Pair a phone…"
	itemPairHint    = "Show a code in your browser for a phone, a tablet or another computer to pair with"
	itemAllow       = "Allow %s"
	itemAllowHint   = "Let %s use BRUV Server"
	itemDeny        = "Deny %s"
	itemDenyHint    = "Turn %s away"
	itemMoreOne     = "1 more device is waiting: answer it in BRUV"
	itemMore        = "%d more devices are waiting: answer them in BRUV"
	itemLogs        = "Open logs folder"
	itemLogsHint    = "BRUV Server's logs, a file a day"
	itemData        = "Open data folder"
	itemDataHint    = "Where BRUV Server keeps its settings, its list of vaults and its logs"
	itemQuit        = "Quit tray"
	itemQuitHint    = "Close this icon. BRUV Server keeps running."

	notifyWaiting     = "%s wants to pair with BRUV"
	notifyWaitingBody = "Allow it, or deny it, from the BRUV Server icon in the tray."
	notifyFailed      = "BRUV Server"

	failStart   = "Couldn't start BRUV Server: %v"
	failStop    = "Couldn't stop BRUV Server: %v"
	failRestart = "Couldn't restart BRUV Server: %v"
	failAllow   = "Couldn't allow %s: %v"
	failDeny    = "Couldn't deny %s: %v"
	failOpen    = "Couldn't open %s: %v"
	whatPage    = "BRUV Server's page"
	whatLogs    = "BRUV Server's logs folder"
	whatData    = "BRUV Server's data folder"
)

// runValue names BRUV 2's tray in the user's Run key, beside anything of
// BRUV 1.0's.
const runValue = "BRUV Server 2 tray"

// startAtSignIn has the tray start, as `program tray`, when the user
// signed in at this screen next signs in.
func startAtSignIn(program string) error {
	if err := signin.Register(runValue, program, "tray"); err != nil {
		if errors.Is(err, signin.ErrUnsupported) {
			return ErrWindowsOnly
		}
		return err
	}
	return nil
}

// ErrWindowsOnly is `bruv tray` anywhere else: there is no tray to show
// BRUV Server in there yet; `bruv service start|stop|status` and `bruv
// pair` do what it does.
var ErrWindowsOnly = errors.New("the tray is Windows-only: use bruv service start|stop|status and bruv pair")

// errNotInstalled is what there is to open with no server installed.
var errNotInstalled = errors.New("BRUV Server isn't installed on this computer")

// requestSlots is how many waiting devices the menu names; any more are
// counted, to be answered in BRUV.
const requestSlots = 5

// PairPath is where on the server's own page the browser is sent to pair
// a device: Settings, Devices, with a code open (the frontend's
// lib/route.svelte.ts reads it).
const PairPath = "/#/settings/devices/pair"

// Snapshot is where things stand.
type Snapshot struct {
	Service daemon.ServiceState
	// Unknown is true when the service manager couldn't be asked.
	Unknown bool
	// Address is where devices reach the server, as far as the tray
	// knows: the "Address devices use" setting, else the address it
	// calls the server at. "" until the server has answered.
	Address string
	// Version is the server's, "" until it has answered.
	Version string
	// Requests are the devices waiting to be allowed.
	Requests []devices.PairingRequest
}

// Menu is what the menu shows.
type Menu struct {
	Status string
	// Whether each item can be used.
	Start, Stop, Restart, Open, Pair bool
	// Requests are the Allow and Deny items, one pair a waiting device.
	Requests []RequestItem
	// More counts the waiting devices beyond those; "" when there are none.
	More string
}

// RequestItem is a waiting device's pair of items.
type RequestItem struct {
	ID, Name    string
	Allow, Deny string
}

// MenuFor is the menu for where things stand.
func MenuFor(s Snapshot) Menu {
	m := Menu{Status: status(s)}
	if s.Unknown {
		// Let each be tried: the service manager says why it can't.
		m.Start, m.Stop, m.Restart = true, true, true
		return m
	}
	switch s.Service {
	case daemon.Stopped:
		m.Start = true
	case daemon.Running:
		m.Stop, m.Restart, m.Open, m.Pair = true, true, true, true
		for i, r := range s.Requests {
			if i == requestSlots {
				m.More = more(len(s.Requests) - requestSlots)
				break
			}
			m.Requests = append(m.Requests, RequestItem{ID: r.ID, Name: r.Name, Allow: fmt.Sprintf(itemAllow, r.Name), Deny: fmt.Sprintf(itemDeny, r.Name)})
		}
	}
	return m
}

func status(s Snapshot) string {
	if s.Unknown {
		return statusUnknown
	}
	switch s.Service {
	case daemon.Running:
		switch {
		case s.Address != "" && s.Version != "":
			return fmt.Sprintf(statusRunning, s.Address, s.Version)
		case s.Address != "":
			return fmt.Sprintf(statusRunningBare, s.Address)
		}
		return fmt.Sprintf(statusRunningBare, "this computer")
	case daemon.Starting:
		return statusStarting
	case daemon.Stopping:
		return statusStopping
	case daemon.Stopped:
		return statusStopped
	}
	return statusNotInstalled
}

func more(n int) string {
	if n == 1 {
		return itemMoreOne
	}
	return fmt.Sprintf(itemMore, n)
}

// displayAddress is an address as the status line shows it: plain HTTP
// needs no saying.
func displayAddress(address string) string {
	return strings.TrimSuffix(strings.TrimPrefix(address, "http://"), "/")
}

// PairURL is where the browser is sent to pair a device with the server
// at serverURL.
func PairURL(serverURL string) string {
	return strings.TrimRight(serverURL, "/") + PairPath
}

// arrivals are the requests in now that weren't in before: the ones to
// tell of.
func arrivals(before, now []devices.PairingRequest) []devices.PairingRequest {
	seen := make(map[string]bool, len(before))
	for _, r := range before {
		seen[r.ID] = true
	}
	var out []devices.PairingRequest
	for _, r := range now {
		if !seen[r.ID] {
			out = append(out, r)
		}
	}
	return out
}
