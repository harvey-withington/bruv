package mcp

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/agent"
	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/webtool"
)

// api answers for the web with one page.
type api struct{ asked []string }

func (w *api) Do(req *http.Request) (*http.Response, error) {
	w.asked = append(w.asked, req.Method+" "+req.URL.String())
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"fare": 60}`)), Request: req}, nil
}

// agentRun is the tools of one run of the agent of a card.
func (f *fixture) agentRun(cardID string, more func(*app.AgentToolsRequest), allowed ...string) chat.Toolset {
	req := app.AgentToolsRequest{Vault: f.vault, CardID: cardID, Allowed: allowed, Guard: agent.NewGuard()}
	if more != nil {
		more(&req)
	}
	return NewAgentTools(req)
}

func TestAnAgentIsOfferedOnlyWhatItsSettingsName(t *testing.T) {
	f := newFixture(t)
	id := f.card("Fares")
	web := func(req *app.AgentToolsRequest) {
		req.Web = webtool.New(&api{})
		req.Notify = func(string, string) {}
	}

	if got := toolNames(f.agentRun(id, web)); len(got) != 0 {
		t.Errorf("an agent with no tools is offered %v", got)
	}
	got := sorted(toolNames(f.agentRun(id, web, "get_card", agent.ToolNotify, agent.ToolUpdateSelf, agent.ToolHTTPRequest, webtool.Fetch, "run_card_agent", "configure_card_agent", "no_such_tool")))
	want := sorted([]string{"get_card", agent.ToolNotify, agent.ToolUpdateSelf, agent.ToolHTTPRequest, webtool.Fetch})
	if !slices.Equal(got, want) {
		t.Errorf("offered %v, want %v", got, want)
	}
	// With no way to the web or to the user, those tools aren't there.
	if got := toolNames(f.agentRun(id, nil, agent.ToolNotify, agent.ToolHTTPRequest, webtool.Fetch, "get_card")); !slices.Equal(got, []string{"get_card"}) {
		t.Errorf("with no web and no notifier, offered %v", got)
	}

	tools := f.agentRun(id, web, "get_card")
	for _, name := range []string{"update_card", agent.ToolNotify, "run_card_agent"} {
		if result := run(t, tools, name, map[string]any{"card_id": id}); !result.IsError || !strings.Contains(result.Text, "isn't allowed to use "+name) {
			t.Errorf("%s was not refused: %+v", name, result)
		}
	}
}

func TestTheToolsAnAgentMayBeGiven(t *testing.T) {
	f := newFixture(t)
	groups := map[string]app.AgentTool{}
	for _, tool := range AgentOptions(f.vault) {
		if _, twice := groups[tool.ID]; twice {
			t.Errorf("%s is listed twice", tool.ID)
		}
		if tool.Description == "" {
			t.Errorf("%s has no description", tool.ID)
		}
		groups[tool.ID] = tool
	}
	for id, want := range map[string]app.AgentTool{
		agent.ToolNotify:      {Group: groupAgent},
		agent.ToolUpdateSelf:  {Group: groupAgent, Writes: true},
		webtool.Search:        {Group: groupWeb},
		agent.ToolHTTPRequest: {Group: groupWeb},
		"get_card":            {Group: groupBoard},
		"create_card":         {Group: groupBoard, Writes: true},
	} {
		if got := groups[id]; got.Group != want.Group || got.Writes != want.Writes {
			t.Errorf("%s is %+v, want group %q writes %v", id, got, want.Group, want.Writes)
		}
	}
	for _, id := range []string{"run_card_agent", "configure_card_agent"} {
		if _, ok := groups[id]; ok {
			t.Errorf("an agent may be given %s", id)
		}
	}
	if len(groups) != len(registry)-2+len(webtool.Definitions())+3 {
		t.Errorf("%d tools listed, of %d on the board", len(groups), len(registry))
	}
}

func TestAnAgentsOwnTools(t *testing.T) {
	f := newFixture(t)
	id, other := f.card("Fares"), f.card("Other")
	web := &api{}
	var notified []string
	tools := f.agentRun(id, func(req *app.AgentToolsRequest) {
		req.Web = webtool.New(web)
		req.Notify = func(title, body string) { notified = append(notified, title+": "+body) }
	}, agent.ToolNotify, agent.ToolUpdateSelf, agent.ToolHTTPRequest, "set_card_title")

	if result := run(t, tools, agent.ToolNotify, map[string]any{"title": "Cheap fare", "body": "Bali $85"}); result.IsError || result.Text != "Notification sent to user." {
		t.Errorf("notify: %+v", result)
	}
	if !slices.Equal(notified, []string{"Cheap fare: Bali $85"}) {
		t.Errorf("notified %v", notified)
	}
	if result := run(t, tools, agent.ToolNotify, map[string]any{"body": "x"}); !result.IsError {
		t.Errorf("a notification with no title was sent: %+v", result)
	}

	// update_self is held to the agent's own card, whatever card it names.
	result := run(t, tools, agent.ToolUpdateSelf, map[string]any{"card_id": other, "title": "Fares, checked", "updates": []any{map[string]any{"key": "Findings", "value": "Bali $85"}}})
	if result.IsError {
		t.Fatalf("update_self: %+v", result)
	}
	if card := f.read(id); card.Title != "Fares, checked" || block(t, card, "Findings").Value != "Bali $85" {
		t.Errorf("the agent's card is %+v", card)
	}
	if f.read(other).Title != "Other" {
		t.Error("update_self reached another card")
	}
	for _, def := range tools.Definitions() {
		if def.Name == agent.ToolUpdateSelf {
			if _, has := def.Parameters["properties"].(map[string]any)["card_id"]; has {
				t.Error("update_self asks for a card")
			}
		}
	}

	if result := run(t, tools, agent.ToolHTTPRequest, map[string]any{"method": "post", "url": "https://api.example.com/fares", "body": "{}"}); result.IsError || !strings.Contains(result.Text, `"fare": 60`) {
		t.Errorf("http_request: %+v", result)
	}
	if !slices.Equal(web.asked, []string{"POST https://api.example.com/fares"}) {
		t.Errorf("asked %v", web.asked)
	}
	if result := run(t, tools, agent.ToolHTTPRequest, map[string]any{"method": "TRACE", "url": "https://api.example.com"}); !result.IsError {
		t.Errorf("a TRACE was sent: %+v", result)
	}

	// A board tool reaches the whole vault.
	if result := run(t, tools, "set_card_title", map[string]any{"card_id": other, "title": "Other, renamed"}); result.IsError || result.Summary == "" {
		t.Errorf("set_card_title: %+v", result)
	}
	if f.read(other).Title != "Other, renamed" {
		t.Error("the board tool changed nothing")
	}
}

func TestAnAgentIsNotLeftToRepeatItselfOrToFailForever(t *testing.T) {
	f := newFixture(t)
	id := f.card("Fares")
	guard := agent.NewGuard()
	tools := f.agentRun(id, func(req *app.AgentToolsRequest) { req.Guard = guard }, "get_card")

	if result := run(t, tools, "get_card", map[string]any{"card_id": id}); result.IsError || !strings.Contains(result.Text, "Fares") {
		t.Fatalf("get_card: %+v", result)
	}
	if result := run(t, tools, "get_card", map[string]any{"card_id": id}); result.IsError || !strings.HasPrefix(result.Text, "Skipped: ") {
		t.Errorf("the same call again: %+v", result)
	}
	for i := range 10 {
		if guard.StopReason() != "" {
			return
		}
		run(t, tools, "get_card", map[string]any{"card_id": strings.Repeat("0", i+1)})
	}
	t.Error("ten failed calls and the run goes on")
}

func TestCardAgentTools(t *testing.T) {
	f := newFixture(t)
	id := f.card("Fares")

	view := f.object("get_card_agent", map[string]any{"card_id": id})
	if view["card_title"] != "Fares" || view["running"] != false {
		t.Errorf("an agent not yet made reads as %v", view)
	}
	offered := view["options"].(map[string]any)["tools"].([]any)
	if len(offered) != len(AgentOptions(f.vault)) {
		t.Errorf("%d tools to choose from, want %d", len(offered), len(AgentOptions(f.vault)))
	}

	done := f.object("configure_card_agent", map[string]any{
		"card_id": id, "enabled": true, "goal": "Check the fares to Bali.", "schedule": "@every 6h",
		"allowed_tools": []any{agent.ToolUpdateSelf, webtool.Search},
	})
	config := done["config"].(map[string]any)
	if config["goal"] != "Check the fares to Bali." || config["enabled"] != true || done["summary"] == "" {
		t.Errorf("configured as %v", done)
	}
	view = f.object("get_card_agent", map[string]any{"card_id": id})
	if got := view["config"].(map[string]any)["allowed_tools"].([]any); len(got) != 2 {
		t.Errorf("the agent reads back with tools %v", got)
	}

	// A change names only what changes.
	f.object("configure_card_agent", map[string]any{"card_id": id, "enabled": false})
	if got := f.object("get_card_agent", map[string]any{"card_id": id})["config"].(map[string]any); got["goal"] != "Check the fares to Bali." || got["enabled"] == true {
		t.Errorf("switching it off left %v", got)
	}
}

// outside stands in for the tools of a vault's MCP servers.
type outside struct{ called []string }

func (o *outside) Tools() []app.ExternalTool {
	return []app.ExternalTool{
		{ID: "files__read", Server: "files", Name: "read", Description: "Read a file.", Parameters: map[string]any{"type": "object"}},
		{ID: "files__write", Server: "files", Name: "write", Description: "Write a file."},
	}
}

func (o *outside) Owns(id string) bool { return id == "files__read" || id == "files__write" }

func (o *outside) Call(_ context.Context, id string, arguments map[string]any) chat.ToolResult {
	o.called = append(o.called, id)
	return chat.ToolResult{Text: "contents of " + arguments["path"].(string), Summary: "Used " + id}
}

func TestAnAgentUsesTheToolsOfMCPServersItWasGiven(t *testing.T) {
	f := newFixture(t)
	id := f.card("Fares")
	servers := &outside{}
	with := func(req *app.AgentToolsRequest) { req.External = servers }

	tools := f.agentRun(id, with, "get_card", "files__read", "gone__tool")
	if got := sorted(toolNames(tools)); !slices.Equal(got, []string{"files__read", "get_card"}) {
		t.Errorf("offered %v", got)
	}
	if result := run(t, tools, "files__read", map[string]any{"path": "a.md"}); result.IsError || result.Text != "contents of a.md" || result.Summary != "Used files__read" {
		t.Errorf("files__read: %+v", result)
	}
	// One it wasn't given, and one whose server is not running.
	for _, name := range []string{"files__write", "gone__tool"} {
		if result := run(t, tools, name, map[string]any{"path": "a.md"}); !result.IsError || !strings.Contains(result.Text, "isn't allowed to use "+name) {
			t.Errorf("%s was not refused: %+v", name, result)
		}
	}
	if !slices.Equal(servers.called, []string{"files__read"}) {
		t.Errorf("the servers were called with %v", servers.called)
	}
	// With no servers at all, a tool of one is simply not there.
	if got := toolNames(f.agentRun(id, nil, "files__read")); len(got) != 0 {
		t.Errorf("with no servers, offered %v", got)
	}
}
