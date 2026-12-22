package oauth

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/devices"
)

const verifier = "a-verifier-of-at-least-forty-three-characters-long"

type fixture struct {
	s        *Server
	registry *devices.Registry
	pairer   *devices.Pairer
	now      time.Time
	keyPath  string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{now: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)}
	dir := t.TempDir()
	clock := func() time.Time { return f.now }
	registry, err := devices.Open(dir, devices.Options{Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	f.registry, f.pairer, f.keyPath = registry, devices.NewPairer(registry), filepath.Join(dir, KeyFile)
	vaults := func(id string) (string, bool) { return "Home", id == "v1" }
	if f.s, err = Open(f.keyPath, registry, f.pairer, vaults, Options{Now: clock}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) client(t *testing.T, redirects ...string) string {
	t.Helper()
	id, _, err := f.s.Register("Claude Code", redirects)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *fixture) params(clientID, redirect string) AuthorizeParams {
	return AuthorizeParams{
		ResponseType: "code", ClientID: clientID, RedirectURI: redirect, State: "st8",
		Challenge: challengeOf(verifier), ChallengeMode: "S256", Resource: "https://bruv.example/repos/v1/mcp",
	}
}

// codeIn is the code a redirect carries, checking its state came back.
func codeIn(t *testing.T, redirect string) string {
	t.Helper()
	u, err := url.Parse(redirect)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("state") != "st8" {
		t.Fatalf("redirect %q lost the state", redirect)
	}
	return u.Query().Get("code")
}

func TestASignInEndToEnd(t *testing.T) {
	f := newFixture(t)
	redirect := "http://127.0.0.1:33418/callback"
	clientID := f.client(t, redirect)
	pending, err := f.s.Authorize(f.params(clientID, redirect))
	if err != nil {
		t.Fatal(err)
	}
	if pending.Client != "Claude Code" || pending.VaultID != "v1" || pending.VaultName != "Home" || pending.ReturnsTo != "127.0.0.1:33418" {
		t.Fatalf("pending = %+v", pending)
	}
	answer, err := f.s.Allow(pending.ID, "Claude Code on TROPIX")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(answer, redirect+"?") {
		t.Fatalf("answer %q should go back to the client", answer)
	}
	code := codeIn(t, answer)
	device, tokens, err := f.s.Exchange(code, verifier, clientID, redirect, "https://bruv.example/repos/v1/mcp")
	if err != nil {
		t.Fatal(err)
	}
	if device.Name != "Claude Code on TROPIX" || device.Vault != "v1" {
		t.Fatalf("grant = %+v", device)
	}
	if _, ok := f.registry.AuthenticateTools(tokens.Access, "v1"); !ok {
		t.Fatal("the access token should open the vault's tools")
	}
	if _, _, err := f.s.Exchange(code, verifier, clientID, redirect, ""); err == nil {
		t.Error("a code must work once")
	}
	if _, next, err := f.s.Refresh(tokens.Refresh); err != nil || next.Access == "" {
		t.Errorf("refresh = %v", err)
	}
}

func TestACodeNeedsItsVerifierClientAndRedirect(t *testing.T) {
	f := newFixture(t)
	redirect := "http://localhost:4000/cb"
	clientID := f.client(t, redirect)
	other := f.client(t, "https://other.example/cb")
	cases := []struct {
		name                         string
		verifier, client, redirected string
	}{
		{"a wrong verifier", strings.Repeat("x", 43), clientID, redirect},
		{"another client", verifier, other, redirect},
		{"another redirect", verifier, clientID, "http://localhost:4000/elsewhere"},
		{"a short verifier", "short", clientID, redirect},
	}
	for _, c := range cases {
		pending, err := f.s.Authorize(f.params(clientID, redirect))
		if err != nil {
			t.Fatal(err)
		}
		answer, err := f.s.Allow(pending.ID, "")
		if err != nil {
			t.Fatal(err)
		}
		var bad *Error
		if _, _, err := f.s.Exchange(codeIn(t, answer), c.verifier, c.client, c.redirected, ""); !errors.As(err, &bad) || bad.Code != "invalid_grant" {
			t.Errorf("%s: %v, want invalid_grant", c.name, err)
		}
	}
}

func TestACodeRunsOut(t *testing.T) {
	f := newFixture(t)
	redirect := "https://app.example/cb"
	clientID := f.client(t, redirect)
	pending, _ := f.s.Authorize(f.params(clientID, redirect))
	answer, _ := f.s.Allow(pending.ID, "")
	f.now = f.now.Add(codeLife)
	if _, _, err := f.s.Exchange(codeIn(t, answer), verifier, clientID, redirect, ""); err == nil {
		t.Error("a code must stop working after its life")
	}
}

func TestAuthorizeShowsOrSendsBackWhatIsWrong(t *testing.T) {
	f := newFixture(t)
	redirect := "http://127.0.0.1/cb"
	clientID := f.client(t, redirect)

	// Not sent back: the client or its redirect don't check out.
	var bad *Error
	if _, err := f.s.Authorize(f.params(clientID+"x", redirect)); !errors.As(err, &bad) {
		t.Errorf("a forged client = %v, want an *Error", err)
	}
	if _, err := f.s.Authorize(f.params(clientID, "https://evil.example/cb")); !errors.As(err, &bad) {
		t.Errorf("an unregistered redirect = %v, want an *Error", err)
	}

	// Sent back to the client with the reason.
	sentBack := map[string]func(*AuthorizeParams){
		"unsupported_response_type": func(p *AuthorizeParams) { p.ResponseType = "token" },
		"invalid_request":           func(p *AuthorizeParams) { p.ChallengeMode = "plain" },
		"invalid_target":            func(p *AuthorizeParams) { p.Resource = "https://bruv.example/repos/nope/mcp" },
	}
	for code, change := range sentBack {
		p := f.params(clientID, redirect)
		change(&p)
		var refusal *Refusal
		if _, err := f.s.Authorize(p); !errors.As(err, &refusal) || !strings.Contains(refusal.Redirect, "error="+code) || !strings.Contains(refusal.Redirect, "state=st8") {
			t.Errorf("%s: %v", code, err)
		}
	}
}

func TestALoopbackRedirectMatchesOnAnyPort(t *testing.T) {
	f := newFixture(t)
	clientID := f.client(t, "http://127.0.0.1/callback")
	if _, err := f.s.Authorize(f.params(clientID, "http://127.0.0.1:51234/callback")); err != nil {
		t.Errorf("another port on loopback = %v", err)
	}
	if _, err := f.s.Authorize(f.params(clientID, "http://127.0.0.1:51234/other")); err == nil {
		t.Error("another path must not match")
	}
}

func TestRegisterChecksRedirects(t *testing.T) {
	f := newFixture(t)
	for _, r := range []string{"https://app.example/cb", "http://localhost:8080/cb", "http://[::1]/cb", "com.example.app:/cb"} {
		if _, _, err := f.s.Register("App", []string{r}); err != nil {
			t.Errorf("%s: %v", r, err)
		}
	}
	for _, r := range []string{"http://app.example/cb", "javascript:alert(1)", "https://app.example/cb#frag", "data:text/html,x", "nope"} {
		if _, _, err := f.s.Register("App", []string{r}); err == nil {
			t.Errorf("%s: registered, want refused", r)
		}
	}
	if _, _, err := f.s.Register("App", nil); err == nil {
		t.Error("no redirect: registered, want refused")
	}
}

func TestAClientStaysRegisteredAcrossARestart(t *testing.T) {
	f := newFixture(t)
	clientID := f.client(t, "https://app.example/cb")
	again, err := Open(f.keyPath, f.registry, f.pairer, func(string) (string, bool) { return "Home", true }, Options{Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := again.client(clientID); err != nil {
		t.Errorf("a client registered before a restart = %v", err)
	}
}

func TestASignInApprovedByAPairingCode(t *testing.T) {
	f := newFixture(t)
	redirect := "http://127.0.0.1/cb"
	clientID := f.client(t, redirect)
	pending, _ := f.s.Authorize(f.params(clientID, redirect))
	pairing, err := f.pairer.Start("")
	if err != nil {
		t.Fatal(err)
	}
	pairID, claim, err := f.s.RequestPairing(pending.ID, "203.0.113.9", pairing.Code, "Claude Code on TROPIX", false)
	if err != nil {
		t.Fatal(err)
	}
	requests := f.pairer.Requests()
	if len(requests) != 1 || requests[0].For == nil || requests[0].For.VaultName != "Home" || requests[0].For.Client != "Claude Code" {
		t.Fatalf("the paired device should be told what is asking: %+v", requests)
	}
	if _, err := f.pairer.Answer(pairID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ClaimPairing(context.Background(), pending.ID, "another", claim); !errors.Is(err, ErrNotThisPairing) {
		t.Errorf("a claim for another pairing = %v", err)
	}
	answer, err := f.s.ClaimPairing(context.Background(), pending.ID, pairID, claim)
	if err != nil {
		t.Fatal(err)
	}
	// Asked again (the reply was lost): the same answer.
	if again, err := f.s.ClaimPairing(context.Background(), pending.ID, pairID, claim); err != nil || again != answer {
		t.Errorf("asked again = %q, %v", again, err)
	}
	device, _, err := f.s.Exchange(codeIn(t, answer), verifier, clientID, redirect, "")
	if err != nil || device.Name != "Claude Code on TROPIX" {
		t.Fatalf("grant = %+v, %v", device, err)
	}
}

func TestADeniedSignInGoesBackWithAccessDenied(t *testing.T) {
	f := newFixture(t)
	redirect := "http://127.0.0.1/cb"
	clientID := f.client(t, redirect)
	pending, _ := f.s.Authorize(f.params(clientID, redirect))
	pairing, _ := f.pairer.Start("")
	pairID, claim, err := f.s.RequestPairing(pending.ID, "203.0.113.9", pairing.Code, "Claude Code", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pairer.Answer(pairID, false); err != nil {
		t.Fatal(err)
	}
	answer, err := f.s.ClaimPairing(context.Background(), pending.ID, pairID, claim)
	if err != nil || !strings.Contains(answer, "error=access_denied") {
		t.Fatalf("answer = %q, %v", answer, err)
	}
	if answer, err := f.s.Deny(pending.ID); err != nil || !strings.Contains(answer, "error=access_denied") {
		t.Errorf("deny = %q, %v", answer, err)
	}
}

func TestASignInNobodyAnswersRunsOut(t *testing.T) {
	f := newFixture(t)
	redirect := "http://127.0.0.1/cb"
	pending, _ := f.s.Authorize(f.params(f.client(t, redirect), redirect))
	f.now = f.now.Add(requestLife)
	if _, err := f.s.Request(pending.ID); !errors.Is(err, ErrNoRequest) {
		t.Errorf("request after its life = %v", err)
	}
	if _, err := f.s.Allow(pending.ID, ""); !errors.Is(err, ErrNoRequest) {
		t.Errorf("allow after its life = %v", err)
	}
}

func TestVaultOf(t *testing.T) {
	cases := map[string]string{
		"https://bruv.example/repos/v1/mcp":    "v1",
		"http://100.64.0.1:9870/repos/v1/mcp/": "v1",
		"https://bruv.example/repos/v1/rpc":    "",
		"https://bruv.example/repos//mcp":      "",
		"https://bruv.example/repos/a/b/mcp":   "",
		"ftp://bruv.example/repos/v1/mcp":      "",
		"":                                     "",
	}
	for resource, want := range cases {
		if got, _ := VaultOf(resource); got != want {
			t.Errorf("VaultOf(%q) = %q, want %q", resource, got, want)
		}
	}
}
