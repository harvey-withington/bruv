package devices

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func newPairer(t *testing.T) (*Pairer, *Registry, *clock) {
	t.Helper()
	c := newClock()
	r := open(t, t.TempDir(), c)
	p := NewPairer(r)
	p.claimWait = 50 * time.Millisecond
	return p, r, c
}

func TestAnAnswerCanBeCollectedAgainForAMoment(t *testing.T) {
	p, r, c := newPairer(t)
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	device, err := p.Answer(id, true)
	if err != nil {
		t.Fatal(err)
	}
	_, first, err := p.Claim(context.Background(), id, claim)
	if err != nil {
		t.Fatal(err)
	}
	// The reply was lost on the way: the device asks again and gets the same.
	c.advance(claimGrace - time.Second)
	if _, again, err := p.Claim(context.Background(), id, claim); err != nil || again != first {
		t.Fatalf("a second claim inside the grace = %v, same token %v", err, again == first)
	}
	c.advance(2 * time.Second)
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("a claim after the grace = %v", err)
	}
	// Collected, so the device stays paired when the request is forgotten.
	if list := r.List(); len(list) != 1 || list[0].ID != device.ID {
		t.Fatalf("devices = %+v, want the collected one kept", list)
	}
}

func TestADenialCanBeHeardAgainForAMoment(t *testing.T) {
	p, _, c := newPairer(t)
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	if _, err := p.Answer(id, false); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrDenied) {
			t.Fatalf("claim = %v", err)
		}
	}
	c.advance(claimGrace)
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("a claim after the grace = %v", err)
	}
}

func start(t *testing.T, p *Pairer, address string) Pairing {
	t.Helper()
	pairing, err := p.Start(address)
	if err != nil {
		t.Fatal(err)
	}
	return pairing
}

func TestStartGivesACodeALinkAndAQR(t *testing.T) {
	p, _, c := newPairer(t)
	pairing := start(t, p, "https://bruv.example/")
	if len(pairing.Code) != codeLength || strings.Trim(pairing.Code, codeAlphabet) != "" {
		t.Fatalf("code = %q", pairing.Code)
	}
	if pairing.URL != "https://bruv.example/#/pair/"+pairing.Code {
		t.Errorf("url = %q: the code belongs in the fragment", pairing.URL)
	}
	if !strings.HasPrefix(pairing.QR, "data:image/png;base64,") {
		t.Errorf("qr = %.30q", pairing.QR)
	}
	if !pairing.ExpiresAt.Equal(c.now().Add(pairLife)) {
		t.Errorf("expires = %v", pairing.ExpiresAt)
	}

	bare := start(t, p, "")
	if bare.Code == "" || bare.URL != "" || bare.QR != "" {
		t.Errorf("with no address: %+v", bare)
	}
	for _, bad := range []string{"bruv.example", "ftp://bruv.example", "https://", "https://u:p@bruv.example", "https://bruv.example/?x=1", "https://bruv.example/#x"} {
		_, err := p.Start(bad)
		wantCode(t, err, core.ErrInvalid)
	}
}

func TestPairingByCodeEndToEnd(t *testing.T) {
	p, r, _ := newPairer(t)
	changes := 0
	p.OnChange(func() { changes++ })
	pairing := start(t, p, "")

	id, claim, err := p.Request("203.0.113.9", " "+strings.ToLower(pairing.Code)+" ", "Pixel", false)
	if err != nil {
		t.Fatal(err)
	}
	requests := p.Requests()
	if len(requests) != 1 || requests[0].ID != id || requests[0].Name != "Pixel" || requests[0].Address != "203.0.113.9" || requests[0].Local {
		t.Fatalf("requests = %+v", requests)
	}

	// Not answered yet: the claim says so, and nothing is paired.
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrPending) {
		t.Fatalf("claim before the answer = %v", err)
	}
	if len(r.List()) != 0 {
		t.Fatal("a device was paired before anyone allowed it")
	}

	device, err := p.Answer(id, true)
	if err != nil || device.Name != "Pixel" {
		t.Fatalf("answer = %+v, %v", device, err)
	}
	if len(p.Requests()) != 0 {
		t.Fatal("an answered request is no longer waiting")
	}
	if _, err := p.Answer(id, true); !errors.Is(err, ErrAnswered) {
		t.Fatalf("a second answer = %v", err)
	}

	got, token, err := p.Claim(context.Background(), id, claim)
	if err != nil || got.ID != device.ID {
		t.Fatalf("claim = %+v, %v", got, err)
	}
	if authed, ok := r.Authenticate(token); !ok || authed.ID != device.ID {
		t.Fatal("the claimed token should be the device's")
	}
	if changes != 2 {
		t.Errorf("changes told = %d, want 2 (asked, answered)", changes)
	}
}

func TestAClaimWaitingIsWokenByTheAnswer(t *testing.T) {
	p, _, _ := newPairer(t)
	p.claimWait = 5 * time.Second
	id, claim, err := p.Request("a", start(t, p, "").Code, "Pixel", false)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := p.Claim(context.Background(), id, claim)
		done <- err
	}()
	if _, err := p.Answer(id, true); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("claim = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the claim didn't hear the answer")
	}
}

