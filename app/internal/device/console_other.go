//go:build !windows

package device

import "os/exec"

// HideConsole does nothing here: only Windows opens a console window.
func HideConsole(*exec.Cmd) {}
