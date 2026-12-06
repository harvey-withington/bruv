package repo

import (
	"crypto/sha256"
	"os"
	"sync"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// contentLedger remembers a digest of what files were last known to hold,
// and, while a write is under way, what they held before it: until the
// write lands, a reader may still find the old content, and that is no
// news either.
type contentLedger struct {
	mu      sync.Mutex
	digests map[string][sha256.Size]byte
	writing map[string][sha256.Size]byte
}

// known is what this process knows the repo's files to hold: what it
// last wrote to each, and what Seen last found. The file watcher asks it
// to tell a change made outside the app from the app's own write.
// Package-level for the reason fileLocks is: several Repository values
// can be open on one root. It holds a digest per file written, for the
// life of the process.
var known contentLedger

func (l *contentLedger) note(path string, digest [sha256.Size]byte) {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.digests == nil {
		l.digests = map[string][sha256.Size]byte{}
		l.writing = map[string][sha256.Size]byte{}
	}
	l.digests[key] = digest
}

func (l *contentLedger) forget(path string) {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.digests, key)
	delete(l.writing, key)
}

// begin notes a write about to replace the file, keeping what it held
// known until the returned func says the write is over.
func (l *contentLedger) begin(path string, digest [sha256.Size]byte) (done func()) {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.digests == nil {
		l.digests = map[string][sha256.Size]byte{}
		l.writing = map[string][sha256.Size]byte{}
	}
	before, had := l.digests[key]
	l.digests[key] = digest
	if had {
		l.writing[key] = before
	}
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.writing, key)
	}
}

func (l *contentLedger) holds(path string, digest [sha256.Size]byte) bool {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	if held, ok := l.digests[key]; ok && held == digest {
		return true
	}
	before, ok := l.writing[key]
	return ok && before == digest
}

// writeKnown writes data to path atomically, noting it first, so no
// watcher can see the file before the ledger knows it. Until the rename
// lands the file still holds what it did, which stays known meanwhile; if
// the write fails the file differs from the note and merely looks changed.
func writeKnown(path string, data []byte) error {
	defer known.begin(path, sha256.Sum256(data))()
	return fsutil.WriteFileAtomic(path, data, 0o644)
}

// Seen reports whether the file at path holds what this process already
// knows it to hold: what it last wrote there, or what an earlier call
// found. Content it did not know is remembered, so a change is news
// once. A file that is missing or unreadable is forgotten and is always
// news.
func Seen(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		known.forget(path)
		return false
	}
	digest := sha256.Sum256(data)
	if known.holds(path, digest) {
		return true
	}
	known.note(path, digest)
	return false
}
