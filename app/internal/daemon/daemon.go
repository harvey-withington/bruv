// Package daemon runs BRUV Server as a service of the operating system
// (the Windows service manager, launchd, systemd): installing it,
// starting and stopping it, and being it when the system starts the
// program. Only this package imports the service library.
package daemon

import (
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/kardianos/service"

	"github.com/harvey-withington/bruv-2.0/app/internal/serve"
)

const (
	// Name is the service's name to the system. It differs from BRUV
	// 1.0's (BRUV-Server), so installing this one never takes over a 1.0
	// service on the same machine.
	Name        = "BRUV-Server-2"
	displayName = "BRUV Server"
	description = "BRUV for the other devices on your network: the vaults on this computer, served over HTTP."
)

// stopTimeout is how long a stop waits for the server to shut down in
// order before the process is let go. The Windows service manager gives
// about twenty seconds.
const stopTimeout = 18 * time.Second

// Managed reports whether the system's service manager started this
// process, rather than a person at a terminal or a double click.
func Managed() bool {
	return !service.Interactive()
}

// Run is the process as the service: it serves until the system says
// stop. args are the arguments the service was installed with.
func Run(binary serve.Binary, args []string) error {
	svc, err := service.New(&program{binary: binary, args: args, run: serve.Run}, config(nil))
	if err != nil {
		return err
	}
	return svc.Run()
}

func config(args []string) *service.Config {
	return &service.Config{Name: Name, DisplayName: displayName, Description: description, Arguments: args}
}

// program is the server as the service manager drives it.
type program struct {
	binary serve.Binary
	args   []string
	run    func(c serve.Config, stop <-chan struct{}, ready func(url string)) error

	stop chan struct{} // closed to ask the server to stop
	done chan struct{} // closed once it has
	once sync.Once
}

// Start begins serving and returns at once: the service manager's thread
// must not be held. Arguments the server can't use fail the start, which
// the system reports.
func (p *program) Start(service.Service) error {
	c, err := serve.Parse(p.binary, p.args, os.Getenv, os.Stderr)
	if err != nil {
		return err
	}
	p.stop = make(chan struct{})
	p.done = make(chan struct{})
	go func() {
		defer close(p.done)
		if err := p.run(c, p.stop, nil); err != nil {
			slog.Error("BRUV Server ended with an error", "error", err)
		}
	}()
	return nil
}

// Stop asks the server to stop and waits for it. A stop from the Windows
// service manager is not a signal, and the process ends when this
// returns: without the wait the server's own shutdown (vaults closed,
// the log flushed) would never run.
func (p *program) Stop(service.Service) error {
	if p.stop == nil {
		return nil // never started
	}
	p.once.Do(func() { close(p.stop) })
	select {
	case <-p.done:
	case <-time.After(stopTimeout):
		slog.Warn("BRUV Server did not stop in time; ending anyway", "waited", stopTimeout)
	}
	return nil
}
