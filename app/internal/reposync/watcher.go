package reposync

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	// Debounce is how long a thing must lie still before its change is
	// passed on: long enough to make one change of the burst of events an
	// atomic write or a sync makes, short enough that a pull feels
	// immediate.
	Debounce = 200 * time.Millisecond
	// patience is how many debounces a thing that never lies still is
	// waited on before its change is passed on regardless.
	patience = 10
)

// Watcher watches one repo's folders and hands each change, once it has
// settled, to a handler. Handlers run one at a time on the watcher's own
// goroutine, never after Stop has returned.
type Watcher struct {
	root     string
	handle   func(Change)
	debounce time.Duration
	fs       *fsnotify.Watcher

	// dirOp is held across every change to the set of watched folders
	// that is not a single fsnotify call: an owner's folder operation
	// (Suspend until resume) and the adoption of a folder that appeared.
	// So a folder the owner made or moved is watched before the watcher
	// looks at its arrival, and is known then to be the owner's own.
	dirOp sync.Mutex

	mu       sync.Mutex
	stopped  bool
	watched  map[string]struct{}
	pending  map[Change]settling
	arrivals []string // created paths not yet looked at

	wake       chan struct{} // there is something new to dispatch
	quit       chan struct{} // closed to end dispatch
	dispatched chan struct{} // closed when dispatch has ended
	quitRead   chan struct{} // closed, after that, to end read
	done       sync.WaitGroup
	stop       sync.Once
}

// settling is a change waiting for its thing to lie still.
type settling struct {
	first time.Time // when the burst began
	due   time.Time
}

// Start watches the repo at root, calling handle for each change. Folders
// that cannot be watched are logged and passed over: the rest still are.
func Start(root string, handle func(Change)) (*Watcher, error) {
	return start(root, handle, Debounce)
}

func start(root string, handle func(Change), debounce time.Duration) (*Watcher, error) {
	notify, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	w := &Watcher{
		root:       filepath.Clean(root),
		handle:     handle,
		debounce:   debounce,
		fs:         notify,
		watched:    map[string]struct{}{},
		pending:    map[Change]settling{},
		wake:       make(chan struct{}, 1),
		quit:       make(chan struct{}),
		dispatched: make(chan struct{}),
		quitRead:   make(chan struct{}),
	}
	// Read before the first folder is added: fsnotify can block adding a
	// watch while nobody drains its events, and a big vault has events to
	// tell before the walk is done.
	w.done.Add(2)
	go w.read()
	go w.dispatch()
	w.adopt(w.root, false)
	return w, nil
}

// Stop ends the watch. When it returns no handler is running and none
// will; changes that had not settled are dropped. Safe to call more than
// once.
func (w *Watcher) Stop() {
	w.stop.Do(func() {
		w.mu.Lock()
		w.stopped = true
		w.pending = map[Change]settling{}
		w.arrivals = nil
		w.mu.Unlock()

		// A barrier, not a critical section: a folder operation in flight
		// finishes first, and later ones see stopped.
		w.dirOp.Lock()
		w.dirOp.Unlock()

		// dispatch goes first and read keeps draining events until it has:
		// fsnotify can block a call to add a watch while nobody reads.
		close(w.quit)
		<-w.dispatched
		close(w.quitRead)
		w.done.Wait()
		_ = w.fs.Close()
	})
}

// Suspend stops watching dir and everything under it, for the owner to
// rename, move or delete it: Windows refuses those on a folder that is
// being watched. The owner calls the function returned when it is done,
// which watches whatever is now under parent, without reporting it: it
// is the owner's own doing.
func (w *Watcher) Suspend(dir string) (resume func(parent string)) {
	w.dirOp.Lock()
	for _, watched := range w.forget(filepath.Clean(dir)) {
		_ = w.fs.Remove(watched)
	}
	return func(parent string) {
		defer w.dirOp.Unlock()
		w.adopt(filepath.Clean(parent), false)
	}
}

// forget drops dir and what is under it from the watched set and returns
// the folders dropped; none once stopped.
func (w *Watcher) forget(dir string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return nil
	}
	var dropped []string
	under := dir + string(filepath.Separator)
	for watched := range w.watched {
		if watched == dir || strings.HasPrefix(watched, under) {
			dropped = append(dropped, watched)
			delete(w.watched, watched)
		}
	}
	return dropped
}

// adopt watches dir and the folders under it that are worth watching.
// With announce, the files found there are reported as changed: they
// arrived with the folder, before it was watched, so no event tells of
// them.
func (w *Watcher) adopt(dir string, announce bool) {
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil // gone again, or unreadable: nothing to watch
		}
		rel, ok := w.rel(path)
		if !ok {
			return filepath.SkipDir
		}
		if !entry.IsDir() {
			if change, ok := Classify(rel); announce && ok {
				w.schedule(change)
			}
			return nil
		}
		if !watches(rel) {
			return filepath.SkipDir
		}
		// Watched before its entries are read, so nothing falls between
		// the listing and the watch.
		if !w.watch(path) {
			return filepath.SkipDir
		}
		return nil
	})
}

