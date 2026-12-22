// Package pairwin is BRUV Server's pairing window: a window of its own on
// the server's computer that shows a pairing code, its link and the link
// as a QR code, and asks whether to allow the device that uses it, with
// no browser and no BRUV app. The tray's Pair a phone… opens it, as does
// `bruv-server tray pair` (the Start menu's Pair a device).
//
// Like `pair` it talks to the running server as this computer's console
// (package console): being on the server's computer is the permission.
//
// This file is what the window does, worked out apart from Windows so it
// can be tested; window_windows.go is the window itself.
package pairwin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// The window's own words: it is shown outside any BRUV page, so outside
// the frontend's strings, as the tray's are.
const (
	title         = "Pair a device with BRUV Server"
	labelAddress  = "Address the new device opens:"
	labelRemember = "Remember this address"
	labelShow     = "Show code"
	labelNewCode  = "New code"
	labelOrType   = "Or open BRUV on the new device, choose to pair with a code, and type:"
	labelAllow    = "Allow"
	labelDeny     = "Turn away"
	labelClose    = "Close"

	sayConnecting = "Reaching BRUV Server…"
	sayChoose     = "Choose or type the address the new device opens, then Show code."
	sayNoAddress  = "BRUV can't see an address another device could use: this server listens on this computer only. Type one (an https one in front of BRUV, say), or show a code to type in."
	sayWaiting    = "Scan the code on the new device, or open the link. The code works once, until %s. Waiting for the device…"
	sayAsk        = "Allow %s (from %s) to use BRUV Server?"
	sayPaired     = "%s is paired. Close this window, or show a new code for another device."
	sayDenied     = "%s was turned away."
	sayExpired    = "The code ran out before a device used it. Show a new one."
	sayFailed     = "Couldn't pair a device: %v"
	sayNotRunning = "BRUV Server isn't running. Start it from its icon in the tray, then try again."
	fromHere      = "this computer"
)

// server is what the window asks of the running server; console.Client
// is it.
type server interface {
	GetPreferences(ctx context.Context) (settings.Preferences, error)
	UpdatePreferences(ctx context.Context, edit settings.PreferencesEdit) (settings.Preferences, error)
	ListDeviceAddresses(ctx context.Context) ([]app.DeviceAddress, error)
	CreatePairing(ctx context.Context, address string) (devices.Pairing, error)
	DeletePairing(ctx context.Context) error
	ListPairingRequests(ctx context.Context) ([]devices.PairingRequest, error)
	ApplyPairingRequest(ctx context.Context, id string) (devices.Device, error)
	DeletePairingRequest(ctx context.Context, id string) error
	Watch(ctx context.Context, topics ...string) <-chan struct{}
}

// view is the window as the flow sees it. Each call replaces what the
// window shows of that part.
type view interface {
	// addresses fills the address box: the choices, the one in the box,
	// and whether Remember starts ticked.
	addresses(choices []string, chosen string, remember bool)
	// code shows a pairing code, with its link and the link's QR code
	// (nil, with no link); a zero pairing clears them.
	code(pairing devices.Pairing, qr [][]bool)
	// say is the status line.
	say(text string)
	// asking shows or hides Allow and Turn away.
	asking(on bool)
	// busy disables Show code while a call is out.
	busy(on bool)
}

// Event is something done in the window.
type Event struct {
	Kind EventKind
	// Address is the address box's text, for ShowCode.
	Address string
	// Remember is whether Remember is ticked, for ShowCode.
	Remember bool
}

// EventKind is which.
type EventKind int

const (
	ShowCode EventKind = iota
	Allow
	Deny
	Closed
)

// flow is one pairing window's work: it runs until the window closes.
type flow struct {
	view    view
	connect func(ctx context.Context) (server, error)
	events  <-chan Event
	now     func() time.Time
	// patience is how long a server that isn't running yet (just started
	// by the installer, say) is waited for.
	patience time.Duration

	client  server
	pairing devices.Pairing
	request *devices.PairingRequest
	expired <-chan time.Time
}

// connectConsole is the server at url ("" for the installed one), as
// this computer's console.
func connectConsole(url string) func(ctx context.Context) (server, error) {
	return func(ctx context.Context) (server, error) {
		url, err := console.Locate(url, daemon.InstalledAddr)
		if err != nil {
			return nil, err
		}
		data, err := datadir.Default()
		if err != nil {
			return nil, err
		}
		return console.Connect(ctx, data, url)
	}
}

// run does the window's work until it is closed or ctx ends; the code
// still open is closed then, and a device still asking turned away.
func (f *flow) run(ctx context.Context) {
	defer f.tidy()
	f.view.say(sayConnecting)
	client, err := f.reach(ctx)
	if errors.Is(err, errClosed) {
		return
	}
	if err != nil {
		f.fail(err)
		f.waitForClose(ctx)
		return
	}
	f.client = client
	watching, stop := context.WithCancel(ctx)
	defer stop()
	changes := f.client.Watch(watching, devices.TopicPairingChanged)

	saved, err := f.chooseAddress(ctx)
	if err != nil {
		f.fail(err)
	} else if saved {
		// The address is settled: the code can come straight away.
		f.showCode(ctx, Event{Kind: ShowCode})
	}
	for {
		select {
		case <-ctx.Done():
			return
		case e, open := <-f.events:
			if !open || e.Kind == Closed {
				return
			}
			f.handle(ctx, e)
		case <-f.expired:
			f.expired = nil
			f.pairing = devices.Pairing{}
			f.view.code(devices.Pairing{}, nil)
			f.view.say(sayExpired)
		case _, open := <-changes:
			if !open {
				changes = nil
				continue
			}
			f.lookForRequest(ctx)
		}
	}
}

