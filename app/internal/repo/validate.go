package repo

import (
	"path/filepath"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Caller-supplied identifiers (card IDs, attachment IDs, slugs) flow into
// filepath.Join under the repo root. Without validation an ID like
// "../../../x" reads or writes files outside the repository — on a
// shared home server that's any file the service account can touch.

// isSafeSeg reports whether s can be used as a single path segment
// under the repo root: non-empty, no separators, no traversal, no
// Windows drive/device tricks (filepath.IsLocal covers "..", ".",
// reserved device names, and drive-relative forms).
func isSafeSeg(s string) bool {
	// "." passes filepath.IsLocal but as a segment resolves to the
	// parent itself — pinsDirPath(".") would be the whole pins dir.
	if s == "" || s == "." || s == ".." {
		return false
	}
	if strings.ContainsAny(s, `/\`) || strings.ContainsRune(s, 0) {
		return false
	}
	return filepath.IsLocal(s)
}

// safeSeg returns s unchanged when it is a safe path segment, and a
// sentinel that cannot exist on any filesystem otherwise (NUL is
// invalid in paths on both Windows and Unix, so every os call on the
// resulting path fails cleanly instead of escaping the repo). Used
// inside the string-returning path builders so that every caller is
// covered; the public entry points also call validID for a readable
// error on the common routes.
func safeSeg(s string) string {
	if isSafeSeg(s) {
		return s
	}
	return "\x00invalid-path-segment"
}

// validID rejects identifiers that are not safe path segments.
func validID(id string) error {
	if !isSafeSeg(id) {
		return core.Errorf(core.ErrInvalid, "%q is not a valid id", id)
	}
	return nil
}
