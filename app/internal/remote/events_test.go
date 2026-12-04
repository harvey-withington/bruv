package remote

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

// message is one server-sent event as a client reads it.
type message struct {
	id, event, data string
}

// stream opens the feed and returns a function that reads its next
// message (skipping heartbeats).
func stream(t *testing.T, url, token, lastEventID string) func() message {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if lastEventID != "" {
		req.Header.Set("Last-Event-ID", lastEventID)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("status %d, content type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	lines := bufio.NewScanner(resp.Body)
	return func() message {
		t.Helper()
		var m message
		for lines.Scan() {
			line := lines.Text()
			switch {
			case line == "" && m.event != "":
				return m
			case strings.HasPrefix(line, "id: "):
				m.id = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "event: "):
				m.event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				m.data = strings.TrimPrefix(line, "data: ")
			}
		}
		t.Fatalf("the stream ended: %v", lines.Err())
		return m
	}
}

// vaultServer is a server with one vault, and that vault's API.
func vaultServer(t *testing.T) (srv *httptest.Server, repoID string, api *app.RepoAPI) {
	t.Helper()
	svc := newService(t)
	info, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"})
	if err != nil {
		t.Fatal(err)
	}
	api, err = svc.Repo(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	srv = httptest.NewServer(NewHandler(svc, Options{Auth: StaticToken("secret")}))
	t.Cleanup(srv.Close)
	return srv, info.ID, api
}

func TestRepoRPCReachesTheVault(t *testing.T) {
	srv, repoID, _ := vaultServer(t)
	resp, body := do(t, http.MethodPost, srv.URL+"/repos/"+repoID+"/rpc", "secret", "", `{"jsonrpc":"2.0","id":1,"method":"CreateBrand","params":["Good Egg"]}`)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"slug":"good-egg"`) {
		t.Fatalf("status %d, body %s", resp.StatusCode, body)
	}

	_, body = do(t, http.MethodPost, srv.URL+"/repos/nope/rpc", "secret", "", `{"jsonrpc":"2.0","id":1,"method":"GetTree"}`)
	var failed rpcResponse
	if err := json.Unmarshal([]byte(body), &failed); err != nil {
		t.Fatal(err)
	}
	if failed.Error == nil || failed.Error.Data == nil || failed.Error.Data.Code != core.ErrNotFound {
		t.Fatalf("an unknown vault should be not_found, got %s", body)
	}

	resp, _ = do(t, http.MethodPost, srv.URL+"/repos/"+repoID+"/rpc", "", "", `{}`)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status %d", resp.StatusCode)
	}
}

func TestEventStreamDeliversAndResumes(t *testing.T) {
	srv, repoID, api := vaultServer(t)
	url := srv.URL + "/repos/" + repoID + "/events"

	next := stream(t, url, "secret", "")
	ready := next()
	if ready.event != eventReady || ready.id == "" {
		t.Fatalf("first message = %+v, want ready with a cursor", ready)
	}

	if _, err := api.CreateBrand("One"); err != nil {
		t.Fatal(err)
	}
	first := next()
	if first.event != app.TopicTreeChanged || first.data != "{}" {
		t.Fatalf("message = %+v", first)
	}

	// Two more changes happen while nobody is connected.
	if _, err := api.CreateBrand("Two"); err != nil {
		t.Fatal(err)
	}
	if _, err := api.CreateBrand("Three"); err != nil {
		t.Fatal(err)
	}
	resumed := stream(t, url, "secret", first.id)
	if m := resumed(); m.event != eventReady {
		t.Fatalf("a resume inside the history should not reset, got %+v", m)
	}
	if a, b := resumed(), resumed(); a.event != app.TopicTreeChanged || b.event != app.TopicTreeChanged || a.id == b.id {
		t.Fatalf("missed events = %+v, %+v", a, b)
	}
}

func TestEventStreamResetsAClientItCannotCatchUp(t *testing.T) {
	srv, repoID, _ := vaultServer(t)
	next := stream(t, srv.URL+"/repos/"+repoID+"/events", "secret", "another-hub:12")
	if m := next(); m.event != eventReset {
		t.Fatalf("first message = %+v, want reset", m)
	}
	if m := next(); m.event != eventReady {
		t.Fatalf("second message = %+v, want ready", m)
	}
}

func TestEventStreamNeedsATokenAndAVault(t *testing.T) {
	srv, repoID, _ := vaultServer(t)
	if resp, _ := do(t, http.MethodGet, srv.URL+"/repos/"+repoID+"/events", "", "", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status %d", resp.StatusCode)
	}
	if resp, _ := do(t, http.MethodGet, srv.URL+"/repos/nope/events", "secret", "", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown vault: status %d", resp.StatusCode)
	}
}

func TestParseCursor(t *testing.T) {
	cases := map[string]events.Cursor{
		"":       {},
		"abc":    {},
		":4":     {},
		"abc:x":  {},
		"abc:4":  {Epoch: "abc", Seq: 4},
		"a:b:4":  {},
		"abc:0":  {Epoch: "abc", Seq: 0},
		"abc:-1": {},
	}
	for in, want := range cases {
		if got := parseCursor(in); got != want {
			t.Errorf("parseCursor(%q) = %+v, want %+v", in, got, want)
		}
	}
}
