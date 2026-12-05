//go:build windows

package launch

import (
	"os"

	"golang.org/x/sys/windows"
)

// attachParent is ATTACH_PARENT_PROCESS: the console of whatever started
// this process.
const attachParent = ^uint32(0)

var procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

// attachConsole gives the program somewhere to print when it was started
// from a terminal. The desktop program is a windowed one, which Windows
// starts with no console: without this its command lines would print
// nothing. Output that was redirected to a file or a pipe is left alone.
func attachConsole() {
	if usable(windows.STD_OUTPUT_HANDLE) && usable(windows.STD_ERROR_HANDLE) {
		return
	}
	if attached, _, _ := procAttachConsole.Call(uintptr(attachParent)); attached == 0 {
		return // not started from a console: there is nowhere to print
	}
	console, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	if !usable(windows.STD_OUTPUT_HANDLE) {
		os.Stdout = console
	}
	if !usable(windows.STD_ERROR_HANDLE) {
		os.Stderr = console
	}
}

// usable reports whether a standard handle leads anywhere.
func usable(which uint32) bool {
	handle, err := windows.GetStdHandle(which)
	if err != nil || handle == 0 || handle == windows.InvalidHandle {
		return false
	}
	kind, err := windows.GetFileType(handle)
	return err == nil && kind != windows.FILE_TYPE_UNKNOWN
}
