//go:build windows

package launch

import (
	"os"
	"unsafe"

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

var (
	procAllocConsole    = windows.NewLazySystemDLL("kernel32.dll").NewProc("AllocConsole")
	procFreeConsole     = windows.NewLazySystemDLL("kernel32.dll").NewProc("FreeConsole")
	procSetConsoleTitle = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleTitleW")
)

// ownConsole gives a command that asks questions (pair) a console it can
// read from as well as print to. A terminal doesn't wait for a windowed
// program: the shell takes the keyboard back at once, and a question
// asked in it would race the shell for every key. So unless its input
// was redirected (a script, a pipe), the command opens a console window
// of its own, after saying so in the terminal it was started from.
// ownWindow is whether it did; such a window closes when the program
// ends, so the command should wait for Enter first.
func ownConsole() (ownWindow bool) {
	if usable(windows.STD_INPUT_HANDLE) {
		attachConsole()
		return false
	}
	if attached, _, _ := procAttachConsole.Call(uintptr(attachParent)); attached != 0 {
		if parent, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			_, _ = parent.WriteString("BRUV opens a window of its own to pair a device.\n")
			_ = parent.Close()
		}
		_, _, _ = procFreeConsole.Call()
	}
	if allocated, _, _ := procAllocConsole.Call(); allocated == 0 {
		attachConsole()
		return false
	}
	if title, err := windows.UTF16PtrFromString("BRUV: pair a device"); err == nil {
		_, _, _ = procSetConsoleTitle.Call(uintptr(unsafe.Pointer(title)))
	}
	in, errIn := os.OpenFile("CONIN$", os.O_RDWR, 0)
	out, errOut := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if errIn != nil || errOut != nil {
		return false
	}
	os.Stdin, os.Stdout, os.Stderr = in, out, out
	return true
}
