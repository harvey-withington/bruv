// Package paircli is the `pair` command: pairing a new device with the
// BRUV Server on this computer, from a terminal on it. It shows a pairing
// code as a link, the code and a QR code, and asks here whether to allow
// the device that uses it. It talks to the running server as this
// machine's console (package console), so it needs no code or token of
// its own: being on the server's computer is the permission.
package paircli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

const usage = `Usage: pair [--address <address>] [--save] [--url <address>]

Pairs a new device with the BRUV Server on this computer. It shows a
pairing code as a link, the code and a QR code: open the link (or scan the
code) on the new device, or type the code into BRUV there. When the device
asks, this says "Allow <name>?" and you answer here. The code works once
and for five minutes; Ctrl+C cancels it.

The link is built on the server's "Address devices use" setting. Until
that is set, this lists the addresses it can see and asks which one the
new device will open, and whether to save it.

  --address <address>  the address the new device opens, this time
                       (https://bruv.example, http://192.168.1.20:9870)
  --save               save --address as the "Address devices use" setting
  --url <address>      where the server is (default: the installed
                       service's address, else ` + console.DefaultURL + `)

The server is called as this computer's console, a paired device of its
own that pairs itself the first time.
`

// Command is one run of `pair`.
type Command struct {
	In       io.Reader
	Out, Err io.Writer
	// Interactive is whether a person at a terminal can answer the
	// address question; without one, a missing address means a code with
	// no link.
	Interactive bool
	// Data is where the console keeps its token: the user's own data
	// folder.
	Data datadir.Dir
	// InstalledAddr reads where the installed service listens.
	InstalledAddr func() (string, error)

	lines <-chan string // what is typed, a line at a time
}

// Run does what a `pair` command line asks and returns the exit code.
// args are what follows "pair". ownWindow says the program opened a
// console window for this, which closes when it ends: it waits for Enter
// first, so what happened can be read.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, ownWindow bool) int {
	data, err := datadir.Default()
	if err != nil {
		fmt.Fprintln(stderr, "pair:", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c := &Command{In: stdin, Out: stdout, Err: stderr, Interactive: isTerminal(stdin), Data: data, InstalledAddr: daemon.InstalledAddr}
	code := c.Run(ctx, args)
	if ownWindow && ctx.Err() == nil {
		_, _, _ = c.ask(ctx, "\nPress Enter to close this window.")
	}
	return code
}

// isTerminal is whether r is a person's terminal rather than a file or
// a pipe.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// options are what the command line asked for.
type options struct {
	url, address string
	save         bool
}

func parse(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("pair", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&o.url, "url", "", "")
	flags.StringVar(&o.address, "address", "", "")
	flags.BoolVar(&o.save, "save", false, "")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	switch {
	case flags.NArg() > 0:
		return o, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	case o.save && strings.TrimSpace(o.address) == "":
		return o, errors.New("--save needs --address")
	}
	return o, nil
}

// Run pairs a device and returns the exit code: 0 once one is paired, 1
// when none is (turned away, out of time, cancelled, or a failure), 2 for
// a command line it can't use.
func (c *Command) Run(ctx context.Context, args []string) int {
	o, err := parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(c.Out, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(c.Err, "pair: %v\n\n%s", err, usage)
		return 2
	}
	if c.lines == nil {
		c.lines = readLines(c.In)
	}

	url, err := console.Locate(o.url, c.InstalledAddr)
	if err != nil {
		return c.fail(err)
	}
	client, err := console.Connect(ctx, c.Data, url)
	if err != nil {
		if errors.Is(err, console.ErrNotRunning) {
			fmt.Fprintf(c.Err, "pair: %v\nStart it (bruv service start), or say where it is with --url.\n", err)
			return 1
		}
		return c.fail(err)
	}
	address, err := c.chooseAddress(ctx, client, o)
	if err != nil {
		return c.fail(err)
	}
	return c.pair(ctx, client, address)
}

func (c *Command) fail(err error) int {
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(c.Err, "Cancelled.")
		return 1
	}
	fmt.Fprintln(c.Err, "pair:", err)
	return 1
}

// readLines hands over what is typed a line at a time, so a question can
// be given up on (Ctrl+C, the code running out) while it waits. The
// channel closes at the end of the input.
func readLines(r io.Reader) <-chan string {
	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lines <- strings.TrimSpace(scanner.Text())
		}
	}()
	return lines
}

// ask prints a question and waits for the answer. ok is false at the end
// of the input.
func (c *Command) ask(ctx context.Context, question string) (answer string, ok bool, err error) {
	fmt.Fprint(c.Out, question)
	select {
	case line, open := <-c.lines:
		if !open {
			fmt.Fprintln(c.Out)
		}
		return line, open, nil
	case <-ctx.Done():
		fmt.Fprintln(c.Out)
		return "", false, ctx.Err()
	}
}

// yes is whether an answer to a [y/N] question is yes.
func yes(answer string) bool {
	answer = strings.ToLower(answer)
	return answer == "y" || answer == "yes"
}
