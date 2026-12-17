package remote

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

// The MCP endpoint as an outside assistant reaches it: a paired device's
// token in the Authorization header, and the vault in the path.
func TestMCPEndpoint(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	create := func(name string) app.RepoInfo {
		info, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: name})
		if err != nil {
			t.Fatal(err)
		}
		return info
	}
	home, off := create("Home"), create("Off")
	disabled := true
	if _, err := svc.Server().UpdateRepo(off.ID, app.RepoEdit{Disabled: &disabled}); err != nil {
		t.Fatal(err)
	}
	// A device paired the way a phone is, and the page a browser gets.
	_, token, err := svc.Devices().Add("Claude")
	if err != nil {
		t.Fatal(err)
	}
	page := fstest.MapFS{"index.html": {Data: []byte("<html>BRUV</html>")}}
	srv := httptest.NewServer(NewHandler(svc, Options{Frontend: page}))
	t.Cleanup(srv.Close)

	const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`
	do := func(method, repo, authorization, body string) (*http.Response, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL+"/repos/"+repo+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		text, _ := io.ReadAll(resp.Body)
		return resp, string(text)
	}
	bearer := "Bearer " + token

	refused := []struct{ name, authorization string }{
		{"no token", ""},
		{"a wrong token", "Bearer " + strings.Repeat("0", 64)},
		{"the token as Basic", "Basic " + token},
	}
	for _, c := range refused {
		for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
			if resp, body := do(method, home.ID, c.authorization, initialize); resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s with %s: status %d, body %q; want 401", method, c.name, resp.StatusCode, body)
			}
		}
	}
	// The token in the URL is never looked at.
	if resp, err := http.Post(srv.URL+"/repos/"+home.ID+"/mcp?token="+token, "application/json", strings.NewReader(initialize)); err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a token in the URL: %v, %v; want 401", resp, err)
	}

	resp, body := do(http.MethodPost, home.ID, bearer, initialize)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Mcp-Session-Id") == "" {
		t.Fatalf("initialize: status %d, body %q", resp.StatusCode, body)
	}
	var reply struct {
		Result struct {
			ServerInfo map[string]string `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &reply); err != nil || reply.Result.ServerInfo["name"] != "BRUV — Home" {
		t.Errorf("initialize = %q (%v)", body, err)
	}
	if got := reply.Result.ServerInfo["version"]; got != svc.Server().GetBuildInfo().Version {
		t.Errorf("version = %q", got)
	}

	// A call lands in the vault the path names.
	_, body = do(http.MethodPost, home.ID, bearer, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"create_card","arguments":{"title":"From outside"}}}`)
	if !strings.Contains(body, "From outside") {
		t.Errorf("tools/call = %q", body)
	}
	api, err := svc.Repo(home.ID)
	if err != nil {
		t.Fatal(err)
	}
	if recent, err := api.ListRecentCards(5); err != nil || len(recent) != 1 || recent[0].Title != "From outside" {
		t.Errorf("the vault's cards = %+v (%v)", recent, err)
	}

	// The other methods reach the handler, not the page.
	if resp, body := do(http.MethodGet, home.ID, bearer, ""); resp.StatusCode != http.StatusMethodNotAllowed || strings.Contains(body, "<html>") {
		t.Errorf("GET: status %d, body %q; want 405", resp.StatusCode, body)
	}
	if resp, _ := do(http.MethodDelete, home.ID, bearer, ""); resp.StatusCode != http.StatusNoContent {
		t.Errorf("DELETE: status %d, want 204", resp.StatusCode)
	}

	// A vault that isn't there, or is turned off, is a 404.
	for _, repo := range []string{"nope", off.ID} {
		if resp, _ := do(http.MethodPost, repo, bearer, initialize); resp.StatusCode != http.StatusNotFound {
			t.Errorf("vault %s: status %d, want 404", repo, resp.StatusCode)
		}
	}
}

// A chat's own tools, as a CLI answering it through UNCLI reaches them:
// behind the same token, and only for a card or project the vault has.
func TestAChatsMCPEndpoint(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	home, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Home"})
	if err != nil {
		t.Fatal(err)
	}
	api, err := svc.Repo(home.ID)
	if err != nil {
		t.Fatal(err)
	}
	card, err := api.CreateCard(app.CardDraft{Title: "Plan the trip"})
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := svc.Devices().Add("Laptop")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(svc, Options{}))
	t.Cleanup(srv.Close)
	post := func(path, authorization string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/repos/"+home.ID+"/mcp/chat/"+path, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		if err != nil {
			t.Fatal(err)
		}
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	for path, want := range map[string]int{"card/" + card.ID: http.StatusUnauthorized, "card/nope": http.StatusUnauthorized} {
		if got := post(path, ""); got != want {
			t.Errorf("%s without a token: %d, want %d", path, got, want)
		}
	}
	for path, want := range map[string]int{"card/" + card.ID: http.StatusOK, "card/nope": http.StatusNotFound} {
		if got := post(path, "Bearer "+token); got != want {
			t.Errorf("%s: %d, want %d", path, got, want)
		}
	}
}
