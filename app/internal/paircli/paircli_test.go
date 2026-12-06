package paircli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/remote"
)

// output is what the command prints, read while it runs.
type output struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.Write(p)
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}

// rig is `pair` run against a server on loopback, with a keyboard.
type rig struct {
	svc       *app.Service
	url       string
	keys      *io.PipeWriter
	out, errs *output
	cmd       *Command
	done      chan int
}

func newRig(t *testing.T, interactive bool) *rig {
	t.Helper()
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	server := httptest.NewServer(remote.NewHandler(svc, remote.Options{LocalPair: true}))
	t.Cleanup(server.Close)
	keysIn, keys := io.Pipe()
	t.Cleanup(func() { keys.Close() })
	r := &rig{svc: svc, url: server.URL, keys: keys, out: &output{}, errs: &output{}, done: make(chan int, 1)}
	r.cmd = &Command{In: keysIn, Out: r.out, Err: r.errs, Interactive: interactive, Data: datadir.At(t.TempDir())}
	return r
}

func (r *rig) start(ctx context.Context, args ...string) {
	go func() { r.done <- r.cmd.Run(ctx, append([]string{"--url", r.url}, args...)) }()
}

// waitFor waits until the output says something, and returns all of it.
func (r *rig) waitFor(t *testing.T, text string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if out := r.out.String(); strings.Contains(out, text) {
			return out
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("waited for %q; the output is:\n%s\n%s", text, r.out.String(), r.errs.String())
	return ""
}

func (r *rig) exit(t *testing.T) int {
	t.Helper()
	select {
	case code := <-r.done:
		return code
	case <-time.After(10 * time.Second):
		t.Fatalf("still running:\n%s", r.out.String())
		return -1
	}
}

var codeLine = regexp.MustCompile(`type:\n  ([A-Z0-9]+)\n`)

func (r *rig) code(t *testing.T) string {
	t.Helper()
	match := codeLine.FindStringSubmatch(r.waitFor(t, "Waiting for the device"))
	if match == nil {
		t.Fatalf("no code in:\n%s", r.out.String())
	}
	return match[1]
}

func TestPairShowsTheCodeAndAllowsTheDeviceThatUsesIt(t *testing.T) {
	r := newRig(t, false)
	r.start(context.Background(), "--address", "https://bruv.example:8443/", "--save")
	code := r.code(t)
	out := r.out.String()
	for _, want := range []string{"Saved: new devices open https://bruv.example:8443", "https://bruv.example:8443/#/pair/" + code, "█"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	prefs, _ := r.svc.Server().GetPreferences()
	if prefs.DeviceAddress != "https://bruv.example:8443" {
		t.Errorf("saved %q", prefs.DeviceAddress)
	}

	if _, _, err := r.svc.Pairer().Request("192.168.1.9", code, "Phone", false); err != nil {
		t.Fatal(err)
	}
	r.waitFor(t, "Allow Phone (from 192.168.1.9)? [y/N]")
	_, _ = io.WriteString(r.keys, "y\n")
	if code := r.exit(t); code != 0 {
		t.Fatalf("exit %d: %s", code, r.errs.String())
	}
	r.waitFor(t, "Phone is paired.")
	names := []string{}
	for _, d := range r.svc.Devices().List() {
		names = append(names, d.Name)
	}
	if len(names) != 2 || !strings.Contains(strings.Join(names, ","), "Phone") {
		t.Errorf("devices = %v, want the console and Phone", names)
	}
}

func TestPairAsksForAnAddressAndTurnsTheDeviceAway(t *testing.T) {
	r := newRig(t, true)
	r.svc.SetListenAddress("127.0.0.1:9897") // nothing another device could use
	r.start(context.Background())
	r.waitFor(t, "can't see an address")
	_, _ = io.WriteString(r.keys, "ripped.example:9871\n")
	r.waitFor(t, "Save http://ripped.example:9871 as the address devices use")
	_, _ = io.WriteString(r.keys, "\n")
	code := r.code(t)
	if !strings.Contains(r.out.String(), "http://ripped.example:9871/#/pair/"+code) {
		t.Errorf("no link:\n%s", r.out.String())
	}

	id, _, err := r.svc.Pairer().Request("127.0.0.1", code, "Laptop", true)
	if err != nil {
		t.Fatal(err)
	}
	r.waitFor(t, "Allow Laptop (from this computer)?")
	_, _ = io.WriteString(r.keys, "n\n")
	if code := r.exit(t); code != 1 {
		t.Errorf("exit %d", code)
	}
	r.waitFor(t, "Laptop was turned away.")
	if _, err := r.svc.Pairer().Answer(id, true); !errors.Is(err, devices.ErrAnswered) {
		t.Errorf("the request wasn't answered: %v", err)
	}
	prefs, _ := r.svc.Server().GetPreferences()
	if prefs.DeviceAddress != "http://ripped.example:9871" {
		t.Errorf("saved %q", prefs.DeviceAddress)
	}
}

func TestPairWithNoAddressAndNobodyToAskGivesOnlyTheCode(t *testing.T) {
	r := newRig(t, false)
	ctx, cancel := context.WithCancel(context.Background())
	r.start(ctx)
	code := r.code(t)
	if strings.Contains(r.out.String(), "/#/pair/") || !strings.Contains(r.out.String(), "isn't set") {
		t.Errorf("output:\n%s", r.out.String())
	}
	// Ctrl+C closes the code.
	cancel()
	if exit := r.exit(t); exit != 1 {
		t.Errorf("exit %d", exit)
	}
	if !strings.Contains(r.errs.String(), "Cancelled.") {
		t.Errorf("errors: %q", r.errs.String())
	}
	if _, _, err := r.svc.Pairer().Request("192.168.1.9", code, "Phone", false); !errors.Is(err, devices.ErrBadCode) {
		t.Errorf("the code still works after Ctrl+C: %v", err)
	}
}

func TestPairCommandLine(t *testing.T) {
	r := newRig(t, false)
	if code := r.cmd.Run(context.Background(), []string{"--help"}); code != 0 || !strings.Contains(r.out.String(), "Usage: pair") {
		t.Errorf("--help = %d: %s", code, r.out.String())
	}
	for _, args := range [][]string{{"--save"}, {"now"}, {"--bogus"}} {
		if code := r.cmd.Run(context.Background(), args); code != 2 {
			t.Errorf("%v = %d", args, code)
		}
	}
	if code := r.cmd.Run(context.Background(), []string{"--url", r.url, "--address", "ftp://nope"}); code != 1 || !strings.Contains(r.errs.String(), "isn't an address") {
		t.Errorf("a bad address = %d: %s", code, r.errs.String())
	}
}

func TestPairSaysWhenTheServerIsntRunning(t *testing.T) {
	r := newRig(t, false)
	server := httptest.NewServer(nil)
	url := server.URL
	server.Close()
	if code := r.cmd.Run(context.Background(), []string{"--url", url}); code != 1 || !strings.Contains(r.errs.String(), "isn't running") {
		t.Errorf("= %d: %s", code, r.errs.String())
	}
}
