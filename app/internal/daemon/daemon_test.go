package daemon

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kardianos/service"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/serve"
)

// fakeManager is a service manager that only writes down what it was
// asked: no test may touch this machine's services.
type fakeManager struct {
	calls    []string
	startErr error
	status   service.Status
	statErr  error
}

func (m *fakeManager) note(call string) error { m.calls = append(m.calls, call); return nil }
func (m *fakeManager) Install() error         { return m.note("install") }
func (m *fakeManager) Uninstall() error       { return m.note("uninstall") }
func (m *fakeManager) Stop() error            { return m.note("stop") }
func (m *fakeManager) Restart() error         { return m.note("restart") }
func (m *fakeManager) Start() error {
	_ = m.note("start")
	return m.startErr
}
func (m *fakeManager) Status() (service.Status, error) { return m.status, m.statErr }

// rig is a commander on a fake system.
type rig struct {
	*Commander
	manager     *fakeManager
	out, errs   bytes.Buffer
	installedAs []string // the arguments the service was last given
	existing    bool     // a service is already installed
	current     []string // the arguments the installed one runs with
	updated     [][]string
	granted     [][]string // the accounts each install let control the service
	grantErr    error
}

func newRig(t *testing.T, goos string, env map[string]string) *rig {
	t.Helper()
	r := &rig{manager: &fakeManager{}}
	r.Commander = &Commander{
		Stdout: &r.out,
		Stderr: &r.errs,
		getenv: func(name string) string { return env[name] },
		goos:   goos,
		manager: func(args []string) (manager, error) {
			r.installedAs = args
			return r.manager, nil
		},
		update: func(args []string) (string, bool, error) {
			if !r.existing {
				return "", false, nil
			}
			r.updated = append(r.updated, args)
			return `.\bruv`, true, nil
		},
		installed: func() ([]string, error) { return r.current, nil },
		grant: func(accounts []string) ([]string, error) {
			r.granted = append(r.granted, accounts)
			if r.grantErr != nil {
				return nil, r.grantErr
			}
			return append([]string{`DEVIANT\harvey`}, accounts...), nil
		},
		signedIn: func() (string, error) { return "", nil },
	}
	return r
}

