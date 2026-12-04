//go:build !windows

package workspace

import "os/exec"

// hideWindow does nothing here: only Windows opens a console window.
func hideWindow(*exec.Cmd) {}
