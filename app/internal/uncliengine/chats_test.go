package uncliengine

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/uncli/app/uncli"
)

func TestChatsRecordsAndForgets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uncli_chats.json")
	chats := OpenChats(path)
	if got, err := chats.Get("bruv/r/card/c1"); err != nil || got != "" {
		t.Fatalf("before any: %q, %v", got, err)
	}
	if err := chats.Set("bruv/r/card/c1", Chat{Session: "s1"}); err != nil {
		t.Fatal(err)
	}
	if err := chats.Set("bruv/r/project/p1", Chat{Session: "s2", Connection: "home"}); err != nil {
		t.Fatal(err)
	}
	// Read again from the file, as the next run of the app would.
	again := OpenChats(path)
	if got, _ := again.Get("bruv/r/card/c1"); got != "s1" {
		t.Errorf("card chat: %q", got)
	}
	if meta, chat, ok := again.Find("s2"); !ok || meta != "bruv/r/project/p1" || chat.Connection != "home" {
		t.Errorf("found s2 as %q %+v %v", meta, chat, ok)
	}
	if _, _, ok := again.Find("s9"); ok {
		t.Error("found a session that is no chat's")
	}
	if err := again.Set("bruv/r/card/c1", Chat{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := again.Get("bruv/r/card/c1"); got != "" {
		t.Errorf("forgotten: %q", got)
	}
	if got, _ := again.Get("bruv/r/project/p1"); got != "s2" {
		t.Errorf("project chat kept: %q", got)
	}
}

func TestChatsSaysWhenItsFileIsUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uncli_chats.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenChats(path).Get("x"); err == nil {
		t.Error("a broken file is read as empty")
	}
	if err := OpenChats(path).Set("x", Chat{Session: "s"}); err == nil {
		t.Error("a broken file is written over")
	}
}

func TestProvidersOfAnEngineNotRunning(t *testing.T) {
	var e *Engine
	if got := e.Providers(t.Context()); got == nil || len(got) != 0 {
		t.Errorf("nil engine: %#v", got)
	}
}

func TestAChatThatCantBeDeletedKeepsItsRecord(t *testing.T) {
	chats := OpenChats(filepath.Join(t.TempDir(), "uncli_chats.json"))
	var e *Engine
	if err := e.DeleteChat(t.Context(), chats, "bruv/r/card/c1"); err != nil {
		t.Errorf("a card with no chat: %v", err)
	}
	if err := chats.Set("bruv/r/card/c1", Chat{Session: "s1"}); err != nil {
		t.Fatal(err)
	}
	if err := e.DeleteChat(t.Context(), chats, "bruv/r/card/c1"); err == nil {
		t.Error("deleted with no engine running")
	}
	if got, _ := chats.Get("bruv/r/card/c1"); got != "s1" {
		t.Errorf("record: %q", got)
	}
}

// newSession makes a session as a page does, on a CLI that needn't be set up.
func newSession(t *testing.T, url, meta string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "CreateSessionWith",
		"params": []any{"chat", "", "", "", "", []string{}, map[string]string{"meta": meta}}})
	res, err := http.Post(url+"/uncli/rpc", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct {
		Result struct {
			Session struct{ ID string }
		}
		Error any
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.Result.Session.ID == "" {
		t.Fatalf("no session made: %v, %+v", err, out)
	}
	return out.Result.Session.ID
}

func TestDeletingAChatTakesItsEarlierSessionsAndNoOthers(t *testing.T) {
	e, srv := started(t)
	chats := OpenChats(filepath.Join(t.TempDir(), "uncli_chats.json"))
	newSession(t, srv.URL, "bruv/r/card/c1")
	now := newSession(t, srv.URL, "bruv/r/card/c1")
	unmarked := newSession(t, srv.URL, "") // as one made before UNCLI kept the meta
	other := newSession(t, srv.URL, "bruv/r/card/c12")
	for meta, id := range map[string]string{"bruv/r/card/c1": now, "bruv/r/card/old": unmarked, "bruv/r/card/c12": other} {
		if err := chats.Set(meta, Chat{Session: id}); err != nil {
			t.Fatal(err)
		}
	}
	for _, meta := range []string{"bruv/r/card/c1", "bruv/r/card/old", "bruv/r/card/none"} {
		if err := e.DeleteChat(t.Context(), chats, meta); err != nil {
			t.Fatalf("%s: %v", meta, err)
		}
		if got, _ := chats.Get(meta); got != "" {
			t.Errorf("%s is still on record: %q", meta, got)
		}
	}
	left := e.core.Sessions(uncli.SessionFilter{})
	if len(left) != 1 || left[0].ID != other {
		t.Errorf("left = %+v, want only %s", left, other)
	}
}
