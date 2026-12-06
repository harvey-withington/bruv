package servertray

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/console"
)

type commandRig struct {
	*Command
	out, errs  bytes.Buffer
	opened     []string
	registered []string
	answersIn  int // calls before the server answers
	ran        bool
}

func newCommandRig() *commandRig {
	r := &commandRig{}
	r.Command = &Command{
		Stdout: &r.out, Stderr: &r.errs,
		run:    func([]byte) error { r.ran = true; return nil },
		locate: func() (string, error) { return "http://127.0.0.1:9871", nil },
		running: func(context.Context, string) error {
			if r.answersIn > 0 {
				r.answersIn--
				return console.ErrNotRunning
			}
			return nil
		},
		open:       func(target string) error { r.opened = append(r.opened, target); return nil },
		register:   func(program string) error { r.registered = append(r.registered, program); return nil },
		unregister: func() error { r.registered = append(r.registered, "-"); return nil },
		program:    func() (string, error) { return `C:\Program Files\BRUV 2\bruv.exe`, nil },
		wait:       5 * time.Second,
	}
	return r
}

func TestTrayWithNothingMoreShowsTheIcon(t *testing.T) {
	r := newCommandRig()
	if code := r.Run(nil); code != 0 || !r.ran {
		t.Errorf("code %d, ran %v", code, r.ran)
	}
}

func TestTrayPairWaitsForTheServerThenOpensThePairingView(t *testing.T) {
	r := newCommandRig()
	r.answersIn = 1 // just started by the installer
	if code := r.Run([]string{"pair"}); code != 0 {
		t.Fatalf("pair = %d: %s", code, r.errs.String())
	}
	if len(r.opened) != 1 || r.opened[0] != "http://127.0.0.1:9871/#/settings/devices/pair" {
		t.Errorf("opened %v", r.opened)
	}
}

func TestTrayPairGivesUpOnAServerThatNeverAnswers(t *testing.T) {
	r := newCommandRig()
	r.answersIn = 1 << 30
	r.wait = 100 * time.Millisecond
	if code := r.Run([]string{"pair"}); code != 1 || !strings.Contains(r.errs.String(), "isn't running") || len(r.opened) != 0 {
		t.Errorf("code %d, err %q, opened %v", code, r.errs.String(), r.opened)
	}
}

func TestTrayRegisterStartsThisProgramAtSignIn(t *testing.T) {
	r := newCommandRig()
	if r.Run([]string{"register"}) != 0 || r.Run([]string{"unregister"}) != 0 {
		t.Fatal(r.errs.String())
	}
	if want := []string{`C:\Program Files\BRUV 2\bruv.exe`, "-"}; strings.Join(r.registered, "|") != strings.Join(want, "|") {
		t.Errorf("registered %v", r.registered)
	}
	if r.Run([]string{"sideways"}) != 2 || r.Run([]string{"pair", "now"}) != 2 {
		t.Error("a misuse wasn't one")
	}
}
