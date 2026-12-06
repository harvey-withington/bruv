package servertray

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/device"
	"github.com/harvey-withington/bruv/app/internal/signin"
)

const usage = `Usage: tray [pair | register | unregister]

  (none)      show BRUV Server's icon in the tray (Windows)
  pair        open BRUV Server's page in the browser, ready to pair a device
  register    show the icon each time the user signed in at this screen
              signs in (what the installer does)
  unregister  stop doing that, and stop starting BRUV itself at sign-in
              (what uninstalling does)
`

// pairWait is how long `tray pair` waits for a server that has just been
// started (by the installer, say) to answer.
const pairWait = time.Minute

// Command is `bruv tray ...`; its fields are how it reaches the system,
// so tests can stand in.
type Command struct {
	Stdout, Stderr io.Writer
	Icon           []byte

	run        func(icon []byte) error
	locate     func() (string, error)
	running    func(ctx context.Context, url string) error
	open       func(target string) error
	register   func(program string) error
	unregister func() error
	program    func() (string, error)
	wait       time.Duration
}

// NewCommand is the command for this computer.
func NewCommand(icon []byte, stdout, stderr io.Writer) *Command {
	return &Command{
		Stdout: stdout, Stderr: stderr, Icon: icon,
		run:        Run,
		locate:     func() (string, error) { return console.Locate("", daemon.InstalledAddr) },
		running:    console.Running,
		open:       func(target string) error { return device.Start(device.Open(runtime.GOOS, target)) },
		register:   startAtSignIn,
		unregister: unregisterAll,
		program:    os.Executable,
		wait:       pairWait,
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

// pair opens the server's page at the pairing view, once it answers.
func (c *Command) pair() error {
	url, err := c.locate()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), c.wait)
	defer cancel()
	for {
		err = c.running(ctx, url)
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(time.Second):
		}
	}
	return c.open(PairURL(url))
}

// unregisterAll takes BRUV Server's icon and the desktop app out of the
// signed-in user's Run key, as the program is uninstalled.
func unregisterAll() error {
	return errors.Join(signin.Unregister(runValue), signin.Unregister(signin.App))
}