// errClosed is the window closed while the server was being waited for.
var errClosed = errors.New("the window was closed")

// reach connects to the server, waiting a while for one that isn't
// running yet.
func (f *flow) reach(ctx context.Context) (server, error) {
	deadline := f.now().Add(f.patience)
	for {
		client, err := f.connect(ctx)
		if err == nil || !errors.Is(err, console.ErrNotRunning) || !f.now().Before(deadline) {
			return client, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case e, open := <-f.events:
			if !open || e.Kind == Closed {
				return nil, errClosed
			}
		case <-time.After(time.Second):
		}
	}
}

// waitForClose keeps the window, saying what went wrong, until it is
// closed.
func (f *flow) waitForClose(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case e, open := <-f.events:
			if !open || e.Kind == Closed {
				return
			}
		}
	}
}

// chooseAddress fills the address box. saved is true when the server's
// "Address devices use" setting is set, so a code needs no choosing.
func (f *flow) chooseAddress(ctx context.Context) (saved bool, err error) {
	prefs, err := f.client.GetPreferences(ctx)
	if err != nil {
		return false, err
	}
	found, err := f.client.ListDeviceAddresses(ctx)
	if err != nil {
		return false, err
	}
	choices := make([]string, 0, len(found))
	for _, a := range found {
		choices = append(choices, a.URL)
	}
	if prefs.DeviceAddress != "" {
		f.view.addresses(choices, prefs.DeviceAddress, true)
		return true, nil
	}
	chosen := ""
	if len(choices) > 0 {
		chosen = choices[0]
		f.view.say(sayChoose)
	} else {
		f.view.say(sayNoAddress)
	}
	f.view.addresses(choices, chosen, true)
	return false, nil
}

func (f *flow) handle(ctx context.Context, e Event) {
	switch e.Kind {
	case ShowCode:
		f.showCode(ctx, e)
	case Allow, Deny:
		f.answer(ctx, e.Kind == Allow)
	}
}

// showCode opens a new code on the address in the box, saving it first
// when Remember is ticked. An empty box is a code with no link.
func (f *flow) showCode(ctx context.Context, e Event) {
	f.view.busy(true)
	defer f.view.busy(false)
	address := strings.TrimSpace(e.Address)
	if address != "" {
		if !strings.Contains(address, "://") {
			address = "http://" + address
		}
		clean, err := devices.CleanAddress(address)
		if err != nil {
			f.fail(err)
			return
		}
		address = clean
		if e.Remember {
			if _, err := f.client.UpdatePreferences(ctx, settings.PreferencesEdit{DeviceAddress: &address}); err != nil {
				f.fail(err)
				return
			}
		}
	}
	f.turnAwayAsking(ctx)
	pairing, err := f.client.CreatePairing(ctx, address)
	if err != nil {
		f.fail(err)
		return
	}
	f.pairing = pairing
	f.view.code(pairing, qrFor(pairing.URL))
	f.view.say(fmt.Sprintf(sayWaiting, pairing.ExpiresAt.Local().Format("15:04")))
	f.expired = time.After(pairing.ExpiresAt.Sub(f.now()))
}

// qrFor is a link as a QR code's modules, true for dark; nil with no
// link.
func qrFor(link string) [][]bool {
	if link == "" {
		return nil
	}
	qr, err := qrcode.New(link, qrcode.Low)
	if err != nil {
		return nil
	}
	return qr.Bitmap()
}

// lookForRequest asks the window's question once a device has used the
// code.
func (f *flow) lookForRequest(ctx context.Context) {
	if f.pairing.Code == "" || f.request != nil {
		return
	}
	waiting, err := f.client.ListPairingRequests(ctx)
	if err != nil {
		f.fail(err)
		return
	}
	if len(waiting) == 0 {
		return
	}
	// The code works once: this is the device that used it.
	r := waiting[0]
	f.request = &r
	f.expired = nil
	from := r.Address
	if r.Local {
		from = fromHere
	}
	// The code is spent: the question takes its place.
	f.view.code(devices.Pairing{}, nil)
	f.view.say(fmt.Sprintf(sayAsk, r.Label(), from))
	f.view.asking(true)
}

// answer allows or turns away the device that is asking.
func (f *flow) answer(ctx context.Context, allow bool) {
	r := f.request
	if r == nil {
		return
	}
	f.request = nil
	f.pairing = devices.Pairing{}
	f.view.asking(false)
	f.view.code(devices.Pairing{}, nil)
	if !allow {
		if err := f.client.DeletePairingRequest(ctx, r.ID); err != nil {
			f.fail(err)
			return
		}
		f.view.say(fmt.Sprintf(sayDenied, r.Name))
		return
	}
	device, err := f.client.ApplyPairingRequest(ctx, r.ID)
	if err != nil {
		f.fail(err)
		return
	}
	f.view.say(fmt.Sprintf(sayPaired, device.Name))
}

// turnAwayAsking turns away a device still asking, before a new code.
func (f *flow) turnAwayAsking(ctx context.Context) {
	if f.request == nil {
		return
	}
	_ = f.client.DeletePairingRequest(ctx, f.request.ID)
	f.request = nil
	f.view.asking(false)
}

// tidy closes the open code and turns away a device still asking, as
// the window closes.
func (f *flow) tidy() {
	if f.client == nil || (f.pairing.Code == "" && f.request == nil) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if f.pairing.Code != "" {
		_ = f.client.DeletePairing(ctx)
	}
	if f.request != nil {
		_ = f.client.DeletePairingRequest(ctx, f.request.ID)
	}
}

func (f *flow) fail(err error) {
	if errors.Is(err, console.ErrNotRunning) {
		f.view.say(sayNotRunning)
		return
	}
	f.view.say(fmt.Sprintf(sayFailed, err))
}
