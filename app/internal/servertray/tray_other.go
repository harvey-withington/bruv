//go:build !windows

package servertray

// Run has no tray outside Windows.
func Run([]byte) error { return ErrWindowsOnly }