func TestInstallOnWindowsKeepsItsDataInTheMachineWideFolder(t *testing.T) {
	machine := t.TempDir()
	r := newRig(t, "windows", map[string]string{"PROGRAMDATA": machine})
	if code := r.Run([]string{"install"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	data := filepath.Join(machine, "bruv-2")
	want := []string{"--server", "-addr", "0.0.0.0:9870", "-data", data}
	if !reflect.DeepEqual(r.installedAs, want) {
		t.Errorf("installed with %v, want %v", r.installedAs, want)
	}
	if !reflect.DeepEqual(r.manager.calls, []string{"stop", "install", "start"}) {
		t.Errorf("calls = %v", r.manager.calls)
	}
	for _, want := range []string{"installed and running", "0.0.0.0:9870", data, filepath.Join(data, "logs"), "bruv pair", `DEVIANT\harvey may start, stop and restart it`} {
		if !strings.Contains(r.out.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, r.out.String())
		}
	}
}

func TestInstallElsewhereLeavesTheDataFolderToWhoeverRunsIt(t *testing.T) {
	r := newRig(t, "linux", nil)
	if code := r.Run([]string{"install", "-addr", "127.0.0.1:9000"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if want := []string{"--server", "-addr", "127.0.0.1:9000"}; !reflect.DeepEqual(r.installedAs, want) {
		t.Errorf("installed with %v, want %v", r.installedAs, want)
	}
}

func TestInstallAddsTheVaultToTheListTheServiceReads(t *testing.T) {
	data := t.TempDir()
	vault := filepath.Join(t.TempDir(), "Home")
	r := newRig(t, "windows", nil)
	for range 2 { // installing again is how a service is updated: the vault is already there
		if code := r.Run([]string{"install", "-data", data, "-repo", vault}); code != 0 {
			t.Fatalf("install = %d: %s", code, r.errs.String())
		}
	}
	svc, err := app.New(app.Options{Data: datadir.At(data)})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	repos := svc.Server().ListRepos()
	if len(repos) != 1 || repos[0].Name != "Home" || repos[0].Path != vault {
		t.Errorf("repos = %+v", repos)
	}
	if _, err := os.Stat(filepath.Join(vault, "manifest.json")); err != nil {
		t.Errorf("no vault was made: %v", err)
	}
}

func TestInstallingAgainUpdatesInPlaceAndKeepsTheAccount(t *testing.T) {
	r := newRig(t, "windows", nil)
	r.existing = true
	data := t.TempDir()
	if code := r.Run([]string{"install", "-config", data}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if !reflect.DeepEqual(r.manager.calls, []string{"stop", "start"}) {
		t.Errorf("calls = %v, want no fresh install", r.manager.calls)
	}
	if len(r.updated) != 1 || !reflect.DeepEqual(r.updated[0], []string{"--server", "-addr", "0.0.0.0:9870", "-data", data}) {
		t.Errorf("updated with %v", r.updated)
	}
	if !strings.Contains(r.out.String(), `logs on as .\bruv`) {
		t.Errorf("the report = %q", r.out.String())
	}
}

// Every update installs again with no arguments: a service put on another
// port, or given another data folder, keeps them unless they are given.
func TestInstallingAgainKeepsTheAddressAndDataItWasGiven(t *testing.T) {
	r := newRig(t, "windows", map[string]string{"PROGRAMDATA": t.TempDir()})
	r.existing = true
	data := t.TempDir()
	r.current = []string{"--server", "-addr", "0.0.0.0:9871", "-data", data}
	if code := r.Run([]string{"install"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if len(r.updated) != 1 || !reflect.DeepEqual(r.updated[0], r.current) {
		t.Errorf("updated with %v, want %v", r.updated, r.current)
	}

	r.current = []string{"--server", "--addr=127.0.0.1:9000", "--config", data}
	if code := r.Run([]string{"install", "-addr", "0.0.0.0:9872"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if want := []string{"--server", "-addr", "0.0.0.0:9872", "-data", data}; !reflect.DeepEqual(r.updated[1], want) {
		t.Errorf("updated with %v, want %v", r.updated[1], want)
	}
}

func TestAnInstallThatWillNotStartIsStillInstalledAndSaysSo(t *testing.T) {
	r := newRig(t, "linux", nil)
	r.manager.startErr = errors.New("access denied")
	if code := r.Run([]string{"install"}); code != 0 {
		t.Fatalf("install = %d", code)
	}
	if !strings.Contains(r.errs.String(), "installed but didn't start: access denied") || strings.Contains(r.out.String(), "running") {
		t.Errorf("out %q, err %q", r.out.String(), r.errs.String())
	}
}

func TestInstallRefusesWhatItCannotUse(t *testing.T) {
	for name, args := range map[string][]string{
		"an address with no port": {"install", "-addr", "localhost"},
		"a stray argument":        {"install", "now"},
		"an unknown flag":         {"install", "-nope"},
		"a vault with no data":    {"install", "-repo", "vault"}, // on linux, where there is no default
		"no command":              {},
		"an unknown command":      {"reinstall"},
		"a control with a word":   {"start", "now"},
	} {
		r := newRig(t, "linux", nil)
		if code := r.Run(args); code != 2 || !strings.Contains(r.errs.String(), "Usage: service") {
			t.Errorf("%s: %d %q", name, code, r.errs.String())
		}
		if len(r.manager.calls) != 0 {
			t.Errorf("%s: the service was touched: %v", name, r.manager.calls)
		}
	}
}

func TestControlCommands(t *testing.T) {
	for action, want := range map[string][]string{
		"uninstall": {"stop", "uninstall"},
		"start":     {"start"},
		"stop":      {"stop"},
		"restart":   {"restart"},
	} {
		r := newRig(t, "windows", nil)
		if code := r.Run([]string{action}); code != 0 || !reflect.DeepEqual(r.manager.calls, want) {
			t.Errorf("%s: %d, calls %v, err %q", action, code, r.manager.calls, r.errs.String())
		}
	}

	r := newRig(t, "windows", nil)
	r.manager.startErr = errors.New("the service is disabled")
	if code := r.Run([]string{"start"}); code != 1 || !strings.Contains(r.errs.String(), "service start: the service is disabled") {
		t.Errorf("a failed start = %d %q", code, r.errs.String())
	}
}

func TestStatus(t *testing.T) {
	for want, set := range map[string]func(*fakeManager){
		"running":       func(m *fakeManager) { m.status = service.StatusRunning },
		"stopped":       func(m *fakeManager) { m.status = service.StatusStopped },
		"unknown":       func(m *fakeManager) { m.status = service.StatusUnknown },
		"not installed": func(m *fakeManager) { m.statErr = service.ErrNotInstalled },
	} {
		r := newRig(t, "windows", nil)
		set(r.manager)
		if code := r.Run([]string{"status"}); code != 0 || strings.TrimSpace(r.out.String()) != want {
			t.Errorf("status = %d %q, want %q", code, r.out.String(), want)
		}
	}
}

func TestTheServiceServesUntilStoppedAndWaitsForTheShutdown(t *testing.T) {
	serving := make(chan serve.Config, 1)
	finished := false
	p := &program{
		binary: serve.Binary{Name: "bruv"},
		args:   []string{"-addr", "127.0.0.1:0", "-data", t.TempDir()},
		run: func(c serve.Config, stop <-chan struct{}, _ func(string)) error {
			serving <- c
			<-stop
			time.Sleep(20 * time.Millisecond) // shutting down in order takes a moment
			finished = true
			return nil
		},
	}
	if err := p.Start(nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-serving:
	case <-time.After(5 * time.Second):
		t.Fatal("the server was never started")
	}
	if err := p.Stop(nil); err != nil {
		t.Fatal(err)
	}
	if !finished {
		t.Error("Stop returned before the server had shut down")
	}
	if err := p.Stop(nil); err != nil { // a second stop is harmless
		t.Fatal(err)
	}
}

func TestTheServiceFailsToStartOnArgumentsItCannotUse(t *testing.T) {
	p := &program{binary: serve.Binary{Name: "bruv"}, args: []string{"-addr", "nowhere"}}
	if err := p.Start(nil); err == nil {
		t.Error("started")
	}
	if err := p.Stop(nil); err != nil {
		t.Errorf("stopping what never started = %v", err)
	}
}
