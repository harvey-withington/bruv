//go:build !windows

package awake

// Elsewhere the app doesn't hold the computer awake: the system's own
// settings decide.
type system struct{}

func (system) onMains() bool { return true }
func (system) hold(bool)     {}
func lockThread()            {}
