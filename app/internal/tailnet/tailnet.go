// Package tailnet sets up https for a BRUV on this computer with
// Tailscale Serve, when Tailscale is installed: a phone needs https to
// install BRUV, keep cards offline and get notifications. It is a helper
// only. Nothing is trusted for being on a tailnet: devices are still
// paired (decision 0008), and any other way to https works as well.
package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/device"
)

// ErrNotInstalled is any call on a computer without the tailscale command.
var ErrNotInstalled = errors.New("Tailscale isn't installed on this computer")

// httpsPorts are the ports Tailscale Serve offers https on, in the order
// BRUV takes them: 443 first, so the address needs no port.
var httpsPorts = []int{443, 8443, 10000}

// runLimit bounds one call of the tailscale command. Serve waits for
// someone to enable https on the tailnet when it isn't yet; that is
// reported, not waited for.
const runLimit = 20 * time.Second

// Runner runs the tailscale command with args and returns what it printed.
type Runner func(ctx context.Context, args ...string) ([]byte, error)

// TailscaleStatus is how Tailscale stands on this computer, for one local port.
type TailscaleStatus struct {
	// Installed is true where the tailscale command is.
	Installed bool `json:"installed"`
	// Running is true when this computer is connected to its tailnet.
	Running bool `json:"running"`
	// URL is the https address Tailscale Serve already gives the port;
	// "" when it gives none.
	URL string `json:"url"`
}

// Tailnet is the tailscale command on this computer.
type Tailnet struct {
	run Runner
}

// New finds the tailscale command; without one every call says
// ErrNotInstalled.
func New() *Tailnet {
	path := find()
	if path == "" {
		return &Tailnet{run: func(context.Context, ...string) ([]byte, error) { return nil, ErrNotInstalled }}
	}
	return &Tailnet{run: func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, path, args...)
		device.HideConsole(cmd)
		return cmd.CombinedOutput()
	}}
}

// With is a Tailnet that runs the command through run, for tests.
func With(run Runner) *Tailnet { return &Tailnet{run: run} }

// find is the tailscale command: on the PATH, else where its Windows
// installer puts it.
func find() string {
	if path, err := exec.LookPath("tailscale"); err == nil {
		return path
	}
	if dir := os.Getenv("ProgramFiles"); dir != "" {
		path := filepath.Join(dir, "Tailscale", "tailscale.exe")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// status is what `tailscale status --json` says that BRUV needs.
type status struct {
	BackendState string `json:"BackendState"`
	Self         struct {
		DNSName string `json:"DNSName"`
	} `json:"Self"`
}

// serveConfig is what `tailscale serve status --json` says that BRUV
// needs: each https host:port and where its handlers send requests.
type serveConfig struct {
	TCP map[string]struct {
		HTTPS bool `json:"HTTPS"`
	} `json:"TCP"`
	Web map[string]struct {
		Handlers map[string]struct {
			Proxy string `json:"Proxy"`
		} `json:"Handlers"`
	} `json:"Web"`
}

// Inspect says how Tailscale stands, and the https address it already
// gives localPort, if any.
func (t *Tailnet) Inspect(ctx context.Context, localPort int) (TailscaleStatus, error) {
	self, err := t.self(ctx)
	if errors.Is(err, ErrNotInstalled) {
		return TailscaleStatus{}, nil
	}
	if err != nil {
		return TailscaleStatus{Installed: true}, err
	}
	out := TailscaleStatus{Installed: true, Running: self.BackendState == "Running"}
	if !out.Running {
		return out, nil
	}
	config, err := t.serving(ctx)
	if err != nil {
		return out, err
	}
	out.URL, _ = config.urlFor(localPort)
	return out, nil
}

// Serve has Tailscale Serve give localPort an https address, unless it
// gives it one already, and returns that address.
func (t *Tailnet) Serve(ctx context.Context, localPort int) (string, error) {
	self, err := t.self(ctx)
	if err != nil {
		return "", err
	}
	if self.BackendState != "Running" {
		return "", errors.New("Tailscale isn't connected: sign in to it first")
	}
	config, err := t.serving(ctx)
	if err != nil {
		return "", err
	}
	if url, ok := config.urlFor(localPort); ok {
		return url, nil
	}
	port, ok := config.freePort()
	if !ok {
		return "", errors.New("Tailscale Serve already uses every port it offers https on (443, 8443 and 10000) for something else")
	}
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	target := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort))
	if out, err := t.run(ctx, "serve", "--bg", "--https="+strconv.Itoa(port), target); err != nil {
		return "", commandError(out, err)
	}
	return httpsURL(strings.TrimSuffix(self.Self.DNSName, "."), port), nil
}

func (t *Tailnet) self(ctx context.Context) (status, error) {
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	out, err := t.run(ctx, "status", "--json")
	var s status
	if err != nil {
		// A computer signed out of Tailscale says so and exits 1; its
		// JSON is still there.
		if json.Unmarshal(out, &s) == nil && s.BackendState != "" {
			return s, nil
		}
		return s, commandError(out, err)
	}
	if err := json.Unmarshal(out, &s); err != nil {
		return s, fmt.Errorf("Tailscale's status isn't what BRUV expected: %w", err)
	}
	return s, nil
}

func (t *Tailnet) serving(ctx context.Context) (serveConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	out, err := t.run(ctx, "serve", "status", "--json")
	var c serveConfig
	if err != nil {
		return c, commandError(out, err)
	}
	if strings.TrimSpace(string(out)) == "" {
		return c, nil
	}
	if err := json.Unmarshal(out, &c); err != nil {
		return c, fmt.Errorf("Tailscale Serve's settings aren't what BRUV expected: %w", err)
	}
	return c, nil
}

// urlFor is the https address whose root is sent to localPort on this
// computer, if one is.
func (c serveConfig) urlFor(localPort int) (string, bool) {
	for hostPort, web := range c.Web {
		if !reachesLocal(web.Handlers["/"].Proxy, localPort) {
			continue
		}
		host, port, err := net.SplitHostPort(hostPort)
		if err != nil {
			continue
		}
		n, _ := strconv.Atoi(port)
		return httpsURL(host, n), true
	}
	return "", false
}

// freePort is the first https port Tailscale Serve offers that nothing
// is served on yet.
func (c serveConfig) freePort() (int, bool) {
	for _, port := range httpsPorts {
		if _, used := c.TCP[strconv.Itoa(port)]; !used {
			return port, true
		}
	}
	return 0, false
}

// reachesLocal says whether a proxy target is localPort on this computer.
func reachesLocal(proxy string, localPort int) bool {
	if proxy == "" {
		return false
	}
	if !strings.Contains(proxy, "://") {
		proxy = "http://" + proxy
	}
	u, err := url.Parse(proxy)
	if err != nil {
		return false
	}
	local := []string{"127.0.0.1", "localhost", "::1"}
	return slices.Contains(local, strings.ToLower(u.Hostname())) && u.Port() == strconv.Itoa(localPort)
}

func httpsURL(host string, port int) string {
	if port == 443 {
		return "https://" + host
	}
	return "https://" + net.JoinHostPort(host, strconv.Itoa(port))
}

// commandError is a failed tailscale command, with what it said: that is
// where it explains, with a link to follow, that https is not enabled on
// the tailnet yet.
func commandError(out []byte, err error) error {
	if errors.Is(err, ErrNotInstalled) {
		return err
	}
	said := strings.TrimSpace(string(out))
	if said == "" {
		return fmt.Errorf("tailscale: %w", err)
	}
	return fmt.Errorf("tailscale: %s", said)
}
