package uncliengine

import (
	"os"
	"path/filepath"
	"testing"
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
