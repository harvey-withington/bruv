package bridge

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// fakeWindow is a window that is wherever it was last put, and writes
// down what was done to it.
type fakeWindow struct {
	b         bounds
	min       bool
	screenSet []extent
	calls     []string
}

func (w *fakeWindow) size() (int, int)     { return w.b.Width, w.b.Height }
func (w *fakeWindow) position() (int, int) { return w.b.X, w.b.Y }
func (w *fakeWindow) maximised() bool      { return w.b.Maximised }
func (w *fakeWindow) minimised() bool      { return w.min }
func (w *fakeWindow) screens() []extent    { return w.screenSet }
func (w *fakeWindow) setSize(width, height int) {
	w.b.Width, w.b.Height = width, height
	w.calls = append(w.calls, "size")
}
func (w *fakeWindow) setPosition(x, y int) {
	w.b.X, w.b.Y = x, y
	w.calls = append(w.calls, "position")
}
func (w *fakeWindow) maximise() { w.b.Maximised = true; w.calls = append(w.calls, "maximise") }
func (w *fakeWindow) show()     { w.calls = append(w.calls, "show") }
func (w *fakeWindow) hide()     { w.calls = append(w.calls, "hide") }
func (w *fakeWindow) raise()    { w.calls = append(w.calls, "raise") }
func (w *fakeWindow) quit()     { w.calls = append(w.calls, "quit") }

var oneScreen = []extent{{1920, 1080}}

func storeIn(t *testing.T) (boundsStore, datadir.Dir) {
	t.Helper()
	data := datadir.At(t.TempDir())
	store, err := openBounds(data)
	if err != nil {
		t.Fatal(err)
	}
	return store, data
}

func TestTheFirstRunOpensAtTheDefaultSizeAndShown(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	if w, h, hidden := k.opening(); w != defaultWidth || h != defaultHeight || hidden {
		t.Errorf("opening = %d x %d, hidden %v", w, h, hidden)
	}
	win := &fakeWindow{screenSet: oneScreen}
	k.restore(win)
	if !reflect.DeepEqual(win.calls, []string{"show"}) {
		t.Errorf("calls = %v", win.calls)
	}
}

// Brought back by the updater, the app starts in the tray: its window is
// put in place but not shown.
func TestStartedInTheTrayTheWindowStaysHidden(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	k.tray = true
	if _, _, hidden := k.opening(); !hidden {
		t.Error("opened shown")
	}
	win := &fakeWindow{screenSet: oneScreen}
	k.restore(win)
	if len(win.calls) != 0 {
		t.Errorf("calls = %v", win.calls)
	}
}

func TestTheWindowComesBackWhereItWas(t *testing.T) {
	store, data := storeIn(t)
	k := newKeeper(store)
	win := &fakeWindow{b: bounds{X: 40, Y: 60, Width: 1000, Height: 700}, screenSet: oneScreen}
	k.restore(win)
	win.b = bounds{X: 300, Y: 200, Width: 1100, Height: 750}
	k.remember()

	// Kept in this device's own zone.
	if _, err := os.Stat(filepath.Join(data.Root(), "clientdata", "window.json")); err != nil {
		t.Fatal(err)
	}

	next := newKeeper(store)
	if w, h, hidden := next.opening(); w != 1100 || h != 750 || !hidden {
		t.Errorf("opening = %d x %d, hidden %v", w, h, hidden)
	}
	again := &fakeWindow{screenSet: oneScreen}
	next.restore(again)
	if again.b != (bounds{X: 300, Y: 200, Width: 1100, Height: 750}) {
		t.Errorf("restored to %+v", again.b)
	}
	if !reflect.DeepEqual(again.calls, []string{"size", "position", "show"}) {
		t.Errorf("calls = %v", again.calls)
	}
	// The page is ready again at every reload: the window stays put.
	again.b.X = 999
	next.restore(again)
	if again.b.X != 999 || len(again.calls) != 3 {
		t.Errorf("a second restore moved it: %+v %v", again.b, again.calls)
	}
}

func TestAMaximisedWindowComesBackMaximisedOverItsOldPlace(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	win := &fakeWindow{screenSet: oneScreen}
	k.restore(win)
	win.b = bounds{X: 100, Y: 100, Width: 900, Height: 600}
	k.remember()
	win.b = bounds{X: -8, Y: -8, Width: 1936, Height: 1056, Maximised: true}
	k.remember()

	if got := store.load(); got == nil || *got != (bounds{X: 100, Y: 100, Width: 900, Height: 600, Maximised: true}) {
		t.Fatalf("saved = %+v", got)
	}
	again := &fakeWindow{screenSet: oneScreen}
	newKeeper(store).restore(again)
	if !reflect.DeepEqual(again.calls, []string{"size", "position", "maximise", "show"}) {
		t.Errorf("calls = %v", again.calls)
	}
}

func TestAMinimisedWindowIsNotRemembered(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	win := &fakeWindow{screenSet: oneScreen}
	k.restore(win)
	win.b = bounds{X: 100, Y: 100, Width: 900, Height: 600}
	k.remember()
	win.min = true
	win.b = bounds{X: -32000, Y: -32000, Width: 160, Height: 28}
	k.remember()
	if got := store.load(); got == nil || got.X != 100 {
		t.Errorf("saved = %+v", got)
	}
}

