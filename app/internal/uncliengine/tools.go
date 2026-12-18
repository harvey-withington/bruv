package uncliengine

import "github.com/harvey-withington/uncli/app/uncli"

// The host's own tools in a session: BRUV's board tools, as an MCP server
// the session's CLI is started with, and BRUV's word on each of their
// calls before it runs (UNCLI's MCPServers and HostToolPolicy).

// MCPServer is one of BRUV's MCP servers, as a session's CLI reaches it.
type MCPServer struct {
	URL     string
	Headers map[string]string
	// Replaces is whether one of the user's own MCP servers, at this URL,
	// is this one too (their CLI's own copy of BRUV): it is left out of
	// the session, saying ReplacedReason. nil: only one at URL itself.
	Replaces       func(url string) bool
	ReplacedReason string
}

// ToolCall is a call of one of those servers' tools.
type ToolCall struct {
	Session string
	Server  string
	Tool    string
	Args    map[string]any
}

// Decision is BRUV's word on a call: DecisionAllow, DecisionDeny (Reason
// is told to the model) or DecisionAsk (the user is asked, shown Title
// and Detail); "" leaves it to UNCLI.
type Decision struct {
	Decision string
	Reason   string
	Title    string
	Detail   string
}

// The decisions.
const (
	DecisionAllow = uncli.PolicyAllow
	DecisionDeny  = uncli.PolicyDeny
	DecisionAsk   = uncli.PolicyAsk
)

func mcpServers(servers func(session string) map[string]MCPServer) func(string) map[string]uncli.MCPServer {
	if servers == nil {
		return nil
	}
	return func(session string) map[string]uncli.MCPServer {
		out := map[string]uncli.MCPServer{}
		for name, s := range servers(session) {
			out[name] = uncli.MCPServer{URL: s.URL, Headers: s.Headers, Replaces: replaces(s.Replaces), ReplacedReason: s.ReplacedReason}
		}
		return out
	}
}

// replaces asks BRUV's rule of the user's servers that have a URL; a
// command (stdio) is never BRUV's.
func replaces(rule func(string) bool) func(uncli.UserMCPServer) bool {
	if rule == nil {
		return nil
	}
	return func(u uncli.UserMCPServer) bool { return u.URL != "" && rule(u.URL) }
}

func hostToolPolicy(decide func(ToolCall) Decision) uncli.HostToolPolicy {
	if decide == nil {
		return nil
	}
	return func(call uncli.HostToolCall) uncli.HostDecision {
		d := decide(ToolCall{Session: call.Session, Server: call.Server, Tool: call.Tool, Args: call.Args})
		out := uncli.HostDecision{Decision: d.Decision, Reason: d.Reason}
		if d.Decision == DecisionAsk {
			out.Prompt = &uncli.HostPrompt{Title: d.Title, Detail: d.Detail}
		}
		return out
	}
}

// SessionMeta is what the page said a session is for when it made it,
// while this UNCLI runs; "" after a restart, or when it isn't running.
func (e *Engine) SessionMeta(session string) string {
	if e == nil || e.core == nil {
		return ""
	}
	return e.core.SessionMeta(session)
}

// waiting tells of a session waiting on the user, with what it asks: the
// prompt's title, and its detail when there is one.
func waiting(told func(session, what string)) func(string, uncli.HostPrompt) {
	if told == nil {
		return nil
	}
	return func(session string, prompt uncli.HostPrompt) {
		what := prompt.Title
		if prompt.Detail != "" {
			what += "\n" + prompt.Detail
		}
		told(session, what)
	}
}
