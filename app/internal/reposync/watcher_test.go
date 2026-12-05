package reposync

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// quick is a debounce short enough for tests and long enough to gather a
// burst of events.
const quick = 40 * time.Millisecond

// recorder collects the changes a watcher hands over.
type recorder struct {
	mu      sync.Mutex
	changes []Change
	at      []time.Time
}

func (r *recorder) handle(change Change) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changes = append(r.changes, change)
	r.at = append(r.at, time.Now())
}

func (r *recorder) seen() []Change {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.changes)
}

func (r *recorder) count(change Change) int {
	n := 0
	for _, got := range r.seen() {
		if got == change {
			n++
		}
	}
	return n
}

// waitFor fails the test unless the change is handed over in good time.
func (r *recorder) waitFor(t *testing.T, change Change) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if r.count(change) > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("never told of %+v; told of %+v", change, r.seen())
}

// settle waits long enough for anything pending to have been handed over.
func settle() { time.Sleep(6 * quick) }

// layout makes a repo's folders in a temp dir.
func layout(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "vault")
	for _, dir := range []string{"cards", "pins", "brands", ".bruv", "attachments/abc", "templates/starter"} {
		mkdir(t, root, dir)
	}
	return root
}

func mkdir(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func watching(t *testing.T, root string) (*Watcher, *recorder) {
	t.Helper()
	rec := &recorder{}
	w, err := start(root, rec.handle, quick)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Stop)
	return w, rec
}

func TestAWriteFromOutsideIsHandedOverOnce(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	write(t, root, "cards/c1.json", `{"id":"c1"}`)

	card := Change{Kind: Card, CardID: "c1"}
	rec.waitFor(t, card)
	settle()
	if n := rec.count(card); n != 1 {
		t.Fatalf("one write was handed over %d times", n)
	}
}

func TestABurstIsOneChangeHandedOverOnceItSettles(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	var last time.Time
	for i := range 10 {
		write(t, root, "cards/c1.json", `{"id":"c1","n":`+string(rune('0'+i))+`}`)
		last = time.Now()
		time.Sleep(quick / 8)
	}

	card := Change{Kind: Card, CardID: "c1"}
	rec.waitFor(t, card)
	settle()
	if n := rec.count(card); n != 1 {
		t.Fatalf("a burst of writes was handed over %d times", n)
	}
	// Not before the file had lain still for the debounce (the clock that
	// timed the write and the one that timed the event differ a little).
	if waited := rec.at[0].Sub(last); waited < quick-10*time.Millisecond {
		t.Fatalf("handed over %v after the last write, before the %v debounce", waited, quick)
	}
}

func TestAThingThatNeverSettlesIsHandedOverAnyway(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	stop := make(chan struct{})
	var writer sync.WaitGroup
	writer.Add(1)
	go func() {
		defer writer.Done()
		for {
			select {
			case <-stop:
				return
			default:
				_ = os.WriteFile(filepath.Join(root, "cards", "busy.json"), []byte(`{}`), 0o644)
				time.Sleep(quick / 8)
			}
		}
	}()
	defer writer.Wait()
	defer close(stop)

	rec.waitFor(t, Change{Kind: Card, CardID: "busy"})
}

func TestEachThingSettlesOnItsOwn(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	write(t, root, "cards/c1.json", `{}`)
	write(t, root, "cards/c2.json", `{}`)
	write(t, root, "cards/c1.comments.json", `{}`)
	write(t, root, "tags.json", `{}`)
	write(t, root, "card_types.json", `{}`)

	for _, want := range []Change{
		{Kind: Card, CardID: "c1"},
		{Kind: Card, CardID: "c2"},
		{Kind: Comments, CardID: "c1"},
		{Kind: TagColors},
		{Kind: CardTypes},
	} {
		rec.waitFor(t, want)
	}
}

func TestWhatIsNotBRUVsToReportIsIgnored(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	write(t, root, ".bruv/index.db", "x")
	write(t, root, ".bruv/instance.lock", "x")
	write(t, root, "attachments/abc/f1", "bytes")
	write(t, root, "attachments/new-card/f2", "bytes")
	write(t, root, "templates/starter/a.json", "{}")
	write(t, root, "cards/c1.json.123.tmp", "{}")
	write(t, root, "cards/c1.agent.json", "{}")
	write(t, root, "manifest.json", "{}")
	write(t, root, ".git/HEAD", "ref")
	// A marker, to know the watcher has caught up with all of the above.
	write(t, root, "cards/marker.json", "{}")

	rec.waitFor(t, Change{Kind: Card, CardID: "marker"})
	settle()
	if got := rec.seen(); len(got) != 1 {
		t.Fatalf("told of %+v, want the marker alone", got)
	}
}

