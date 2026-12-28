// Package serve is BRUV without a window: the same service and HTTP server
// the desktop app runs, for a machine other devices connect to. BRUV
// Server's program (cmd/bruv-server) runs it, in a terminal or as the
// installed service, and so does the desktop app's when started with
// --server.
//
// It speaks plain HTTP. To reach it from another machine, bind it to an
// address that machine can see (-addr) on a network you trust, or keep it
// on loopback behind something that adds HTTPS (tailscale serve, a
// reverse proxy).
package serve

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/logging"
	"github.com/harvey-withington/bruv/app/internal/remote"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// The environment variables that set what a flag doesn't.
const (
	envAddr    = "BRUV_ADDR"
	envOrigins = "BRUV_ORIGINS"
	// envToken is a development aid: a fixed token accepted beside the
	// paired devices', so a scratch server can be driven without pairing.
	envToken = "BRUV_TOKEN"
)

// DefaultAddr is where the server listens unless told otherwise: this
// machine only.
const DefaultAddr = "127.0.0.1:9870"

// Binary is what the program running the server brings to it.
type Binary struct {
	// Name is what the program is called in its usage and its errors.
	Name string
	// Frontend is the frontend built into the program, if one is; the
	// -frontend flag serves a folder instead.
	Frontend fs.FS
}

// Config is what the server was asked to do.
type Config struct {
	name      string
	embedded  fs.FS
	addr      string
	data      string   // the data folder; "" is the default one
	repo      string   // a vault folder to add to the list, if it isn't there
	frontend  string   // a folder holding the built frontend, served instead of the embedded one
	origins   []string // other origins that may call the API
	listed    []string // those of them the operator listed
	localPair bool
	token     string // envToken
}

// Parse reads the flags, and the environment for what they leave unset.
// A flag wins over its variable.
func Parse(binary Binary, args []string, getenv func(string) string, usage io.Writer) (Config, error) {
	c := Config{name: binary.Name, embedded: binary.Frontend}
	var origins string
	flags := flag.NewFlagSet(binary.Name, flag.ContinueOnError)
	flags.SetOutput(usage)
	flags.StringVar(&c.addr, "addr", "", "address to listen on (default "+DefaultAddr+", or $"+envAddr+")")
	flags.StringVar(&c.data, "data", "", "folder for what isn't in a vault: devices, the vault list (default the user's, or $"+datadir.EnvOverride+")")
	flags.StringVar(&c.data, "config", "", "the same as -data (its name in BRUV 1.0)")
	flags.StringVar(&c.repo, "repo", "", "a vault folder to add to the list if it isn't there yet")
	flags.StringVar(&c.frontend, "frontend", "", "folder holding a built frontend (app/frontend/dist) to serve instead of the one built in")
	flags.StringVar(&origins, "origins", "", "comma-separated origins, beside the desktop app's, that may call the API (or $"+envOrigins+")")
	flags.BoolVar(&c.localPair, "local-pair", true, "let a browser or extension on this machine pair without a code")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if flags.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if c.addr == "" {
		c.addr = getenv(envAddr)
	}
	if c.addr == "" {
		c.addr = DefaultAddr
	}
	if _, _, err := net.SplitHostPort(c.addr); err != nil {
		return Config{}, fmt.Errorf("-addr %q isn't host:port", c.addr)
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
			return Config{}, fmt.Errorf("origin %q must be a full origin such as https://bruv.example (there is no wildcard)", origin)
		}
		if !slices.Contains(c.origins, origin) {
			c.origins = append(c.origins, origin)
			c.listed = append(c.listed, origin)
		}
	}
	c.token = getenv(envToken)
	return c, nil
}

// Main runs the server from a terminal until it is interrupted, and
// returns the process's exit code.
func Main(binary Binary, args []string) int {
	c, err := Parse(binary, args, os.Getenv, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", binary.Name, err)
		return 2
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	stop := make(chan struct{})
	go func() {
		<-signals
		close(stop)
	}()
	if err := Run(c, stop, nil); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", binary.Name, err)
		return 1
	}
	return 0
}

// Data is the data folder a config names: the one given, else the user's.
func (c Config) Data() (datadir.Dir, error) {
	if c.data != "" {
		return datadir.At(c.data), nil
	}
	return datadir.Default()
}

// Run serves until stop is closed, then shuts down in order: the HTTP
// server first, so no call reaches a vault that is closing. ready, if
// given, is told the server's address once it is listening.
func Run(c Config, stop <-chan struct{}, ready func(url string)) error {
	data, err := c.Data()
	if err != nil {
		return err
	}
	defer logging.Begin(data, app.Version)()
	svc, err := app.New(app.Options{Data: data, Updater: app.ProgramUpdater()})
	if err != nil {
		return err
	}
	defer svc.Close()
	svc.OpenVaults()
	svc.WatchUpdates()

	if c.repo != "" {
		// Already listed is what was wanted.
		if _, err := svc.Server().CreateRepo(app.RepoDraft{Path: c.repo}); err != nil && core.CodeOf(err) != core.ErrConflict {
			return fmt.Errorf("adding the vault at %s: %w", c.repo, err)
		}
	}

	// The chat engine that drives the CLIs of this computer, for devices
	// with none of their own, when the AI settings say chats run on it
	// (decision 0011). It runs as the account the server does, which
	// must be a person's: UNCLI refuses Windows' service accounts.
	engine := uncliengine.Start(uncliengine.Options{
		DataDir:    filepath.Join(data.Root(), "uncli"),
		Computer:   svc.Name(),
		Origins:    c.origins,
		MCPServers: svc.UncliServers,
		Decide:     svc.UncliDecide,
		Waiting:    func(_, what string) { svc.NotifyChatWaiting(what) },
	})
	defer engine.Close()
	if err := svc.UseUncli(engine); err != nil {
		return err
	}

	// A loopback page the operator listed (a frontend dev server) may
	// pair itself like the server's own page; the desktop app's origins,
	// listed by default, may not.
	opts := remote.Options{Origins: c.origins, LocalPair: c.localPair, LocalPairOrigins: c.listed, Uncli: engine.Handler()}
	opts.Frontend = c.embedded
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
	svc.SetListenAddress(server.Addr())
	svc.CarryOnUncliChats(false)
	slog.Info("BRUV Server is listening", "url", server.URL(), "version", app.Version, "data", data.Root(), "logs", logging.Dir(data), "vaults", len(svc.Server().ListRepos()))
	// The connection token (in the data folder) still pairs a device, but
	// isn't what anyone is sent to: it is never said, and logs get copied
	// around.
	slog.Info("to connect a device, run `" + c.name + " pair` on this computer, or open BRUV in a browser on this computer")
	if ready != nil {
		ready(server.URL())
	}

	<-stop
	slog.Info("BRUV Server is stopping")
	return server.Close()
}
