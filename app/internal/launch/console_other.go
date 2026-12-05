//go:build !windows

package launch

// attachConsole does nothing here: only Windows starts a windowed program
// without the terminal's output.
func attachConsole() {}