func TestARemovedFileIsAChangeToo(t *testing.T) {
	root := layout(t)
	write(t, root, "cards/c1.json", `{}`)
	write(t, root, "pins/c1/pins.json", `{}`)
	_, rec := watching(t, root)

	if err := os.Remove(filepath.Join(root, "cards", "c1.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "pins", "c1")); err != nil {
		t.Fatal(err)
	}
	rec.waitFor(t, Change{Kind: Card, CardID: "c1"})
	rec.waitFor(t, Change{Kind: Pins, CardID: "c1"})
}

// A pull that brings a whole project arrives as folders already full:
// no event tells of the files in them.
func TestAFolderThatArrivesFullHasItsFilesReported(t *testing.T) {
	root := layout(t)
	_, rec := watching(t, root)

	// Built elsewhere and moved in, as a sync tool does.
	staging := filepath.Join(t.TempDir(), "staging")
	write(t, staging, "brand.json", `{}`)
	write(t, staging, "streams/apps/stream.json", `{}`)
	write(t, staging, "streams/apps/projects/bruv/project.json", `{}`)
	write(t, staging, "streams/apps/projects/bruv/tags.json", `{}`)
	write(t, staging, "streams/apps/projects/bruv/categories/to-do.json", `{}`)
	if err := os.Rename(staging, filepath.Join(root, "brands", "acme")); err != nil {
		t.Fatal(err)
	}
	pin := filepath.Join(t.TempDir(), "c9")
	write(t, pin, "pins.json", `{}`)
	if err := os.Rename(pin, filepath.Join(root, "pins", "c9")); err != nil {
		t.Fatal(err)
	}

	rec.waitFor(t, Change{Kind: Tree})
	rec.waitFor(t, Change{Kind: ProjectTags, Brand: "acme", Stream: "apps", Project: "bruv"})
	rec.waitFor(t, Change{Kind: Pins, CardID: "c9"})

	// And the folders that arrived are watched from then on.
	settle()
	before := rec.count(Change{Kind: Tree})
	write(t, root, "brands/acme/streams/apps/projects/bruv/categories/done.json", `{}`)
	deadline := time.Now().Add(5 * time.Second)
	for rec.count(Change{Kind: Tree}) == before {
		if time.Now().After(deadline) {
			t.Fatal("a write in a folder that arrived was never reported")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestSuspendLetsTheOwnerRenameAFolderAndSaysNothingOfIt(t *testing.T) {
	root := layout(t)
	write(t, root, "brands/acme/brand.json", `{}`)
	write(t, root, "brands/acme/streams/apps/stream.json", `{}`)
	write(t, root, "brands/acme/streams/apps/projects/bruv/project.json", `{}`)
	write(t, root, "brands/acme/streams/apps/projects/bruv/tags.json", `{}`)
	w, rec := watching(t, root)

	// Windows refuses this rename while the folder is watched.
	old := filepath.Join(root, "brands", "acme")
	resume := w.Suspend(old)
	err := os.Rename(old, filepath.Join(root, "brands", "apex"))
	resume(filepath.Join(root, "brands"))
	if err != nil {
		t.Fatalf("rename of a suspended folder: %v", err)
	}

	// The rename shows as a change to the tree (the owner knows what to
	// make of that), but the files that moved with it are not reported.
	rec.waitFor(t, Change{Kind: Tree})
	settle()
	moved := Change{Kind: ProjectTags, Brand: "apex", Stream: "apps", Project: "bruv"}
	if rec.count(moved) != 0 {
		t.Fatalf("the owner's own move was reported: %+v", rec.seen())
	}

	// The folder is watched under its new name.
	write(t, root, "brands/apex/streams/apps/projects/bruv/tags.json", `{"changed":true}`)
	rec.waitFor(t, moved)
}

func TestSuspendLetsTheOwnerDeleteAFolder(t *testing.T) {
	root := layout(t)
	write(t, root, "brands/acme/streams/apps/projects/bruv/project.json", `{}`)
	w, _ := watching(t, root)

	dir := filepath.Join(root, "brands", "acme")
	resume := w.Suspend(dir)
	err := os.RemoveAll(dir)
	resume(filepath.Join(root, "brands"))
	if err != nil {
		t.Fatalf("delete of a suspended folder: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the folder is still there: %v", err)
	}
}

func TestStopEndsTheWatchAndItsGoroutines(t *testing.T) {
	root := layout(t)
	before := runtime.NumGoroutine()

	rec := &recorder{}
	w, err := start(root, rec.handle, quick)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "cards/c1.json", `{}`)
	rec.waitFor(t, Change{Kind: Card, CardID: "c1"})

	// A change that has not settled is dropped, not handed over late.
	write(t, root, "cards/late.json", `{}`)
	w.Stop()
	w.Stop() // safe to call again
	told := len(rec.seen())

	write(t, root, "cards/after.json", `{}`)
	settle()
	if got := rec.seen(); len(got) != told || rec.count(Change{Kind: Card, CardID: "late"}) != 0 {
		t.Fatalf("handed over after Stop: %+v", got)
	}

	// Its goroutines, and fsnotify's, are gone.
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Fatalf("%d goroutines before, %d after Stop:\n%s", before, runtime.NumGoroutine(), buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(10 * time.Millisecond)
	}

	// The owner may still call these, to no effect.
	w.Suspend(filepath.Join(root, "brands"))(filepath.Join(root, "brands"))
}

func TestStopWaitsForTheHandlerInHand(t *testing.T) {
	root := layout(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	var finished atomic.Bool
	w, err := start(root, func(Change) {
		close(entered)
		<-release
		finished.Store(true)
	}, quick)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, "cards/c1.json", `{}`)
	<-entered

	stopped := make(chan struct{})
	go func() {
		w.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
		t.Fatal("Stop returned while a handler was running")
	case <-time.After(3 * quick):
	}
	close(release)
	<-stopped
	if !finished.Load() {
		t.Fatal("Stop returned before the handler finished")
	}
}

func TestHandlersRunOneAtATime(t *testing.T) {
	root := layout(t)
	var running, most atomic.Int32
	var handled atomic.Int32
	w, err := start(root, func(Change) {
		now := running.Add(1)
		if now > most.Load() {
			most.Store(now)
		}
		time.Sleep(quick / 4)
		running.Add(-1)
		handled.Add(1)
	}, quick)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	names := []string{"a", "b", "c", "d", "e", "f"}
	for _, name := range names {
		write(t, root, "cards/"+name+".json", `{}`)
	}
	deadline := time.Now().Add(5 * time.Second)
	for int(handled.Load()) < len(names) {
		if time.Now().After(deadline) {
			t.Fatalf("handled %d of %d", handled.Load(), len(names))
		}
		time.Sleep(5 * time.Millisecond)
	}
	if most.Load() != 1 {
		t.Fatalf("%d handlers ran at once", most.Load())
	}
}

func TestStartNeedsAFolderItCanWatchButNotEveryFolder(t *testing.T) {
	// A root with none of the usual folders still starts: they are
	// adopted when they appear.
	root := t.TempDir()
	_, rec := watching(t, root)
	write(t, root, "cards/c1.json", `{}`)
	rec.waitFor(t, Change{Kind: Card, CardID: "c1"})
}

// fsnotify on Windows holds fifty events unread at most; past that it
// waits, and adding a watch waits with it. An existing vault tells of
// changes while its folders are being added (on Windows the walk itself
// stamps folders' access times). Before anything read those events,
// adding the next folder waited for good and the vault never opened.
func TestStartingWhileTheVaultIsChangingReturns(t *testing.T) {
	root := layout(t)
	n := 0
	beforeWatch = func(string) {
		for range 30 {
			n++
			_ = os.WriteFile(filepath.Join(root, fmt.Sprintf("n%04d.txt", n)), nil, 0o644)
		}
		time.Sleep(time.Millisecond) // for the change to be told before the next folder is added
	}
	t.Cleanup(func() { beforeWatch = nil })
	started := make(chan *Watcher, 1)
	go func() {
		w, err := start(root, func(Change) {}, quick)
		if err != nil {
			t.Error(err)
		}
		started <- w
	}()
	select {
	case w := <-started:
		if w != nil {
			w.Stop()
		}
	case <-time.After(10 * time.Second):
		t.Fatal("starting the watch never returned")
	}
}
