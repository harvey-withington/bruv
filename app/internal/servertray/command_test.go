package servertray

import (
	"bytes"
	"strings"
	"testing"
)

type commandRig struct {
	*Command
	out, errs  bytes.Buffer
	paired     int
	registered []string
	ran        bool
}

func newCommandRig() *commandRig {
	r := &commandRig{}
	r.Command = &Command{
		Stdout: &r.out, Stderr: &r.errs,
		run:        func([]byte) error { r.ran = true; return nil },
		pair:       func() error { r.paired++; return nil },
		register:   func(program string) error { r.registered = append(r.registered, program); return nil },
		unregister: func() error { r.registered = append(r.registered, "-"); return nil },
		program:    func() (string, error) { return `C:\Program Files\BRUV 2\bruv.exe`, nil },
	}
	return r
}

func TestTrayWithNothingMoreShowsTheIcon(t *testing.T) {
	r := newCommandRig()
	if code := r.Run(nil); code != 0 || !r.ran {
		t.Errorf("code %d, ran %v", code, r.ran)
	}
}

func TestTrayPairOpensThePairingWindow(t *testing.T) {
	r := newCommandRig()
	if code := r.Run([]string{"pair"}); code != 0 || r.paired != 1 {
		t.Fatalf("pair = %d, windows %d: %s", code, r.paired, r.errs.String())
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