// beforeWatch, when set (by a test), runs before each folder is added:
// it stands in for whatever changes the vault while the walk is under way.
var beforeWatch func(dir string)

// watch adds one folder to the watch; false once stopped or on failure.
func (w *Watcher) watch(dir string) bool {
	if beforeWatch != nil {
		beforeWatch(dir)
	}
	w.mu.Lock()
	stopped := w.stopped
	w.mu.Unlock()
	if stopped {
		return false
	}
	if err := w.fs.Add(dir); err != nil {
		slog.Warn("reposync: couldn't watch a folder", "path", dir, "err", err)
		return false
	}
	w.mu.Lock()
	w.watched[dir] = struct{}{}
	w.mu.Unlock()
	return true
}

func (w *Watcher) isWatched(dir string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.watched[dir]
	return ok
}

// rel is path relative to the repo root, slash-separated.
func (w *Watcher) rel(path string) (string, bool) {
	rel, err := filepath.Rel(w.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// read drains fsnotify, noting what each event means. It does nothing
// that could block, least of all on fsnotify itself.
func (w *Watcher) read() {
	defer w.done.Done()
	for {
		select {
		case <-w.quitRead:
			return
		case event, ok := <-w.fs.Events:
			if !ok {
				return
			}
			w.note(event)
		case err, ok := <-w.fs.Errors:
			if !ok {
				return
			}
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				w.schedule(Change{Kind: Lost})
				continue
			}
			slog.Warn("reposync: watching failed", "err", err)
		}
	}
}

func (w *Watcher) note(event fsnotify.Event) {
	// Only content and names matter; permission changes are noise.
	if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}
	rel, ok := w.rel(event.Name)
	if !ok {
		return
	}
	// A write to a folder says only that something in it changed, and
	// that something says so itself. Everything BRUV keeps is a .json
	// file, so anything else written to is a folder (or not BRUV's).
	if event.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 && !strings.HasSuffix(rel, ".json") {
		return
	}
	if event.Has(fsnotify.Create) {
		w.mu.Lock()
		if !w.stopped {
			w.arrivals = append(w.arrivals, event.Name)
		}
		w.mu.Unlock()
		w.nudge()
	}
	if change, ok := Classify(rel); ok {
		w.schedule(change)
	}
}

// schedule (re)starts the wait for a change's thing to lie still.
func (w *Watcher) schedule(change Change) {
	now := time.Now()
	w.mu.Lock()
	if !w.stopped {
		s, waiting := w.pending[change]
		if !waiting {
			s.first = now
		}
		s.due = now.Add(w.debounce)
		if limit := s.first.Add(patience * w.debounce); s.due.After(limit) {
			s.due = limit
		}
		w.pending[change] = s
	}
	w.mu.Unlock()
	w.nudge()
}

func (w *Watcher) nudge() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// dispatch adopts the folders that appear and hands settled changes to
// the handler, oldest first.
func (w *Watcher) dispatch() {
	defer w.done.Done()
	defer close(w.dispatched)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		arrivals, due, wait := w.take(time.Now())
		for _, path := range arrivals {
			w.arrived(path)
		}
		for _, change := range due {
			select {
			case <-w.quit:
				return
			default:
				w.handle(change)
			}
		}
		if len(arrivals)+len(due) > 0 {
			continue // more may have settled meanwhile
		}
		timer.Reset(wait)
		select {
		case <-w.quit:
			return
		case <-w.wake:
		case <-timer.C:
		}
	}
}

// take removes and returns the arrivals and the changes that have
// settled by now, and how long until the next one does.
func (w *Watcher) take(now time.Time) (arrivals []string, due []Change, wait time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	arrivals, w.arrivals = w.arrivals, nil
	wait = time.Hour
	for change, s := range w.pending {
		if until := s.due.Sub(now); until > 0 {
			wait = min(wait, until)
			continue
		}
		due = append(due, change)
	}
	slices.SortFunc(due, func(a, b Change) int { return w.pending[a].due.Compare(w.pending[b].due) })
	for _, change := range due {
		delete(w.pending, change)
	}
	return arrivals, due, wait
}

// arrived looks at a path that was created: a folder worth watching is
// adopted, and the files already in it reported. A folder that is
// watched already was made or moved here by the owner (see Suspend), who
// knows what is in it.
func (w *Watcher) arrived(path string) {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() {
		return
	}
	w.dirOp.Lock()
	defer w.dirOp.Unlock()
	if w.isWatched(path) {
		return
	}
	w.adopt(path, true)
}
