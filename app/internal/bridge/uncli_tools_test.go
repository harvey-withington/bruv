package bridge

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

func uncliShell(t *testing.T) *Shell {
	t.Helper()
	s := serverShell(t)
	s.uncliChats = uncliengine.OpenChats(filepath.Join(t.TempDir(), "uncli_chats.json"))
	return s
}

func TestAChatsToolsAreAtItsMetasPath(t *testing.T) {
	for meta, want := range map[string]string{
		"bruv/r1/card/c1":    "/repos/r1/mcp/chat/card/c1",
		"bruv/r1/project/p1": "/repos/r1/mcp/chat/project/p1",
		"bruv/r1/agent/a1":   "",
		"bruv/../card/c1":    "",
		"bruv/r1/card":       "",
		"other/r1/card/c1":   "",
		"":                   "",
	} {
		got, ok := chatToolsPath(meta)
		if got != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", meta, got, ok, want)
		}
	}
}

func TestAChatsToolsAreOnTheServerItWasMadeOn(t *testing.T) {
	s := uncliShell(t)
	home, err := s.CreateConnection(connections.ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "theirs"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateActiveConnection(home.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateLocalUncliChat("bruv/r1/card/c1", "s1"); err != nil {
		t.Fatal(err)
	}
	// The window goes back to the app's own server; the chat stays Home's.
	if _, err := s.UpdateActiveConnection(""); err != nil {
		t.Fatal(err)
	}
	got := s.uncliServers("s1")
	want := uncliengine.MCPServer{URL: "http://ripped:9870/repos/r1/mcp/chat/card/c1", Headers: map[string]string{"Authorization": "Bearer theirs"}}
	if len(got) != 1 || got["bruv"].URL != want.URL || got["bruv"].Headers["Authorization"] != want.Headers["Authorization"] {
		t.Errorf("servers = %+v", got)
	}
	// A session that is no chat's (UNCLI isn't running here, so it has no meta either) gets none.
	if got := s.uncliServers("s9"); got != nil {
		t.Errorf("no chat's session: %+v", got)
	}
}

func TestEachCallIsTheServersToDecide(t *testing.T) {
	var asked map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/r1/mcp/chat/card/c1" || r.Header.Get("Authorization") != "Bearer own" {
			http.Error(w, "wrong door", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &asked)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"decision":"ask","title":"Make this change to the board?","detail":"Title: Holiday"}}`))
	}))
	defer server.Close()
	s := uncliShell(t)
	s.local = localServer{URL: server.URL, Token: "own"}
	if err := s.UpdateLocalUncliChat("bruv/r1/card/c1", "s1"); err != nil {
		t.Fatal(err)
	}

	got := s.uncliDecide(uncliengine.ToolCall{Session: "s1", Server: "bruv", Tool: "set_card_title", Args: map[string]any{"title": "Holiday"}})
	if got != (uncliengine.Decision{Decision: "ask", Title: "Make this change to the board?", Detail: "Title: Holiday"}) {
		t.Errorf("decision = %+v", got)
	}
	if asked["method"] != "bruv/decide" {
		t.Errorf("asked %+v", asked)
	}

	// No word from the server, or no chat: nothing runs.
	if got := s.uncliDecide(uncliengine.ToolCall{Session: "s9", Tool: "set_card_title"}); got.Decision != uncliengine.DecisionDeny {
		t.Errorf("no chat: %+v", got)
	}
	server.Close()
	if got := s.uncliDecide(uncliengine.ToolCall{Session: "s1", Tool: "set_card_title"}); got.Decision != uncliengine.DecisionDeny || got.Reason == "" {
		t.Errorf("server gone: %+v", got)
	}
}

func TestAChatWaitingIsToldOnlyWhenTheUserIsElsewhere(t *testing.T) {
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	s := &Shell{svc: svc}
	told := func() int {
		t.Helper()
		list, err := svc.Server().ListNotifications()
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}

	if err := s.UpdateWindowFocus(true); err != nil {
		t.Fatal(err)
	}
	s.uncliWaiting("Make this change to the board?")
	if n := told(); n != 0 {
		t.Errorf("told while in the window: %d", n)
	}
	_ = s.UpdateWindowFocus(false)
	s.uncliWaiting("Make this change to the board?")
	list, _ := svc.Server().ListNotifications()
	if len(list) != 1 || list[0].Title != "A chat is waiting for you" || list[0].Body != "Make this change to the board?" {
		t.Errorf("told %+v", list)
	}
}
