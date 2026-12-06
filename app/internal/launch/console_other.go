//go:build !windows

package launch

// attachConsole does nothing here: only Windows starts a windowed program
// without the terminal's output.
func attachConsole() {}

// ownConsole has nothing to do here: the program reads its terminal as
// it is. ownWindow is always false.
func ownConsole() (ownWindow bool) { return false }
