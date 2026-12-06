// Package device is what the desktop app does on the machine its user is
// sitting at: open a file in its own program, show it in the file
// manager, start the program a workspace is worked on in.
//
// Each action is worked out as a Command, apart from being started, so
// what would run on each system can be tested without running it.
package device

import (
	"errors"
	"os/exec"
	"strings"
)

// Command is a program to start.
type Command struct {
	Name string
	Args []string
	// Dir is the folder it starts in; "" for the app's own.
	Dir string
	// Hidden starts it without a console window of its own (Windows).
	Hidden bool
}

// ErrNoLaunchCommand is a workspace with nothing set to launch.
var ErrNoLaunchCommand = errors.New("this workspace has no launch command")

// Open opens a file or a folder in whatever the system uses for it.
func Open(goos, path string) Command {
	switch goos {
	case "windows":
		// Not `cmd /C start`: its failures are silent under a hidden
		// console, and it mangles paths with quotes, apostrophes or
		// brackets. This opens files and folders alike from one argument.
		return Command{Name: "rundll32", Args: []string{"url.dll,FileProtocolHandler", path}}
	case "darwin":
		return Command{Name: "open", Args: []string{path}}
	}
	return Command{Name: "xdg-open", Args: []string{path}}
}

// Reveal shows a file in the file manager, selected where the system can.
// parent is the folder the file is in, for a system that can only open
// that.
func Reveal(goos, path, parent string) Command {
	switch goos {
	case "windows":
		return Command{Name: "explorer", Args: []string{"/select,", path}}
	case "darwin":
		return Command{Name: "open", Args: []string{"-R", path}}
	}
	return Command{Name: "xdg-open", Args: []string{parent}}
}

// Launch starts what a workspace's launch command names, in the
// workspace's folder. The command is the user's own, for their own
// machine: a command line, run by the system's shell so the PATH and
// arguments behave as in a terminal, or an address another program
// answers to (obsidian://open?vault=notes), which is handed to the system.
func Launch(goos, root, command string) (Command, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return Command{}, ErrNoLaunchCommand
	}
	if IsURL(command) {
		return Open(goos, command), nil
	}
	if goos == "windows" {
		return Command{Name: "cmd", Args: []string{"/C", command}, Dir: root, Hidden: true}, nil
	}
	return Command{Name: "sh", Args: []string{"-c", command}, Dir: root}, nil
}

// IsURL reports whether a launch command is an address like obsidian://…
// rather than a command line: a scheme (a letter, then letters, digits,
// +, - or .), "://", and no spaces anywhere.
func IsURL(command string) bool {
	s := strings.TrimSpace(command)
	i := strings.Index(s, "://")
	if i <= 0 || strings.ContainsAny(s, " \t") {
		return false
	}
	for j, r := range s[:i] {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case j > 0 && (r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.'):
		default:
			return false
		}
	}
	return true
}

// Start starts a command and doesn't wait for it: what it opens outlives
// the click that opened it.
func Start(c Command) error {
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Dir = c.Dir
	if c.Hidden {
		HideConsole(cmd)
	}
	return cmd.Start()
}
