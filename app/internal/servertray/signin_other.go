//go:build !windows

package servertray

// startAtSignIn has no tray to start outside Windows.
func startAtSignIn(string) error { return ErrWindowsOnly }

// stopStartingAtSignIn has nothing to undo outside Windows.
func stopStartingAtSignIn() error { return nil }