func TestAClaimStopsWaitingWhenItsCallerGoes(t *testing.T) {
	p, _, _ := newPairer(t)
	p.claimWait = time.Minute
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := p.Claim(ctx, id, claim); !errors.Is(err, ErrPending) {
		t.Fatalf("claim = %v", err)
	}
}

func TestACodeWorksOnce(t *testing.T) {
	p, _, _ := newPairer(t)
	code := start(t, p, "").Code
	if _, _, err := p.Request("a", code, "first", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Request("b", code, "second", false); !errors.Is(err, ErrBadCode) {
		t.Fatalf("the same code again = %v", err)
	}
}

func TestACodeExpiresIsReplacedAndCanBeCancelled(t *testing.T) {
	p, _, c := newPairer(t)
	code := start(t, p, "").Code
	c.advance(pairLife)
	if _, _, err := p.Request("a", code, "late", false); !errors.Is(err, ErrBadCode) {
		t.Fatalf("an expired code = %v", err)
	}

	old := start(t, p, "").Code
	fresh := start(t, p, "").Code
	if _, _, err := p.Request("a", old, "x", false); !errors.Is(err, ErrBadCode) {
		t.Fatalf("a replaced code = %v", err)
	}
	p.Cancel()
	if _, _, err := p.Request("a", fresh, "x", false); !errors.Is(err, ErrBadCode) {
		t.Fatalf("a cancelled code = %v", err)
	}
}

func TestWrongCodesPauseOnlyTheGuesser(t *testing.T) {
	p, _, c := newPairer(t)
	code := start(t, p, "").Code
	for i := 0; i < maxBadTry; i++ {
		if _, _, err := p.Request("guesser", "WRONGCODE2", "x", false); !errors.Is(err, ErrBadCode) {
			t.Fatalf("guess %d = %v", i, err)
		}
	}
	// Even the right code is refused now, so guessing on can't succeed.
	if _, _, err := p.Request("guesser", code, "x", false); !errors.Is(err, ErrTooMany) {
		t.Fatalf("after %d wrong codes = %v", maxBadTry, err)
	}
	// The real phone, elsewhere, is not kept out.
	if _, _, err := p.Request("phone", code, "Pixel", false); err != nil {
		t.Fatalf("another caller = %v", err)
	}
	c.advance(badWindow)
	if _, _, err := p.Request("guesser", "WRONGCODE2", "x", false); !errors.Is(err, ErrBadCode) {
		t.Fatalf("a minute later = %v", err)
	}
}

func TestWrongCodesDoNotCountWithNoCodeOpen(t *testing.T) {
	p, _, _ := newPairer(t)
	for i := 0; i < maxBadTry+5; i++ {
		if _, _, err := p.Request("a", "ANYTHING22", "x", false); !errors.Is(err, ErrBadCode) {
			t.Fatalf("try %d = %v", i, err)
		}
	}
}

func TestARequestNeedsAName(t *testing.T) {
	p, _, _ := newPairer(t)
	code := start(t, p, "").Code
	_, _, err := p.Request("a", code, " \n ", false)
	wantCode(t, err, core.ErrInvalid)
	// And the code is still good: nothing was spent.
	if _, _, err := p.Request("a", code, "Pixel", false); err != nil {
		t.Fatal(err)
	}
}

func TestDenied(t *testing.T) {
	p, r, _ := newPairer(t)
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	if _, err := p.Answer(id, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrDenied) {
		t.Fatalf("claim = %v", err)
	}
	if len(r.List()) != 0 {
		t.Fatal("a denied device was paired")
	}
}

func TestTheClaimSecretIsNeeded(t *testing.T) {
	p, _, _ := newPairer(t)
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	p.Answer(id, true)
	for _, wrong := range []string{"", "nope", claim + "0"} {
		if _, _, err := p.Claim(context.Background(), id, wrong); !errors.Is(err, ErrNoRequest) {
			t.Fatalf("claim with %q = %v", wrong, err)
		}
	}
	if _, _, err := p.Claim(context.Background(), "", ""); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("an empty claim for no request = %v", err)
	}
	if _, _, err := p.Claim(context.Background(), id, claim); err != nil {
		t.Fatalf("the real claim = %v", err)
	}
}

func TestARequestNobodyAnswersExpires(t *testing.T) {
	p, _, c := newPairer(t)
	id, _, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	c.advance(answerLife)
	if len(p.Requests()) != 0 {
		t.Fatal("an expired request is still listed")
	}
	if _, err := p.Answer(id, true); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("answering too late = %v", err)
	}
}

func TestAnAllowedDeviceThatNeverCollectsIsRevoked(t *testing.T) {
	p, r, c := newPairer(t)
	id, claim, _ := p.Request("a", start(t, p, "").Code, "Pixel", false)
	if _, err := p.Answer(id, true); err != nil {
		t.Fatal(err)
	}
	if len(r.List()) != 1 {
		t.Fatal("allowed devices are paired at once")
	}
	c.advance(answerLife + p.claimWait)
	p.Requests() // any call tidies up
	if len(r.List()) != 0 {
		t.Fatal("a device nobody holds the token of stayed paired")
	}
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("claiming too late = %v", err)
	}
}
