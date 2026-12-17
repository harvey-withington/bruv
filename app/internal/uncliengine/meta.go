package uncliengine

import "strings"

// BoardServer is the board tools' name in a session's CLI.
const BoardServer = "bruv"

// ChatMeta is which chat a session is, as the page said when it made it:
// "bruv/<vault>/<card|project>/<id>" (lib/chat/uncli's chatMeta).
type ChatMeta struct {
	Repo string
	Kind string
	ID   string
}

// ParseChatMeta reads a session's meta; false for one that is no chat's.
func ParseChatMeta(meta string) (ChatMeta, bool) {
	parts := strings.Split(meta, "/")
	if len(parts) != 4 || parts[0] != "bruv" || (parts[2] != "card" && parts[2] != "project") {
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

// Board is a session's board tools, at url, reached with token.
func Board(url, token string) map[string]MCPServer {
	return map[string]MCPServer{BoardServer: {URL: url, Headers: map[string]string{"Authorization": "Bearer " + token}}}
}
