package uncliengine

import "testing"

func TestAChatsToolsAreAtItsMetasPath(t *testing.T) {
	for meta, want := range map[string]string{
		"bruv/r1/card/c1":    "/repos/r1/mcp/chat/card/c1",
		"bruv/r1/project/p1": "/repos/r1/mcp/chat/project/p1",
		"bruv/r1/agent/a1":   "", // an agent's run is no page's chat
		"bruv/r1/other/a1":   "",
		"bruv/../card/c1":    "",
		"bruv/r1/card":       "",
		"other/r1/card/c1":   "",
		"":                   "",
	} {
		m, ok := ParseChatMeta(meta)
		got := ""
		if ok {
			got = m.ToolsPath()
		}
		if got != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", meta, got, ok, want)
		}
	}
}

func TestAnAgentsMetaIsAChatMetaOfKindAgent(t *testing.T) {
	m, ok := ParseSessionMeta(AgentMeta("r1", "c1"))
	if !ok || m != (ChatMeta{Repo: "r1", Kind: KindAgent, ID: "c1"}) || m.ToolsPath() != "/repos/r1/mcp/chat/agent/c1" {
		t.Errorf("AgentMeta reads as %+v %v", m, ok)
	}
	if _, ok := ParseSessionMeta("bruv/r1/card/c1"); !ok {
		t.Error("a chat's meta is a session's too")
	}
}

func TestAChatsBoardToolsReplaceTheUsersOwnForItsVault(t *testing.T) {
	m := ChatMeta{Repo: "280dd679-9eb6-483e-9be2-1184a0a401f4", Kind: "card", ID: "c1"}
	for url, want := range map[string]bool{
		"http://ripped.tail2ebd58.ts.net:9870/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcp":  true,
		"https://ripped.example.ts.net/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcp/":        true,
		"http://127.0.0.1:9870/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcp/chat/card/c2":    true,
		"http://100.64.0.7:9870/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcp?x=1":            true,
		"http://ripped.tail2ebd58.ts.net:9870/repos/another-vault/mcp":                         false,
		"http://ripped.tail2ebd58.ts.net:9870/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcpx": false,
		"http://example.com/mcp": false,
		"ftp://ripped/repos/280dd679-9eb6-483e-9be2-1184a0a401f4/mcp": false,
		"::not a url": false,
	} {
		if got := m.Replaces(url); got != want {
			t.Errorf("Replaces(%q) = %v, want %v", url, got, want)
		}
	}
	board := m.Board("http://127.0.0.1:9870"+m.ToolsPath(), "tok")[BoardServer]
	if board.Replaces == nil || board.ReplacedReason == "" || board.Headers["Authorization"] != "Bearer tok" {
		t.Errorf("board = %+v", board)
	}
}
