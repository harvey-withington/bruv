//go:build windows

package update

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// The updater tells BRUV Server's tray from the desktop app by its
// command line: it must be able to read one.
func TestAProcesssCommandLineCanBeRead(t *testing.T) {
	path, tray, ok := describeProcess(uint32(os.Getpid()))
	if !ok || tray {
		t.Fatalf("describeProcess = %q, %v, %v", path, tray, ok)
	}
	exe, _ := os.Executable()
	if !strings.EqualFold(path, exe) {
		t.Errorf("path %q, want %q", path, exe)
	}
	if line := commandLine(windows.CurrentProcess()); !strings.Contains(line, "-test.") {
		t.Errorf("commandLine = %q", line)
	}
}
