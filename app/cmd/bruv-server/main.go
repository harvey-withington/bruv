// Command bruv-server is BRUV without a window: the same service and HTTP
// server the desktop app runs, for a machine other devices connect to.
//
// It speaks plain HTTP. To reach it from another machine, bind it to an
// address that machine can see (-addr) on a network you trust, or keep it
// on loopback behind something that adds HTTPS (tailscale serve, a
// reverse proxy).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
)

// The environment variables that set what a flag doesn't.
const (
	envAddr    = "BRUV_ADDR"
	envOrigins = "BRUV_ORIGINS"
	// envToken is a development aid: a fixed token accepted beside the
	// paired devices', so a scratch server can be driven without pairing.
	envToken = "BRUV_TOKEN"
)

const defaultAddr = "127.0.0.1:9870"

// config is what the server was asked to do.
type config struct {
	addr      string
	data      string   // the data folder; "" is the default one
	repo      string   // a vault folder to add to the list, if it isn't there
	frontend  string   // the folder holding the built frontend
	origins   []string // other origins that may call the API
	listed    []string // those of them the operator listed
	localPair bool
	token     string // envToken
}

// parseConfig reads the flags, and the environment for what they leave
// unset. A flag wins over its variable.
func parseConfig(args []string, getenv func(string) string, usage io.Writer) (config, error) {
	var c config
	var origins string
	flags := flag.NewFlagSet("bruv-server", flag.ContinueOnError)
	flags.SetOutput(usage)
	flags.StringVar(&c.addr, "addr", "", "address to listen on (default "+defaultAddr+", or $"+envAddr+")")
	flags.StringVar(&c.data, "data", "", "folder for what isn't in a vault: devices, the vault list (default the user's, or $"+datadir.EnvOverride+")")
	flags.StringVar(&c.data, "config", "", "the same as -data (its name in BRUV 1.0)")
	flags.StringVar(&c.repo, "repo", "", "a vault folder to add to the list if it isn't there yet")
	flags.StringVar(&c.frontend, "frontend", "", "folder holding the built frontend (app/frontend/dist)")
	flags.StringVar(&origins, "origins", "", "comma-separated origins, beside the desktop app's, that may call the API (or $"+envOrigins+")")
	flags.BoolVar(&c.localPair, "local-pair", true, "let a browser or extension on this machine pair without a code")
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}
	if flags.NArg() > 0 {
		return config{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if c.addr == "" {
		c.addr = getenv(envAddr)
	}
	if c.addr == "" {
		c.addr = defaultAddr
	}
	if _, _, err := net.SplitHostPort(c.addr); err != nil {
		return config{}, fmt.Errorf("-addr %q isn't host:port", c.addr)
	}
	if origins == "" {
		origins = getenv(envOrigins)
	}
	c.origins = slices.Clone(remote.DesktopOrigins)
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin == "" {
			continue
		}
		if origin == "*" || !strings.Contains(origin, "://") {
			return config{}, fmt.Errorf("origin %q must be a full origin such as https://bruv.example (there is no wildcard)", origin)
		}
		if !slices.Contains(c.origins, origin) {
			c.origins = append(c.origins, origin)
			c.listed = append(c.listed, origin)
		}
	}
	c.token = getenv(envToken)
	return c, nil
}

func main() {
	c, err := parseConfig(os.Args[1:], os.Getenv, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bruv-server:", err)
		os.Exit(2)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	if err := run(c, stop, nil); err != nil {
		fmt.Fprintln(os.Stderr, "bruv-server:", err)
		os.Exit(1)
	}
}

// run serves until stop says otherwise, then shuts down in order: the
// HTTP server first, so no call reaches a vault that is closing. ready,
// if given, is told the server's address once it is listening.
func run(c config, stop <-chan os.Signal, ready func(url string)) error {
	data := datadir.At(c.data)
	if c.data == "" {
		var err error
		if data, err = datadir.Default(); err != nil {
			return err
		}
	}
	svc, err := app.New(app.Options{Data: data})
	if err != nil {
		return err
	}
	defer svc.Close()
	svc.OpenVaults()

	if c.repo != "" {
		// Already listed is what was wanted.
		if _, err := svc.Server().CreateRepo(app.RepoDraft{Path: c.repo}); err != nil && core.CodeOf(err) != core.ErrConflict {
			return fmt.Errorf("adding the vault at %s: %w", c.repo, err)
		}
	}

	// A loopback page the operator listed (a frontend dev server) may
	// pair itself like the server's own page; the desktop app's origins,
	// listed by default, may not.
	opts := remote.Options{Origins: c.origins, LocalPair: c.localPair, LocalPairOrigins: c.listed}
	if c.frontend != "" {
		opts.Frontend = os.DirFS(c.frontend)
	}
	if c.token != "" {
		opts.Auth = remote.Either{svc.Devices(), remote.StaticToken(c.token)}
		slog.Warn("a fixed token from $" + envToken + " is accepted beside the paired devices'; use it for development only")
	}
	server, err := remote.Listen(c.addr, remote.NewHandler(svc, opts))
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) || strings.Contains(err.Error(), "Only one usage of each socket address") {
			return fmt.Errorf("%s is already in use: another BRUV Server (or an installed service) may be running; stop it or pick another -addr", c.addr)
		}
		return err
	}
	// The connection token's place is said, never the token: logs get
	// copied around.
	slog.Info("BRUV Server is listening", "url", server.URL(), "data", data.Root(), "vaults", len(svc.Server().ListRepos()))
	slog.Info("to connect the first device, give it the connection token in this file", "file", svc.Devices().BootstrapPath())
	if ready != nil {
		ready(server.URL())
	}

	<-stop
	slog.Info("BRUV Server is stopping")
	return server.Close()
}
