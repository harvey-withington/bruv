package uncliengine

import "testing"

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
