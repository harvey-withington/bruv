package mcp

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/agent"
	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/webtool"
)

// A card's agent uses the tools this server offers everyone else, across
// the whole vault, with the web tools and three of its own beside them.
// It is given only the ones its settings name. Linking this package in is
// what gives an agent its tools.
func init() {
	app.RegisterAgentTools(app.AgentToolkit{Toolset: NewAgentTools, Options: AgentOptions})
}

// Where a tool an agent may be given comes from (app.AgentTool.Group).
const (
	groupAgent = "agent"
	groupWeb   = "web"
	groupBoard = "board"
)

// ownAgentTools are the tools only an agent has.
func ownAgentTools(v *app.Tools) []llm.ToolDef {
	return []llm.ToolDef{
		{
			Name:        agent.ToolNotify,
			Description: "Send a notification to the user. Use this to report results or alert the user about something important.",
			Parameters: object(map[string]any{
				"title": str("Notification title (short)"),
				"body":  str("Notification body (details)"),
			}, "title", "body"),
		},
		{
			Name: agent.ToolUpdateSelf,
			Description: "Update this card's intrinsic fields (title, due date, tags) and/or content blocks. The 'Current Card State' section of the system prompt lists each block's type (text, list, checklist, number, etc.) — match the value format to that type:\n" +
				"  - text / description / findings: send a plain string.\n" +
				"  - list: send an ARRAY of strings, one per list item, e.g. [\"Phnom Penh 20 May $60\", \"Bali 12 Jun $85\"].\n" +
				"  - checklist: send an ARRAY of strings (each becomes an unchecked item) OR an array of {text, done} objects to set done state.\n" +
				"  - number: send a number (or numeric string).\n" +
				"  - date: send an ISO-8601 date/time string.\n" +
				"  - select / radio: send the chosen option as a string.\n" +
				"If you send a plain string to a list or checklist block it will be split by newlines as a fallback, but sending an array is strongly preferred. Use existing block keys to update them; use a new key to create a new text block.\n" +
				"To change intrinsic card fields, use the top-level 'title', 'due_date', or 'tags' parameters.",
			Parameters: updateSelfSchema(v),
		},
		{
			Name:        agent.ToolHTTPRequest,
			Description: "Make an HTTP request to an external API. Returns the response body.",
			Parameters: object(map[string]any{
				"method": map[string]any{"type": "string", "description": "HTTP method (GET, POST, PUT, DELETE)", "enum": []any{"GET", "POST", "PUT", "DELETE"}},
				"url":    str("The URL to request"),
				"body":   str("Request body (for POST/PUT). Optional."),
			}, "method", "url"),
		},
	}
}

// updateSelfSchema is update_card's schema without the card: update_self
// is update_card held to the agent's own card.
func updateSelfSchema(v *app.Tools) map[string]any {
	for _, tool := range cardDefinitions("", "") {
		if tool.Name != "update_card" {
			continue
		}
		props := maps.Clone(tool.InputSchema["properties"].(map[string]any))
		delete(props, "card_id")
		return object(props)
	}
	return object(map[string]any{})
}

// AgentOptions is every tool an agent of the vault may be given: its
// own, the web's, and the board's except those that start or change
// agents.
func AgentOptions(v *app.Tools) []app.AgentTool {
	var out []app.AgentTool
	for _, tool := range ownAgentTools(v) {
		option := app.AgentTool{ID: tool.Name, Description: tool.Description, Group: groupAgent, Writes: tool.Name == agent.ToolUpdateSelf}
		if tool.Name == agent.ToolHTTPRequest {
			option.Group = groupWeb
		}
		out = append(out, option)
	}
	for _, tool := range webtool.Definitions() {
		out = append(out, app.AgentTool{ID: tool.Name, Description: tool.Description, Group: groupWeb})
	}
	for _, tool := range Definitions(v) {
		if agent.MayUse(tool.Name) {
			out = append(out, app.AgentTool{ID: tool.Name, Description: tool.Description, Group: groupBoard, Writes: IsWrite(tool.Name)})
		}
	}
	return out
}

// agentTools is the tools of one run of one agent.
type agentTools struct {
	req app.AgentToolsRequest
}

// NewAgentTools is the tools for a run of an agent.
func NewAgentTools(req app.AgentToolsRequest) chat.Toolset { return &agentTools{req: req} }

