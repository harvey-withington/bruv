// Package launch decides what a BRUV program is this time it is started:
// the desktop app, the server in a terminal, the server as a service the
// system started, or one of the command lines that manage the service and
// its list of vaults, pair a device with it, show it in the tray, link
// the desktop app with it, or say which version this is.
//
// There are two programs: bruv.exe, the desktop app, which does all of
// that; and bruv-server.exe, BRUV Server, which does all but the desktop
// app (it is built without it, so without Wails or WebView2) and is what
// the service runs.
package launch

import (
	"fmt"
	"io/fs"
	"os"
	"slices"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/daemon"
	"github.com/harvey-withington/bruv/app/internal/locallink"
	"github.com/harvey-withington/bruv/app/internal/paircli"
	"github.com/harvey-withington/bruv/app/internal/repocli"
	"github.com/harvey-withington/bruv/app/internal/serve"
	"github.com/harvey-withington/bruv/app/internal/servertray"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
	"github.com/harvey-withington/bruv/app/internal/update"
)

// envMode set to "server" does what the --server argument does, for
// where arguments are awkward to pass.
const envMode = "BRUV_MODE"

type mode int

const (
	desktop        mode = iota // the app in its window
	server                     // the server, in a terminal
	managedServer              // the server, started by the system's service manager
	serviceCommand             // service install | uninstall | start | ...
	repoCommand                // repo list | add | ...
	updateCommand              // update register | apply | ...
	pairCommand                // pair: a new device, from the server's computer
	trayCommand                // tray: the server's icon in the tray, and its sign-in entry
	linkCommand                // link-local-server: the desktop app uses the server on its computer
	versionCommand             // version: say which, and start nothing
)

// versionWords are the ways of asking which version this is.
var versionWords = []string{"version", "--version", "-version", "-v"}

// serverFlags are the spellings of the argument that asks for the server.
var serverFlags = []string{daemon.ServerFlag, "-server"}

// choose says which the program is, and the arguments left for it.
// managed is whether the system's service manager started the process:
// that comes first, since a service has no display to fall back to. A
// program without the desktop app (BRUV Server's) is the server where
// the desktop app would be.
func choose(args []string, getenv func(string) string, managed, withDesktop bool) (mode, []string) {
	withoutFlag := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return slices.Contains(serverFlags, arg) })
	switch {
	case managed:
		return managedServer, withoutFlag
	case len(args) > 0 && args[0] == "service":
		return serviceCommand, args[1:]
	case len(args) > 0 && args[0] == "repo":
		return repoCommand, args[1:]
	case len(args) > 0 && args[0] == "update":
		return updateCommand, args[1:]
	case len(args) > 0 && args[0] == "pair":
		return pairCommand, args[1:]
	case len(args) > 0 && args[0] == "tray":
		return trayCommand, args[1:]
	case len(args) > 0 && args[0] == "link-local-server":
		return linkCommand, args[1:]
	case len(args) > 0 && slices.Contains(versionWords, args[0]):
		return versionCommand, args[1:]
	case len(withoutFlag) != len(args) || getenv(envMode) == "server" || !withDesktop:
		return server, withoutFlag
	}
	return desktop, args
}

// Assets are what the program carries inside it.
type Assets struct {
	// Name is what the program calls itself in usage and errors.
	Name string
	// Frontend is the built frontend.
	Frontend fs.FS
	// TrayIcon is the icon shown in the system tray.
	TrayIcon []byte
	// Desktop runs the desktop app (bridge.Run); nil in BRUV Server's
	// program, which has none.
	Desktop func(frontend fs.FS, trayIcon []byte, inTray bool) error
}

// Main runs the program and returns its exit code.
func Main(args []string, assets Assets) int {
	// A CLI that UNCLI runs may start this program to ask about a tool
	// call (a hook): that is answered and the program ends, before
	// anything else starts.
	uncliengine.RunHook()
	name := assets.Name
	binary := serve.Binary{Name: name, Frontend: assets.Frontend}
	chosen, rest := choose(args, os.Getenv, daemon.Managed(), assets.Desktop != nil)
	ownWindow := false
	switch chosen {
	case desktop, managedServer:
	case pairCommand:
		// It asks questions, so it needs a console to read as well.
		ownWindow = ownConsole()
	default:
		// The desktop program is built without a console of its own.
		attachConsole()
	}
	switch chosen {
	case managedServer:
		if err := daemon.Run(binary, rest); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			return 1
		}
		return 0
	case serviceCommand:
		return daemon.NewCommander(os.Stdout, os.Stderr).Run(rest)
	case repoCommand:
		return repocli.Run(rest, os.Stdout, os.Stderr)
	case updateCommand:
		return update.Command(rest, app.Version, os.Stdout, os.Stderr)
	case pairCommand:
		return paircli.Run(rest, os.Stdin, os.Stdout, os.Stderr, ownWindow)
	case trayCommand:
		return servertray.NewCommand(assets.TrayIcon, os.Stdout, os.Stderr).Run(rest)
	case linkCommand:
		locate := func(override string) (string, error) { return console.Locate(override, daemon.InstalledAddr) }
		return locallink.Command(rest, locate, os.Stdout, os.Stderr)
	case versionCommand:
		fmt.Fprintln(os.Stdout, versionLine())
		return 0
	case server:
		return serve.Main(binary, rest)
	}
	if err := assets.Desktop(assets.Frontend, assets.TrayIcon, slices.Contains(rest, update.TrayFlag)); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		return 1
	}
	return 0
}

// versionLine is what `bruv version` says.
func versionLine() string {
	line := "BRUV " + app.Version
	if build := app.BuildDate; build != "" {
		line += " (built " + build + ")"
	}
	return line
}
