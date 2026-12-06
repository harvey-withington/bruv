//go:build windows

package device

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps a console program from opening a window.
const createNoWindow = 0x08000000

// HideConsole stops a console window flashing over the app when a
// command runs.
func HideConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
