package remote

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

// An MCP client signing in to a vault's board tools the way the MCP spec
// has it, approved in a browser that is a paired device, and what its
// token then opens.
func TestAnMCPClientSignsInWithOAuth(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	home, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "home"), Name: "Home"})
	if err != nil {
		t.Fatal(err)
	}
	work, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "work"), Name: "Work"})
	if err != nil {
		t.Fatal(err)
	}
	_, browser, err := svc.Devices().Add("Browser on TROPIX")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(svc, Options{}))
	t.Cleanup(srv.Close)
	noRedirects := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	call := func(method, path, authorization, contentType, body string) (*http.Response, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		resp, err := noRedirects.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		text, _ := io.ReadAll(resp.Body)
		return resp, string(text)
	}
	decode := func(body string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("%q isn't JSON: %v", body, err)
		}
		return out
	}
	const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`
	mcpPath := "/repos/" + home.ID + "/mcp"

	// 1. Without a token the tools say where to sign in.
	resp, _ := call(http.MethodPost, mcpPath, "", "application/json", initialize)
	metadataURL := srv.URL + "/.well-known/oauth-protected-resource" + mcpPath
	if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("WWW-Authenticate") != `Bearer resource_metadata="`+metadataURL+`"` {
		t.Fatalf("no token: %d, WWW-Authenticate %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
	_, body := call(http.MethodGet, strings.TrimPrefix(metadataURL, srv.URL), "", "", "")
	resource := decode(body)
	if resource["resource"] != srv.URL+mcpPath || resource["authorization_servers"].([]any)[0] != srv.URL {
		t.Fatalf("resource metadata = %s", body)
	}
	_, body = call(http.MethodGet, "/.well-known/oauth-authorization-server", "", "", "")
	if meta := decode(body); meta["issuer"] != srv.URL || meta["token_endpoint"] != srv.URL+"/oauth/token" || meta["code_challenge_methods_supported"].([]any)[0] != "S256" {
		t.Fatalf("server metadata = %s", body)
	}

	// 2. It registers, and the browser is sent to the approval page.
	redirect := "http://127.0.0.1:43123/callback"
	resp, body = call(http.MethodPost, "/oauth/register", "", "application/json", `{"client_name":"Claude Code","redirect_uris":["`+redirect+`"]}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d %s", resp.StatusCode, body)
	}
	clientID := decode(body)["client_id"].(string)
	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirect}, "state": {"xyz"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {srv.URL + mcpPath},
	}
	resp, _ = call(http.MethodGet, "/oauth/authorize?"+q.Encode(), "", "", "")
	page := resp.Header.Get("Location")
	id, ok := strings.CutPrefix(page, approvePage)
	if resp.StatusCode != http.StatusFound || !ok {
		t.Fatalf("authorize: %d, Location %q", resp.StatusCode, page)
	}
	_, body = call(http.MethodGet, "/oauth/requests/"+id, "", "", "")
	if pending := decode(body); pending["client"] != "Claude Code" || pending["vault_name"] != "Home" {
		t.Fatalf("the page is told %s", body)
	}

	// 3. Only a paired device may approve it.
	if resp, _ := call(http.MethodPost, "/oauth/requests/"+id+"/allow", "", "application/json", `{"name":"Claude Code"}`); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("allow with no token: %d", resp.StatusCode)
	}
	resp, body = call(http.MethodPost, "/oauth/requests/"+id+"/allow", "Bearer "+browser, "application/json", `{"name":"Claude Code on TROPIX"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("allow: %d %s", resp.StatusCode, body)
	}
	back, _ := url.Parse(decode(body)["redirect"].(string))
	if back.Host != "127.0.0.1:43123" || back.Query().Get("state") != "xyz" {
		t.Fatalf("redirect = %s", back)
	}

	// 4. The code becomes tokens.
	form := url.Values{"grant_type": {"authorization_code"}, "code": {back.Query().Get("code")}, "code_verifier": {verifier}, "client_id": {clientID}, "redirect_uri": {redirect}, "resource": {srv.URL + mcpPath}}
	resp, body = call(http.MethodPost, "/oauth/token", "", "application/x-www-form-urlencoded", form.Encode())
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("token: %d %s", resp.StatusCode, body)
	}
	tokens := decode(body)
	access := "Bearer " + tokens["access_token"].(string)
	if tokens["token_type"] != "Bearer" || tokens["refresh_token"] == "" || tokens["expires_in"].(float64) <= 0 {
		t.Fatalf("tokens = %s", body)
	}
	resp, body = call(http.MethodPost, "/oauth/token", "", "application/x-www-form-urlencoded", form.Encode())
	if resp.StatusCode != http.StatusBadRequest || decode(body)["error"] != "invalid_grant" {
		t.Errorf("the code again: %d %s", resp.StatusCode, body)
	}

	// 5. The token opens this vault's tools and nothing else.
	if resp, body := call(http.MethodPost, mcpPath, access, "application/json", initialize); resp.StatusCode != http.StatusOK {
		t.Errorf("its vault's tools: %d %s", resp.StatusCode, body)
	}
	shut := map[string]string{
		"another vault's tools": "/repos/" + work.ID + "/mcp",
		"the server's API":      "/server/rpc",
		"the vault's API":       "/repos/" + home.ID + "/rpc",
	}
	for name, path := range shut {
		if resp, _ := call(http.MethodPost, path, access, "application/json", initialize); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: %d, want 401", name, resp.StatusCode)
		}
	}
	resp, _ = call(http.MethodPost, "/repos/"+work.ID+"/mcp", access, "application/json", initialize)
	if !strings.Contains(resp.Header.Get("WWW-Authenticate"), `error="invalid_token"`) {
		t.Errorf("a token that doesn't fit says so: %q", resp.Header.Get("WWW-Authenticate"))
	}

	// 6. A refresh gives the next pair; the device list shows the grant.
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tokens["refresh_token"].(string)}}
	if resp, body := call(http.MethodPost, "/oauth/token", "", "application/x-www-form-urlencoded", refresh.Encode()); resp.StatusCode != http.StatusOK {
		t.Errorf("refresh: %d %s", resp.StatusCode, body)
	}
	var grant bool
	for _, d := range svc.Devices().List() {
		grant = grant || (d.Name == "Claude Code on TROPIX" && d.Vault == home.ID)
	}
	if !grant {
		t.Errorf("devices = %+v, want the grant listed", svc.Devices().List())
	}
}

func TestAuthorizeShowsABadClientRatherThanRedirecting(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	srv := httptest.NewServer(NewHandler(svc, Options{}))
	t.Cleanup(srv.Close)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(srv.URL + "/oauth/authorize?response_type=code&client_id=made.up&redirect_uri=https%3A%2F%2Fevil.example%2Fcb")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || resp.Header.Get("Location") != "" {
		t.Errorf("status %d, Location %q; want 400 and no redirect", resp.StatusCode, resp.Header.Get("Location"))
	}
}
