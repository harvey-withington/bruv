package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// One chat's tools for a CLI that answers it through UNCLI (decision
// 0011): those BRUV's own chats have, held to the chat's project, with
// the chat's brief as the server's instructions. Beside MCP's methods it
// answers DecideMethod, which the desktop app's UNCLI asks before each
// tool of this server runs.

// DecideMethod asks whether a call may run now (app.CLIChat.Decide).
// Params: {"name": tool, "arguments": {...}}; result: an app.Decision.
const DecideMethod = "bruv/decide"

// ChatHandler serves the MCP endpoint of the chat resolve picks for each
// request.
func ChatHandler(resolve func(*http.Request) (*app.CLIChat, error), version string) http.Handler {
	return newHandler(func(r *http.Request) (endpoint, error) {
		c, err := resolve(r)
		if err != nil {
			return nil, err
		}
		return chatEndpoint{c}, nil
	}, version)
}

type chatEndpoint struct{ chat *app.CLIChat }

func (c chatEndpoint) serverName() string   { return c.chat.VaultName }
func (c chatEndpoint) instructions() string { return c.chat.Brief }

func (c chatEndpoint) tools() []Tool {
	defs := c.chat.Tools.Definitions()
	out := make([]Tool, 0, len(defs))
	for _, d := range defs {
		out = append(out, Tool{Name: d.Name, Description: d.Description, InputSchema: d.Parameters, Annotations: c.annotations(d.Name)})
	}
	return out
}

// annotations are the board tool's own, and for a chat's own tools what
// IsWrite says of them: one that may overwrite a value.
func (c chatEndpoint) annotations(name string) *Annotations {
	if t, ok := registry[name]; ok {
		return annotations(t.effect)
	}
	if c.chat.Tools.IsWrite(name) {
		return annotations(effectReplace)
	}
	return annotations(effectRead)
}

// call runs a tool the mode lets run now. Asking the user is the
// desktop's (DecideMethod), so a call that gets here after Ask was
// approved; one the mode refuses is refused here too.
func (c chatEndpoint) call(name string, arguments map[string]any) Result {
	if arguments == nil {
		arguments = map[string]any{}
	}
	toolCall := llm.ToolCall{ID: uuid.NewString(), Name: name, Arguments: arguments}
	if d := c.chat.Decide(toolCall); d.Decision == app.DecisionDeny {
		return textResult("error: "+d.Reason, true)
	}
	result := c.chat.Tools.Call(context.Background(), toolCall)
	return textResult(result.Text, result.IsError)
}

func (c chatEndpoint) extra(method string, params json.RawMessage) (any, bool) {
	if method != DecideMethod {
		return nil, false
	}
	var p struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Name == "" {
		return app.Decision{Decision: app.DecisionDeny, Reason: "BRUV couldn't read which tool was called"}, true
	}
	if p.Arguments == nil {
		p.Arguments = map[string]any{}
	}
	return c.chat.Decide(llm.ToolCall{Name: p.Name, Arguments: p.Arguments}), true
}
