package daemon

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/kardianos/service"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/logging"
	"github.com/harvey-withington/bruv/app/internal/serve"
	"github.com/harvey-withington/bruv/app/internal/signedin"
)

// ServedAddr is where an installed service listens unless told otherwise:
// every address of the machine, since a service is there for other
// devices to reach.
const ServedAddr = "0.0.0.0:9870"

// ServerFlag is the argument that makes the desktop binary run as the
// server; the service is installed with it.
const ServerFlag = "--server"

const usage = `Usage: service <command>

Commands:
  install [-addr host:port] [-data <folder>] [-repo <folder>] [-grant <account>] [-grant-signed-in]
            Install BRUV Server as a service and start it. Run again to
            change its settings or after replacing the program.
  uninstall Stop the service and remove it (data and vaults are left alone)
  start | stop | restart | status

-addr  the address to listen on (default ` + ServedAddr + `)
-data  the server's data folder (default, on Windows, %PROGRAMDATA%\` + machineFolder + `)
-repo  a vault folder to serve: the vault in it, or a new one made there
-grant on Windows, another account (DOMAIN\user) that may start, stop and
       restart the service without being an administrator; the account
       installing always may. Give it more than once for more accounts.
-grant-signed-in
       on Windows, the user signed in at this screen may too: the one an
       installer elevated with another administrator's password is for
