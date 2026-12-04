package repo

import (
	"crypto/sha256"
	"os"
	"sync"
)

// contentLedger remembers a digest of what files were last known to hold.
type contentLedger struct {
	mu      sync.Mutex
	digests map[string][sha256.Size]byte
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
	}
	l.digests[key] = digest
}

func (l *contentLedger) forget(path string) {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.digests, key)
}

func (l *contentLedger) holds(path string, digest [sha256.Size]byte) bool {
	key := pathKey(path)
	l.mu.Lock()
	defer l.mu.Unlock()
	held, ok := l.digests[key]
	return ok && held == digest
}

// noteWrite records what is about to be written to path. Called before
// the write, so no watcher can see the file before the ledger knows it;
// if the write then fails the file differs from the note and merely
// looks changed.
func noteWrite(path string, data []byte) {
	known.note(path, sha256.Sum256(data))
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
