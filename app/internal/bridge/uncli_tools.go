package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// A chat on this computer's UNCLI gets the board tools of the server its
// card or project is on, held to the chat's project there
// (/repos/{repo}/mcp/chat/{kind}/{id}), with this device's token for that
// server. Before each of those tools runs, UNCLI asks BRUV, and BRUV asks
// the server, which knows the mode the user has chosen (Chat, Suggest,
// Edit) and says the change in its own words.

// boardServer is the board tools' name in a session's CLI.
const boardServer = "bruv"

// decideTime is the longest the server is waited on for its word on a call.
const decideTime = 10 * time.Second

// chatTools is where one session's board tools are, and how to reach them.
type chatTools struct {
	url   string
	token string
}

// uncliChatTools finds the chat a session is and its server: from BRUV's
// record, or, for a session whose record isn't made yet (its first
// start), from what the page said it was for, on the server in use.
func (s *Shell) uncliChatTools(session string) (chatTools, bool) {
	meta, chat, recorded := s.uncliChats.Find(session)
	if !recorded {
		meta = s.uncli.SessionMeta(session)
		active, err := s.GetActiveServer()
		if err != nil {
			return chatTools{}, false
		}
		chat.Connection = active.ConnectionID
	}
	path, ok := chatToolsPath(meta)
	if !ok {
		return chatTools{}, false
	}
	base, token := s.local.URL, s.local.Token
	if chat.Connection != "" {
		c, err := s.servers.Connection(chat.Connection)
		if err != nil {
			return chatTools{}, false
		}
		base, token = c.URL, c.DeviceToken
	}
	return chatTools{url: base + path, token: token}, true
}

// chatToolsPath is the server's path of a chat's tools, from its meta
// ("bruv/<vault>/<card|project>/<id>", lib/chat/uncli's chatMeta).
func chatToolsPath(meta string) (string, bool) {
	parts := strings.Split(meta, "/")
	if len(parts) != 4 || parts[0] != "bruv" || (parts[2] != "card" && parts[2] != "project") {
		return "", false
	}
	for _, p := range parts[1:] {
		if p == "" || p == "." || p == ".." {
			return "", false
		}
	}
	return "/repos/" + parts[1] + "/mcp/chat/" + parts[2] + "/" + parts[3], true
}

// uncliServers gives a session its chat's board tools; none for a session
// that is no chat's.
func (s *Shell) uncliServers(session string) map[string]uncliengine.MCPServer {
	tools, ok := s.uncliChatTools(session)
	if !ok {
		return nil
	}
	return map[string]uncliengine.MCPServer{boardServer: {URL: tools.url, Headers: map[string]string{"Authorization": "Bearer " + tools.token}}}
}

// uncliDecide is BRUV's word on a call of the board tools, the server's
// (mcp.DecideMethod). One that can't be had refuses the call: a change
// the user hasn't allowed must not be made.
func (s *Shell) uncliDecide(call uncliengine.ToolCall) uncliengine.Decision {
	tools, ok := s.uncliChatTools(call.Session)
	if !ok {
		return uncliengine.Decision{Decision: uncliengine.DecisionDeny, Reason: "BRUV doesn't know which chat this is, so it changed nothing."}
	}
	d, err := tools.decide(call.Tool, call.Args)
	if err != nil {
		return uncliengine.Decision{Decision: uncliengine.DecisionDeny, Reason: "BRUV couldn't ask its server whether this may run, so it changed nothing: " + err.Error()}
	}
	return d
}

func (t chatTools) decide(tool string, args map[string]any) (uncliengine.Decision, error) {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "bruv/decide", "params": map[string]any{"name": tool, "arguments": args}})
	if err != nil {
		return uncliengine.Decision{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), decideTime)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return uncliengine.Decision{}, err
	}
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return uncliengine.Decision{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return uncliengine.Decision{}, fmt.Errorf("the server answered %s", resp.Status)
	}
	var reply struct {
		Result *struct {
			Decision string `json:"decision"`
			Reason   string `json:"reason"`
			Title    string `json:"title"`
			Detail   string `json:"detail"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return uncliengine.Decision{}, err
	}
	switch {
	case reply.Error != nil:
		return uncliengine.Decision{}, fmt.Errorf("the server refused: %s", reply.Error.Message)
	case reply.Result == nil:
		return uncliengine.Decision{}, fmt.Errorf("the server gave no answer")
	}
	r := reply.Result
	return uncliengine.Decision{Decision: r.Decision, Reason: r.Reason, Title: r.Title, Detail: r.Detail}, nil
}

// UpdateWindowFocus says whether the window is the one the user is in, so the app tells them of what waits on them (a chat's approval) only when they are elsewhere.
func (s *Shell) UpdateWindowFocus(focused bool) error {
	s.focused.Store(focused)
	return nil
}

// uncliWaiting tells the user a chat waits on them, unless they are in
// the window, where the chat shows it.
func (s *Shell) uncliWaiting(what string) {
	if s.focused.Load() {
		return
	}
	s.svc.NotifyChatWaiting(what)
}
