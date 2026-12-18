package uncliengine

import (
	"testing"

	"github.com/harvey-withington/uncli/app/uncli"
)

func TestTheBoardsRuleReachesUNCLIForServersWithAURL(t *testing.T) {
	m := ChatMeta{Repo: "v1", Kind: "card", ID: "c1"}
	servers := mcpServers(func(string) map[string]MCPServer { return m.Board("http://127.0.0.1:9870"+m.ToolsPath(), "tok") })("s1")
	board := servers[BoardServer]
	if board.Replaces == nil || board.ReplacedReason != ReplacedReason {
		t.Fatalf("board = %+v", board)
	}
	if !board.Replaces(uncli.UserMCPServer{Name: "bruv-home", Transport: "http", URL: "http://ripped:9870/repos/v1/mcp"}) {
		t.Error("the user's own server for the vault wasn't replaced")
	}
	if board.Replaces(uncli.UserMCPServer{Name: "bruv", Transport: "stdio", Command: "bruv.exe", Args: []string{"/repos/v1/mcp"}}) {
		t.Error("a command was taken for BRUV's server")
	}
}
