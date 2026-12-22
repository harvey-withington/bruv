package mcp

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// chatServed is one chat's endpoint, as a CLI reaches it through UNCLI.
func chatServed(f *fixture, kind, id string) http.Handler {
	return ChatHandler(func(*http.Request) (*app.CLIChat, error) { return f.svc.CLIChat(f.repoID, kind, id) }, "1.2.3")
}

func (f *fixture) mode(mode llm.AIMode) {
	f.t.Helper()
	if _, err := f.svc.Server().UpdateLLMConfig(llm.LLMConfigEdit{AIMode: &mode}); err != nil {
		f.t.Fatal(err)
	}
}

func rpc(t *testing.T, h http.Handler, method string, params any) json.RawMessage {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	r := decodeReply(t, post(h, string(body)))
	if r.Error != nil {
		t.Fatalf("%s: %+v", method, r.Error)
	}
	return r.Result
}

func decide(t *testing.T, h http.Handler, name string, arguments map[string]any) app.Decision {
	t.Helper()
	var d app.Decision
	if err := json.Unmarshal(rpc(t, h, DecideMethod, map[string]any{"name": name, "arguments": arguments}), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func callTool(t *testing.T, h http.Handler, name string, arguments map[string]any) Result {
	t.Helper()
	var r Result
	if err := json.Unmarshal(rpc(t, h, "tools/call", map[string]any{"name": name, "arguments": arguments}), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestACardChatsEndpointIsBriefedOnItsCardAndOffersItsTools(t *testing.T) {
	f := newFixture(t)
	id := f.card("Plan the trip")
	h := chatServed(f, "card", id)

	var init struct {
		Instructions string `json:"instructions"`
		ServerInfo   struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(rpc(t, h, "initialize", map[string]any{"protocolVersion": "2025-06-18"}), &init); err != nil {
		t.Fatal(err)
	}
	if init.ServerInfo.Name != "BRUV — Home" || !strings.Contains(init.Instructions, "Plan the trip") {
		t.Errorf("initialize: %q, instructions %q", init.ServerInfo.Name, init.Instructions)
	}

	var list struct {
		Tools []Tool `json:"tools"`
	}
	if err := json.Unmarshal(rpc(t, h, "tools/list", nil), &list); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint == nil {
			t.Errorf("%s has no read-only hint", tool.Name)
		}
	}
	// The card chat's own tools, the board's within its reach, and nothing vault-wide.
	for _, want := range []string{"set_fields", "get_card", "add_card_comment"} {
		if !slices.Contains(names, want) {
			t.Errorf("%s not offered: %v", want, names)
		}
	}
	if slices.Contains(names, "list_brands") {
		t.Errorf("a vault-wide tool offered to a chat: %v", names)
	}
}

func TestACLIChatDoesWhatTheModeLetsIt(t *testing.T) {
	f := newFixture(t)
	id := f.card("Plan the trip")
	h := chatServed(f, "card", id)
	retitle := map[string]any{"card_id": id, "title": "Plan the holiday"}

	if d := decide(t, h, "get_card", map[string]any{"card_id": id}); d.Decision != app.DecisionAllow {
		t.Errorf("reading: %+v", d)
	}

	f.mode(llm.AIModeChat)
	if d := decide(t, h, "set_card_title", retitle); d.Decision != app.DecisionDeny || !strings.Contains(d.Reason, "Chat mode") {
		t.Errorf("chat mode: %+v", d)
	}
	// A call that comes anyway is refused, and changes nothing.
	if r := callTool(t, h, "set_card_title", retitle); !r.IsError {
		t.Errorf("chat mode ran a change: %+v", r)
	}
	if got := f.read(id).Title; got != "Plan the trip" {
		t.Errorf("title = %q", got)
	}

	f.mode(llm.AIModeSuggest)
	d := decide(t, h, "set_card_title", retitle)
	if d.Decision != app.DecisionAsk || d.Title != "Make this change to the board?" || d.Detail == "" {
		t.Errorf("suggest mode: %+v", d)
	}
	// One that couldn't be made is refused before the user is asked.
	if d := decide(t, h, "set_card_title", map[string]any{"card_id": "nope", "title": "x"}); d.Decision != app.DecisionDeny || d.Reason == "" {
		t.Errorf("suggest mode, a card out of reach: %+v", d)
	}

	f.mode(llm.AIModeEdit)
	if d := decide(t, h, "set_card_title", retitle); d.Decision != app.DecisionAllow {
		t.Errorf("edit mode: %+v", d)
	}
	if r := callTool(t, h, "set_card_title", retitle); r.IsError {
		t.Fatalf("edit mode: %+v", r)
	}
	card := f.read(id)
	if card.Title != "Plan the holiday" {
		t.Errorf("title = %q", card.Title)
	}
	activity := must(f.vault.ListActivity(5))(t)
	if len(activity) == 0 || activity[0].ActorType != core.ActorLLM || activity[0].Actor != "CLI chat" {
		t.Errorf("the change isn't logged as the CLI chat's: %+v", activity)
	}
}

func TestAProjectChatsEndpointAndOnesThatAreNotThere(t *testing.T) {
	f := newFixture(t)
	if r := decodeReply(t, post(chatServed(f, "project", f.project), `{"jsonrpc":"2.0","id":1,"method":"ping"}`)); r.Error != nil {
		t.Errorf("project chat: %+v", r.Error)
	}
	for _, c := range []struct {
		kind, id string
		status   int
	}{
		{"card", "nope", http.StatusNotFound},
		{"project", "nope", http.StatusNotFound},
		{"agent", "x", http.StatusNotFound}, // no run of its agent under way
		{"board", "x", http.StatusBadRequest},
	} {
		if rec := post(chatServed(f, c.kind, c.id), `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != c.status {
			t.Errorf("%s/%s: status %d, want %d", c.kind, c.id, rec.Code, c.status)
		}
	}
}
