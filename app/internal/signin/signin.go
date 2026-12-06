// Package signin starts a program when the user signs in to Windows: a
// value in their own Run key. The desktop app uses it to start in the
// tray, and BRUV Server's tray to show itself.
package signin

import "errors"

// ErrUnsupported is Register where there is no Run key: outside Windows.
var ErrUnsupported = errors.New("starting at sign-in is Windows-only")

// App names the desktop app in its user's Run key, beside BRUV 1.0's and
// BRUV Server's tray.
const App = "BRUV 2"
