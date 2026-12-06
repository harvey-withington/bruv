package locallink

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

const usage = `Usage: link-local-server [-url http://127.0.0.1:9870]

Has the desktop app use the BRUV Server on this computer, paired with no
code. Run it as the user whose app it is; the app uses the server from
its next start.

-url  the server's loopback address (default: where the installed
      service listens)
`

// Command is `bruv link-local-server`. locate is where the installed
// server is (console.Locate's way); it returns the exit code.
func Command(args []string, locate func(override string) (string, error), stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("link-local-server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	override := flags.String("url", "", "")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	data, err := datadir.Default()
	if err == nil {
		var info connections.ConnectionInfo
		if info, err = link(data, locate, *override); err == nil {
			fmt.Fprintf(stdout, "The desktop app uses %s (%s) from its next start.\n", info.Name, info.URL)
			return 0
		}
	}
	fmt.Fprintf(stderr, "link-local-server: %v\n", err)
	return 1
}

func link(data datadir.Dir, locate func(string) (string, error), override string) (connections.ConnectionInfo, error) {
	url, err := locate(override)
	if err != nil {
		return connections.ConnectionInfo{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := console.Running(ctx, url); err != nil {
		return connections.ConnectionInfo{}, err
	}
	store, err := connections.Open(data)
	if err != nil {
		return connections.ConnectionInfo{}, err
	}
	info, err := NewLinker(store).Link(ctx, url, true)
	if err != nil {
		return connections.ConnectionInfo{}, err
	}
	// Done by hand counts as done: the app's first start leaves it be.
	if done, err := data.Client(linkedFile); err == nil {
		_ = writeNote(done, url)
	}
	return info, nil
}
