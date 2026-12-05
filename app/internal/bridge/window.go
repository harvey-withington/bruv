package bridge

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// The window's size and place, remembered between runs. They are this
// device's own (its screens are), so they live in the client zone.

const (
	boundsFile = "window.json"
	// The size the window opens at the first time.
	defaultWidth, defaultHeight = 1280, 800
	// A remembered size smaller than this is a mistake, not a choice.
	minUsable = 200
	// At least this much of the window must be somewhere on the desktop
	// for its place to be restored.
	minVisible = 100
	// How often the window is looked at for a change to remember, so a
	// run that is killed still leaves its place behind.
	rememberEvery = 3 * time.Second
)

// bounds is where the window was. While it is maximised the size and
// place are those it had before, so restoring it goes back to them.
type bounds struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// boundsStore keeps the bounds on disk.
type boundsStore struct {
	path string
}

func openBounds(data datadir.Dir) (boundsStore, error) {
	path, err := data.Client(boundsFile)
	return boundsStore{path: path}, err
}

// load is the remembered bounds, or nil when there are none worth using.
func (s boundsStore) load() *bounds {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return nil
	}
	var b bounds
	if json.Unmarshal(raw, &b) != nil || b.Width < minUsable || b.Height < minUsable {
		return nil
	}
	return &b
}

func (s boundsStore) save(b bounds) error {
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(s.path, raw, 0o644)
}

// extent is the size of one screen.
type extent struct {
	width, height int
}

// frame is the window as its keeper drives it: Wails in the app, a fake
// in tests.
type frame interface {
	size() (width, height int)
	position() (x, y int)
	maximised() bool
	minimised() bool
	setSize(width, height int)
	setPosition(x, y int)
	maximise()
	show()
	screens() []extent
}

// keeper restores the window to where it was and remembers where it is.
type keeper struct {
	store boundsStore
	win   frame

	mu       sync.Mutex
	saved    *bounds // what is on disk
	restored bool
	// tray starts the app with no window, in the tray: how the updater
	// brings it back (update.TrayFlag).
	tray bool
}

func newKeeper(store boundsStore) *keeper {
	return &keeper{store: store, saved: store.load()}
}

// opening is the size to open the window at, and whether it should start
// hidden: one with a place to go back to is shown only once it is there,
// so it never jumps.
func (k *keeper) opening() (width, height int, hidden bool) {
	if k.saved == nil {
		return defaultWidth, defaultHeight, k.tray
	}
	return k.saved.Width, k.saved.Height, true
}

// restore puts the window where it was and shows it. Only the first call
// does anything: the page being ready is told again at every reload.
func (k *keeper) restore(win frame) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.restored {
		return
	}
	k.restored = true
	k.win = win
	if b := k.saved; b != nil {
		win.setSize(b.Width, b.Height)
		if onDesktop(*b, win.screens()) {
			win.setPosition(b.X, b.Y)
		}
		if b.Maximised {
			win.maximise()
		}
	}
	if !k.tray {
		win.show()
	}
}

// onDesktop reports whether enough of the window would be on some screen
// for its place to be worth restoring. Screens are known by size alone,
// so this allows any arrangement of them and catches only a place no
// arrangement could show: one left by a screen that is gone.
func onDesktop(b bounds, screens []extent) bool {
	var width, height int
	for _, screen := range screens {
		width += screen.width
		height += screen.height
	}
	if width == 0 || height == 0 {
		return true // nothing is known: trust what was saved
	}
	return b.X+b.Width >= minVisible-width && b.X <= width-minVisible &&
		b.Y+b.Height >= minVisible-height && b.Y <= height-minVisible
}

// remember saves where the window is, if that changed. A minimised window
// is nowhere worth remembering.
func (k *keeper) remember() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.win == nil || k.win.minimised() {
		return
	}
	now := bounds{Maximised: k.win.maximised()}
	if now.Maximised && k.saved != nil {
		// Keep the size and place to go back to.
		now.X, now.Y, now.Width, now.Height = k.saved.X, k.saved.Y, k.saved.Width, k.saved.Height
	} else {
		now.X, now.Y = k.win.position()
		now.Width, now.Height = k.win.size()
	}
	if now.Width < minUsable || now.Height < minUsable || (k.saved != nil && *k.saved == now) {
		return
	}
	if k.store.save(now) == nil {
		k.saved = &now
	}
}

// watch remembers the window's place every few seconds until ctx ends.
func (k *keeper) watch(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			k.remember()
		}
	}
}

// appWindow is the window as the lifecycle drives it.
type appWindow interface {
	frame
	hide()
	raise()
	quit()
}

// lifecycle decides what closing the window means. With a tray icon it
// only hides, so agents and the server keep running and the icon brings
// it back; Quit in the tray's menu really ends the app. With no tray,
// closing is quitting.
type lifecycle struct {
	keeper *keeper

	mu       sync.Mutex
	win      appWindow
	tray     bool
	quitting bool
}

// start is told the window, and whether there is a tray icon, once the
// app is up.
func (l *lifecycle) start(win appWindow, tray bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.win, l.tray = win, tray
}

// closing is asked when the window is about to close, and says whether
// to keep the app running instead.
func (l *lifecycle) closing() (keepRunning bool) {
	l.keeper.remember()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.quitting || !l.tray || l.win == nil {
		return false
	}
	l.win.hide()
	return true
}

// quit ends the app for real.
func (l *lifecycle) quit() {
	l.mu.Lock()
	l.quitting = true
	win := l.win
	l.mu.Unlock()
	if win != nil {
		win.quit()
	}
}

// raise brings the window back in front.
func (l *lifecycle) raise() {
	l.mu.Lock()
	win := l.win
	l.mu.Unlock()
	if win != nil {
		win.raise()
	}
}
