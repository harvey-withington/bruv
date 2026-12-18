//go:build !windows

package signin

// Register has nothing to register with outside Windows.
func Register(string, string, ...string) error { return ErrUnsupported }

// Unregister has nothing to undo outside Windows.
func Unregister(string) error { return nil }

// UnregisterFrom has nothing to undo outside Windows.
func UnregisterFrom(string, string) error { return nil }
