package duedate

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
)

func absolute(rel string) string {
	abs, _ := filepath.Abs(filepath.FromSlash(rel))
	return abs
}

// digestOf is BRUV 1.0's repoStateKey, restated: the first eight bytes
// of the SHA-256 of the cleaned absolute path, in hex.
func digestOf(path string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(path)))
	return hex.EncodeToString(sum[:8])
}
