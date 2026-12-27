package uncliengine

import (
	"net/url"
	"path"
	"strings"
)

// BoardServer is the board tools' name in a session's CLI.
const BoardServer = "bruv"

// ChatMeta is which chat a session is, as the page said when it made it:
// "bruv/<vault>/<card|project>/<id>" (lib/chat/uncli's chatMeta). A run
// of a card's agent on a CLI is "bruv/<vault>/agent/<card>" (AgentMeta):
// a session the service made, with no page.
type ChatMeta struct {
	Repo string
	Kind string
	ID   string
}

// String is the meta as the page gives it.
func (m ChatMeta) String() string { return "bruv/" + m.Repo + "/" + m.Kind + "/" + m.ID }

// The kinds of session.
const (
	KindCard    = "card"
	KindProject = "project"
	KindAgent   = "agent"
)

// AgentMeta is the meta of a run of a card's agent.
func AgentMeta(repo, card string) string {
	return ChatMeta{Repo: repo, Kind: KindAgent, ID: card}.String()
}

// ParseChatMeta reads the meta of a session a page made; false for one
// that is no chat's, an agent's run included: a device can't record one.
func ParseChatMeta(meta string) (ChatMeta, bool) {
	m, ok := ParseSessionMeta(meta)
	return m, ok && m.Kind != KindAgent
}

// ParseSessionMeta reads any session's meta: a chat's or an agent's run.
func ParseSessionMeta(meta string) (ChatMeta, bool) {
	parts := strings.Split(meta, "/")
	if len(parts) != 4 || parts[0] != "bruv" || (parts[2] != KindCard && parts[2] != KindProject && parts[2] != KindAgent) {
		return ChatMeta{}, false
	}
	for _, p := range parts[1:] {
		if p == "" || p == "." || p == ".." {
			return ChatMeta{}, false
		}
	}
	return ChatMeta{Repo: parts[1], Kind: parts[2], ID: parts[3]}, true
}

// ToolsPath is the server's path of the chat's board tools.
func (m ChatMeta) ToolsPath() string {
	return "/repos/" + m.Repo + "/mcp/chat/" + m.Kind + "/" + m.ID
}

// ReplacedReason is what a session's MCP list says of the user's own BRUV
// server, left out of a chat that has its board tools.
const ReplacedReason = "Left out: BRUV gives this chat its own board tools, for this card or project, which follow the chat's mode"

// Board is a chat's board tools, at url, reached with token. They replace
// the user's own MCP server for the chat's vault, wherever it is reached
// (Replaces): two sets of the same tools would leave the model to choose,
// and the user's would skip the chat's mode.
func (m ChatMeta) Board(url, token string) map[string]MCPServer {
	return map[string]MCPServer{BoardServer: {
		URL:            url,
		Headers:        map[string]string{"Authorization": "Bearer " + token},
		Replaces:       m.Replaces,
		ReplacedReason: ReplacedReason,
	}}
}

// Replaces is whether url is a BRUV server's MCP endpoint for the chat's
// vault: /repos/<vault>/mcp, at whatever address. A vault's id is its own
// on every server, so the address doesn't matter; a server for another
// vault is kept.
func (m ChatMeta) Replaces(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	base := "/repos/" + m.Repo + "/mcp"
	p := path.Clean("/" + u.Path)
	return p == base || strings.HasPrefix(p, base+"/")
}
