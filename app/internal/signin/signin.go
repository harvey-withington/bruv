// Package signin starts a program when the user signs in to Windows: a
// value in their own Run key. The desktop app uses it to start in the
// tray, and BRUV Server's tray to show itself.
package signin

import (
	"errors"
	"strings"
)

// ErrUnsupported is Register where there is no Run key: outside Windows.
var ErrUnsupported = errors.New("starting at sign-in is Windows-only")

// App names the desktop app in its user's Run key, beside BRUV 1.0's and
// BRUV Server's tray.
const App = "BRUV 2"

// programOf is the program a Run key's command line starts: its first
// word, quoted (as Register writes one with a space) or not.
func programOf(line string) string {
	line = strings.TrimSpace(line)
	if rest, ok := strings.CutPrefix(line, `"`); ok {
		program, _, _ := strings.Cut(rest, `"`)
		return program
	}
	program, _, _ := strings.Cut(line, " ")
	return program
}
