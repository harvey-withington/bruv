package servertray

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/harvey-withington/bruv/app/internal/pairwin"
	"github.com/harvey-withington/bruv/app/internal/signin"
)

const usage = `Usage: tray [pair | register | unregister]

  (none)      show BRUV Server's icon in the tray (Windows)
  pair        open the window that pairs a device with BRUV Server
  register    show the icon each time the user signed in at this screen
              signs in (what the installer does)
  unregister  stop doing that, and stop starting BRUV itself at sign-in
              (what uninstalling does)
`

// Command is `bruv tray ...`; its fields are how it reaches the system,
// so tests can stand in.
type Command struct {
	Stdout, Stderr io.Writer
	Icon           []byte

	run        func(icon []byte) error
	pair       func() error
	register   func(program string) error
	unregister func() error
	program    func() (string, error)
}

// NewCommand is the command for this computer.
func NewCommand(icon []byte, stdout, stderr io.Writer) *Command {
	return &Command{
		Stdout: stdout, Stderr: stderr, Icon: icon,
		run:        Run,
		pair:       pairwin.Open,
		register:   startAtSignIn,
		unregister: unregisterAll,
		program:    os.Executable,
	}
}

// Run does what the arguments after "tray" ask, and returns the exit
// code.
func (c *Command) Run(args []string) int {
	if len(args) > 1 {
		fmt.Fprint(c.Stderr, usage)
		return 2
	}
	var err error
	switch {
	case len(args) == 0:
		err = c.run(c.Icon)
	case args[0] == "pair":
		err = c.pair()
	case args[0] == "register":
		var program string
		if program, err = c.program(); err == nil {
			err = c.register(program)
		}
	case args[0] == "unregister":
		err = c.unregister()
	case args[0] == "help" || args[0] == "-h" || args[0] == "--help":
		fmt.Fprint(c.Stdout, usage)
		return 0
	default:
		fmt.Fprintf(c.Stderr, "tray: there is no %q command\n\n%s", args[0], usage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(c.Stderr, "tray: %v\n", err)
		return 1
	}
	return 0
}

// unregisterAll takes BRUV Server's icon out of the signed-in user's Run
// key, as the program is uninstalled, and the desktop app where it starts
// from BRUV Server's folder (an install from before each had an installer
// of its own): a desktop app installed per user is its own installer's.
func unregisterAll() error {
	program, err := os.Executable()
	if err != nil {
		return errors.Join(signin.Unregister(runValue), err)
	}
	return errors.Join(signin.Unregister(runValue), signin.UnregisterFrom(signin.App, filepath.Dir(program)))
}
