package devices

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAGrantWorksOnItsVaultsToolsAlone(t *testing.T) {
	r := open(t, t.TempDir(), newClock())
	device, tokens, err := r.Grant("Claude Code", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if device.Vault != "v1" || device.Name != "Claude Code" {
		t.Fatalf("grant = %+v", device)
	}
	if got, ok := r.AuthenticateTools(tokens.Access, "v1"); !ok || got.ID != device.ID {
		t.Fatal("the access token should open its vault's tools")
	}
	if _, ok := r.AuthenticateTools(tokens.Access, "v2"); ok {
		t.Error("the access token must not open another vault's tools")
	}
	if _, ok := r.Authenticate(tokens.Access); ok {
		t.Error("a grant is no paired device: it must not open the API")
	}
	if _, ok := r.AuthenticateTools(tokens.Refresh, "v1"); ok {
		t.Error("the refresh token is not an access token")
	}
	// A paired device opens every vault's tools, as before.
	_, deviceToken, err := r.Add("Phone")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.AuthenticateTools(deviceToken, "v2"); !ok {
		t.Error("a paired device's token should open the tools")
	}
}

func TestAnAccessTokenRunsOutAndARefreshTokenWorksOnce(t *testing.T) {
	c := newClock()
	r := open(t, t.TempDir(), c)
	_, first, err := r.Grant("Antigravity", "v1")
	if err != nil {
		t.Fatal(err)
	}
	c.advance(AccessLife)
	if _, ok := r.AuthenticateTools(first.Access, "v1"); ok {
		t.Fatal("an access token must stop working after its life")
	}
	_, second, err := r.Refresh(first.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	if second.Access == first.Access || second.Refresh == first.Refresh {
		t.Fatal("a refresh must give a new pair")
	}
	if _, ok := r.AuthenticateTools(second.Access, "v1"); !ok {
		t.Error("the new access token should work")
	}
	if _, _, err := r.Refresh(first.Refresh); !errors.Is(err, ErrBadRefresh) {
		t.Errorf("a spent refresh token = %v, want ErrBadRefresh", err)
	}
	if _, _, err := r.Refresh(""); !errors.Is(err, ErrBadRefresh) {
		t.Errorf("no refresh token = %v, want ErrBadRefresh", err)
	}
}

func TestAGrantIsListedKeptAndRevokedLikeADevice(t *testing.T) {
	dir := t.TempDir()
	r := open(t, dir, newClock())
	device, tokens, err := r.Grant("Claude Code", "v1")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, devicesFile))
	if strings.Contains(string(raw), tokens.Access) || strings.Contains(string(raw), tokens.Refresh) {
		t.Fatal("a grant's tokens must be kept only as hashes")
	}
	again := open(t, dir, newClock())
	if list := again.List(); len(list) != 1 || list[0].ID != device.ID || list[0].Vault != "v1" {
		t.Fatalf("list after a restart = %+v", list)
	}
	if _, ok := again.AuthenticateTools(tokens.Access, "v1"); !ok {
		t.Fatal("a grant should survive a restart")
	}
	gone := again.Revoked(device.ID)
	if err := again.Revoke(device.ID); err != nil {
		t.Fatal(err)
	}
	<-gone
	if _, ok := again.AuthenticateTools(tokens.Access, "v1"); ok {
		t.Error("a revoked grant's access token must stop working")
	}
	if _, _, err := again.Refresh(tokens.Refresh); !errors.Is(err, ErrBadRefresh) {
		t.Error("a revoked grant's refresh token must stop working")
	}
}

func TestAGrantRequestIsAllowedWithoutPairingADevice(t *testing.T) {
	p, r, _ := newPairer(t)
	pairing := start(t, p, "")
	grant := GrantFor{Client: "Claude Code", VaultID: "v1", VaultName: "Home"}
	id, claim, err := p.RequestGrant("203.0.113.9", pairing.Code, "Claude Code on TROPIX", false, grant)
	if err != nil {
		t.Fatal(err)
	}
	if requests := p.Requests(); len(requests) != 1 || requests[0].For == nil || *requests[0].For != grant {
		t.Fatalf("requests = %+v, want one saying what it is for", requests)
	}
	// The device kind of claim can't collect it.
	if _, _, err := p.Claim(context.Background(), id, claim); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("a device claim of a grant request = %v, want ErrNoRequest", err)
	}
	if _, err := p.Answer(id, true); err != nil {
		t.Fatal(err)
	}
	if len(r.List()) != 0 {
		t.Fatal("allowing a sign-in must pair nothing: the sign-in makes the grant")
	}
	device, err := p.ClaimGrant(context.Background(), id, claim)
	if err != nil || device.Name != "Claude Code on TROPIX" {
		t.Fatalf("grant claim = %+v, %v", device, err)
	}
}

func TestADeviceRequestIsNotAGrantsToClaim(t *testing.T) {
	p, _, _ := newPairer(t)
	pairing := start(t, p, "")
	id, claim, err := p.Request("203.0.113.9", pairing.Code, "Pixel", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Answer(id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := p.ClaimGrant(context.Background(), id, claim); !errors.Is(err, ErrNoRequest) {
		t.Fatalf("a grant claim of a device request = %v, want ErrNoRequest", err)
	}
}

func TestALabelSaysWhatAnAssistantAsksFor(t *testing.T) {
	device := PairingRequest{Name: "Pixel"}
	assistant := PairingRequest{Name: "Claude Code", For: &GrantFor{Client: "Claude Code", VaultID: "v1", VaultName: "Home"}}
	if device.Label() != "Pixel" || assistant.Label() != "Claude Code (the board tools of Home only)" {
		t.Errorf("labels = %q, %q", device.Label(), assistant.Label())
	}
}
