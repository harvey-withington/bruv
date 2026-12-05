//go:build !windows

package device

import "os/exec"

// hideConsole does nothing here: only Windows opens a console window.
func hideConsole(*exec.Cmd) {}
