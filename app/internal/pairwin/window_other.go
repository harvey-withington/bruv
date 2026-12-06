//go:build !windows

package pairwin

import "errors"

// Open is the pairing window, which is Windows-only: elsewhere `bruv
// pair` pairs a device from a terminal.
func Open() error { return OpenAt("") }

// OpenAt is Open for the server at url.
func OpenAt(string) error {
	return errors.New("the pairing window is Windows-only: use bruv pair")
}