// offered reports whether this agent may call a tool.
func (t *agentTools) offered(name string) bool {
	switch {
	case !slices.Contains(t.req.Allowed, name) || !agent.MayUse(name):
		return false
	case webtool.Is(name), name == agent.ToolHTTPRequest:
		return t.req.Web != nil
	case name == agent.ToolNotify:
		return t.req.Notify != nil
	case strings.Contains(name, externalSeparator):
		return t.req.External != nil && t.req.External.Owns(name)
	}
	return true
}

// externalSeparator sits between a server's name and its tool's in the
// name of an MCP server's tool, and in no other tool's name.
const externalSeparator = "__"

func (t *agentTools) Definitions() []llm.ToolDef {
	var defs []llm.ToolDef
	for _, tool := range slices.Concat(ownAgentTools(t.req.Vault), webtool.Definitions()) {
		if t.offered(tool.Name) {
			defs = append(defs, tool)
		}
	}
	for _, tool := range Definitions(t.req.Vault) {
		if t.offered(tool.Name) {
			defs = append(defs, llm.ToolDef{Name: tool.Name, Description: tool.Description, Parameters: tool.InputSchema})
		}
	}
	if t.req.External != nil {
		for _, tool := range t.req.External.Tools() {
			if slices.Contains(t.req.Allowed, tool.ID) {
				defs = append(defs, llm.ToolDef{Name: tool.ID, Description: tool.Description, Parameters: tool.Parameters})
			}
		}
	}
	return defs
}

// IsWrite is never asked to matter: nobody reviews an agent's changes
// before they are made.
func (t *agentTools) IsWrite(name string) bool { return IsWrite(name) }

func (t *agentTools) Stage(llm.ToolCall) chat.Staging { return chat.Staging{} }

func (t *agentTools) Nudges([]llm.ToolCall, []core.PendingEdit) []string { return nil }

func (t *agentTools) Call(ctx context.Context, call llm.ToolCall) chat.ToolResult {
	if !t.offered(call.Name) {
		return refused("this agent isn't allowed to use %s", call.Name)
	}
	if guard := t.req.Guard; guard != nil {
		if note, repeated := guard.Repeat(call.Name, call.Arguments); repeated {
			return chat.ToolResult{Text: note, Summary: "Skipped a repeated " + call.Name}
		}
	}
	result := t.run(ctx, call)
	if t.req.Guard != nil {
		t.req.Guard.Record(result.IsError)
	}
	return result
}

func (t *agentTools) run(ctx context.Context, call llm.ToolCall) chat.ToolResult {
	a := args(maps.Clone(call.Arguments))
	if a == nil {
		a = args{}
	}
	switch {
	case strings.Contains(call.Name, externalSeparator):
		return t.req.External.Call(ctx, call.Name, call.Arguments)
	case webtool.Is(call.Name):
		text, summary, failed, _ := t.req.Web.Call(ctx, call.Name, call.Arguments)
		return chat.ToolResult{Text: text, Summary: summary, IsError: failed}
	case call.Name == agent.ToolHTTPRequest:
		method, address := strings.ToUpper(a.str("method")), a.str("url")
		text, err := t.req.Web.Request(ctx, method, address, a.str("body"))
		if err != nil {
			return refused("%v", err)
		}
		return chat.ToolResult{Text: text, Summary: fmt.Sprintf("%s %s", method, address)}
	case call.Name == agent.ToolNotify:
		title, body := a.str("title"), a.str("body")
		if title == "" {
			return refused("title is required")
		}
		t.req.Notify(title, body)
		return chat.ToolResult{Text: "Notification sent to user.", Summary: "Notified: " + title}
	case call.Name == agent.ToolUpdateSelf:
		// update_card held to the agent's own card: one way of updating,
		// so the activity log and every client hear of the agent's edits.
		a["card_id"] = t.req.CardID
		if result := t.native("update_card", a); result.IsError {
			return result
		}
		return chat.ToolResult{Text: "Card blocks updated successfully.", Summary: "Updated its card"}
	}
	return t.native(call.Name, a)
}

// native runs one of the board tools, anywhere in the vault.
func (t *agentTools) native(name string, a args) chat.ToolResult {
	result := Call(t.req.Vault, name, a)
	text := flatten(result)
	if result.IsError {
		return chat.ToolResult{Text: text, IsError: true}
	}
	return chat.ToolResult{Text: text, Summary: Summary(name, a, text)}
}