`

// machineFolder is the data folder's name under the machine-wide
// application data folder.
const machineFolder = "bruv-2"

// manager is the system's service manager, for one service.
type manager interface {
	Install() error
	Uninstall() error
	Start() error
	Stop() error
	Restart() error
	Status() (service.Status, error)
}

// Commander does what a `service` command line asks.
type Commander struct {
	Stdout, Stderr io.Writer

	// The rest are how it reaches the system; tests replace them.
	getenv func(string) string
	goos   string
	// manager is the service, to be installed with these arguments.
	manager func(args []string) (manager, error)
	// update points a service that is already installed at this program
	// and these arguments, keeping the account it logs on as. existed is
	// false when there is none.
	update func(args []string) (account string, existed bool, err error)
	// installed is the arguments the installed service is started with,
	// nil when there is none.
	installed func() ([]string, error)
	// grant lets the installing account and these others control the
	// installed service, and returns their names.
	grant func(accounts []string) ([]string, error)
	// signedIn is the user signed in to this process's session
	// (DOMAIN\user), "" when there is none.
	signedIn func() (string, error)
}

// NewCommander is the commander for the system this process runs on.
func NewCommander(stdout, stderr io.Writer) *Commander {
	return &Commander{
		Stdout: stdout,
		Stderr: stderr,
		getenv: os.Getenv,
		goos:   runtime.GOOS,
		manager: func(args []string) (manager, error) {
			return service.New(&program{}, config(args))
		},
		update:    updateInstalled,
		installed: installedArgs,
		grant:     grantServiceControl,
		signedIn:  signedInAccount,
	}
}

// Run does one command and returns the exit code. args are what follows
// "service".
func (c *Commander) Run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.Stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "install":
		err = c.install(args[1:])
	case "uninstall", "start", "stop", "restart", "status":
		if len(args) != 1 {
			fmt.Fprint(c.Stderr, usage)
			return 2
		}
		err = c.control(args[0])
	case "help", "-h", "-help", "--help":
		fmt.Fprint(c.Stdout, usage)
		return 0
	default:
		fmt.Fprintf(c.Stderr, "service: there is no %q command\n\n%s", args[0], usage)
		return 2
	}
	var misuse usageError
	if errors.As(err, &misuse) {
		fmt.Fprintf(c.Stderr, "service %s: %v\n\n%s", args[0], err, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(c.Stderr, "service %s: %v\n", args[0], err)
		return 1
	}
	return 0
}

// usageError is a command line that can't be acted on.
type usageError struct{ error }

// plan is what an install was asked for.
type plan struct {
	addr string
	data string // "" is the default folder of whoever the service runs as
	repo string // "" adds none
	// grants are accounts, beside the one installing, that may control
	// the service.
	grants []string
}

// args are the arguments the service is started with.
func (p plan) args() []string {
	args := []string{ServerFlag, "-addr", p.addr}
	if p.data != "" {
		args = append(args, "-data", p.data)
	}
	return args
}

func (c *Commander) plan(args []string) (plan, error) {
	var p plan
	flags := flag.NewFlagSet("service install", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&p.addr, "addr", ServedAddr, "")
	flags.StringVar(&p.data, "data", "", "")
	flags.StringVar(&p.data, "config", "", "")
	flags.StringVar(&p.repo, "repo", "", "")
	grantSignedIn := flags.Bool("grant-signed-in", false, "")
	flags.Func("grant", "", func(account string) error {
		if account = strings.TrimSpace(account); account == "" {
			return errors.New("-grant needs an account")
		}
		p.grants = append(p.grants, account)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return plan{}, usageError{err}
	}
	if flags.NArg() > 0 {
		return plan{}, usageError{fmt.Errorf("unexpected argument %q", flags.Arg(0))}
	}
	if *grantSignedIn {
		// No one signed in (the updater, running as SYSTEM) adds no one:
		// an update keeps the grants given before.
		account, err := c.signedIn()
		if err != nil {
			return plan{}, fmt.Errorf("finding who is signed in: %w", err)
		}
		if account != "" {
			p.grants = append(p.grants, account)
		}
	}
	if err := c.keepInstalled(flags, &p); err != nil {
		return plan{}, err
	}
	if _, _, err := net.SplitHostPort(p.addr); err != nil {
		return plan{}, usageError{fmt.Errorf("-addr %q isn't host:port", p.addr)}
	}
	// A fresh Windows service runs as LocalSystem, whose own settings
	// folder is deep in System32 where nobody would find it; and whoever
	// installs is seldom whoever the service runs as. The machine-wide
	// folder is the same whichever account it is.
	if p.data == "" && c.goos == "windows" {
		if machine := c.getenv("PROGRAMDATA"); machine != "" {
			p.data = filepath.Join(machine, machineFolder)
		}
	}
	for _, path := range []*string{&p.data, &p.repo} {
		if *path == "" {
			continue
		}
		abs, err := filepath.Abs(*path)
		if err != nil {
			return plan{}, usageError{fmt.Errorf("%q is not a usable folder", *path)}
		}
		*path = abs
	}
	return p, nil
}

// keepInstalled takes the address and data folder an installed service
// already has, where this install doesn't give them. Installing again is
// how every update runs (the installer gives no arguments), and it must
// not move a service an operator put on another port (beside BRUV 1.0,
// say) back to the default one.
func (c *Commander) keepInstalled(flags *flag.FlagSet, p *plan) error {
	given := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["addr"] && (given["data"] || given["config"]) {
		return nil
	}
	current, err := c.installed()
	if err != nil {
		return fmt.Errorf("reading the installed service: %w", err)
	}
	if addr := flagIn(current, "addr"); addr != "" && !given["addr"] {
		p.addr = addr
	}
	if data := flagIn(current, "data", "config"); data != "" && !given["data"] && !given["config"] {
		p.data = data
	}
	return nil
}

// flagIn is the value of the first of these flags in a command line
// (-name value, --name value, -name=value), or "".
func flagIn(args []string, names ...string) string {
	for i, arg := range args {
		name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if !strings.HasPrefix(arg, "-") || !slices.Contains(names, name) {
			continue
		}
		if hasValue {
			return value
		}
		if i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func (c *Commander) install(args []string) error {
	p, err := c.plan(args)
	if err != nil {
		return err
	}
	if p.repo != "" {
		if p.data == "" {
			return usageError{errors.New("-repo needs -data: the vault is added to the list in the service's data folder")}
		}
		if err := addVault(p); err != nil {
			return err
		}
	}

	svc, err := c.manager(p.args())
	if err != nil {
		return err
	}
	// Installing again (every update does) takes the new arguments but
	// keeps the account an operator set the service to log on as, which
	// removing and installing afresh would lose.
	_ = svc.Stop() // nothing to stop on a first install
	account, existed, err := c.update(p.args())
	if err != nil {
		return fmt.Errorf("updating the installed service: %w", err)
	}
	if existed {
		fmt.Fprintf(c.Stdout, "Updated the installed BRUV Server (it logs on as %s).\n", account)
	} else if err := svc.Install(); err != nil {
		return err
	}
	// Whoever installs may start and stop it from then on; failing that
	// only means they need an administrator for it, as before.
	controllers, err := c.grant(p.grants)
	if err != nil {
		fmt.Fprintf(c.Stderr, "BRUV Server is installed, but starting and stopping it will need an administrator: %v\n", err)
	}
	if err := svc.Start(); err != nil {
		fmt.Fprintf(c.Stderr, "BRUV Server is installed but didn't start: %v\nStart it with: service start\n", err)
		return nil
	}
	fmt.Fprintf(c.Stdout, "BRUV Server is installed and running.\n  Address: %s\n", p.addr)
	if p.data != "" {
		data := datadir.At(p.data)
		fmt.Fprintf(c.Stdout, "  Data:    %s\n  Logs:    %s\n", p.data, logging.Dir(data))
	}
	if len(controllers) > 0 {
		fmt.Fprintf(c.Stdout, "  Control: %s may start, stop and restart it\n", strings.Join(controllers, ", "))
	}
	fmt.Fprintln(c.Stdout, "  To connect a device, run on this computer: bruv pair")
	return nil
}

// addVault puts the vault in a folder (making one there if there is
// none) on the list the service will read. Already listed is what was
// wanted.
func addVault(p plan) error {
	svc, err := app.New(app.Options{Data: datadir.At(p.data)})
	if err != nil {
		return err
	}
	defer svc.Close()
	_, err = svc.Server().CreateRepo(app.RepoDraft{Path: p.repo, Name: filepath.Base(p.repo)})
	if err != nil && core.CodeOf(err) != core.ErrConflict {
		return fmt.Errorf("adding the vault at %s: %w", p.repo, err)
	}
	return nil
}

func (c *Commander) control(action string) error {
	svc, err := c.manager(nil)
	if err != nil {
		return err
	}
	switch action {
	case "uninstall":
		_ = svc.Stop() // already stopped is fine
		if err := svc.Uninstall(); err != nil {
			return err
		}
		fmt.Fprintln(c.Stdout, "BRUV Server is uninstalled. Its data and the vaults were left alone.")
	case "start":
		if err := svc.Start(); err != nil {
			return err
		}
		fmt.Fprintln(c.Stdout, "BRUV Server is started.")
	case "stop":
		if err := svc.Stop(); err != nil {
			return err
		}
		fmt.Fprintln(c.Stdout, "BRUV Server is stopped.")
	case "restart":
		if err := svc.Restart(); err != nil {
			return err
		}
		fmt.Fprintln(c.Stdout, "BRUV Server is restarted.")
	case "status":
		status, err := svc.Status()
		if errors.Is(err, service.ErrNotInstalled) {
			fmt.Fprintln(c.Stdout, "not installed")
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Fprintln(c.Stdout, statusWord(status))
	}
	return nil
}

func statusWord(status service.Status) string {
	switch status {
	case service.StatusRunning:
		return "running"
	case service.StatusStopped:
		return "stopped"
	}
	return "unknown"
}

// signedInAccount is the user signed in at this screen, or "".
func signedInAccount() (string, error) {
	account, ok, err := signedin.Current()
	if err != nil || !ok {
		return "", err
	}
	return account.Name, nil
}

// InstalledAddr is the address the installed service listens on (its
// -addr), or "" when no service is installed. It is how a program on
// this machine (bruv pair, the tray) finds the server.
func InstalledAddr() (string, error) {
	args, err := installedArgs()
	if err != nil || args == nil {
		return "", err
	}
	return addrOf(args), nil
}

// addrOf is the address a service started with these arguments listens
// on.
func addrOf(args []string) string {
	if addr := flagIn(args, "addr"); addr != "" {
		return addr
	}
	return serve.DefaultAddr
}