func TestNothingIsWrittenWhileTheWindowStaysPut(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	win := &fakeWindow{b: bounds{X: 1, Y: 2, Width: 900, Height: 600}, screenSet: oneScreen}
	k.restore(win)
	k.remember()
	before, err := os.Stat(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(store.path); err != nil {
		t.Fatal(err)
	}
	k.remember()
	if _, err := os.Stat(store.path); !os.IsNotExist(err) {
		t.Errorf("written again though nothing changed (was %v)", before.ModTime())
	}
}

func TestAPlaceNoScreenCouldShowIsNotRestored(t *testing.T) {
	for name, c := range map[string]struct {
		b    bounds
		want bool
	}{
		"on the screen":                  {bounds{X: 100, Y: 100, Width: 800, Height: 600}, true},
		"on a screen to the left":        {bounds{X: -1800, Y: 50, Width: 800, Height: 600}, true},
		"on a screen above":              {bounds{X: 50, Y: -900, Width: 800, Height: 600}, true},
		"far off to the right":           {bounds{X: 5000, Y: 100, Width: 800, Height: 600}, false},
		"far off to the left":            {bounds{X: -5000, Y: 100, Width: 800, Height: 600}, false},
		"far below":                      {bounds{X: 100, Y: 4000, Width: 800, Height: 600}, false},
		"a sliver left at the far right": {bounds{X: 1900, Y: 100, Width: 800, Height: 600}, false},
	} {
		if got := onDesktop(c.b, oneScreen); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	// With no screens known, what was saved is trusted.
	if !onDesktop(bounds{X: 5000, Width: 800, Height: 600}, nil) {
		t.Error("refused with no screens known")
	}

	store, _ := storeIn(t)
	if err := store.save(bounds{X: 5000, Y: 100, Width: 800, Height: 600}); err != nil {
		t.Fatal(err)
	}
	win := &fakeWindow{screenSet: oneScreen}
	newKeeper(store).restore(win)
	if !reflect.DeepEqual(win.calls, []string{"size", "show"}) {
		t.Errorf("calls = %v, want its size kept and its place left to the system", win.calls)
	}
}

func TestBoundsThatCannotBeUsedAreIgnored(t *testing.T) {
	store, _ := storeIn(t)
	for name, content := range map[string]string{"not JSON": "{", "too small": `{"width":50,"height":40}`} {
		if err := os.WriteFile(store.path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := store.load(); got != nil {
			t.Errorf("%s: loaded %+v", name, got)
		}
	}
}

func TestWatchRemembersUntilItIsStopped(t *testing.T) {
	store, _ := storeIn(t)
	k := newKeeper(store)
	win := &fakeWindow{b: bounds{X: 5, Y: 6, Width: 900, Height: 600}, screenSet: oneScreen}
	k.restore(win)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { k.watch(ctx, 5*time.Millisecond); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for store.load() == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := store.load(); got == nil || got.X != 5 {
		t.Errorf("saved = %+v", got)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the watch didn't stop")
	}
}

func lifeWith(t *testing.T, tray bool) (*lifecycle, *fakeWindow, boundsStore) {
	t.Helper()
	store, _ := storeIn(t)
	life := &lifecycle{keeper: newKeeper(store)}
	win := &fakeWindow{b: bounds{X: 10, Y: 20, Width: 900, Height: 600}, screenSet: oneScreen}
	life.keeper.restore(win)
	life.start(win, tray)
	win.calls = nil
	return life, win, store
}

func TestClosingWithATrayOnlyHidesTheWindow(t *testing.T) {
	life, win, store := lifeWith(t, true)
	if !life.closing() {
		t.Error("the app was let go")
	}
	if !reflect.DeepEqual(win.calls, []string{"hide"}) {
		t.Errorf("calls = %v", win.calls)
	}
	if store.load() == nil {
		t.Error("its place wasn't remembered on the way")
	}

	life.raise()
	life.quit()
	if !reflect.DeepEqual(win.calls, []string{"hide", "raise", "quit"}) {
		t.Errorf("calls = %v", win.calls)
	}
	// Quit closes the window, which asks again: this time it goes.
	if life.closing() {
		t.Error("Quit was held back")
	}
}

func TestClosingWithNoTrayClosesTheApp(t *testing.T) {
	life, win, store := lifeWith(t, false)
	if life.closing() {
		t.Error("the app was kept running with no way back to it")
	}
	if len(win.calls) != 0 || store.load() == nil {
		t.Errorf("calls = %v, saved = %+v", win.calls, store.load())
	}
}

func TestALifecycleBeforeTheWindowIsUpDoesNothing(t *testing.T) {
	store, _ := storeIn(t)
	life := &lifecycle{keeper: newKeeper(store)}
	life.raise()
	life.quit()
	if life.closing() {
		t.Error("held back with no window")
	}
}

func TestEachDataFolderIsItsOwnInstance(t *testing.T) {
	a, b := instanceID(`C:\Users\me\AppData\Roaming\bruv-2`), instanceID(`D:\scratch\data`)
	if a == b || a != instanceID(`c:\users\me\appdata\roaming\bruv-2\`) {
		t.Errorf("ids = %q, %q", a, b)
	}
}
