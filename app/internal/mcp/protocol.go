package mcp

import "encoding/json"

// The parts of JSON-RPC 2.0 and of the Model Context Protocol that a
// tools-only server speaks: initialize, ping, tools/list and tools/call.

// protocolVersion is the MCP revision offered when a client names none,
// or one this server doesn't speak.
const protocolVersion = "2025-06-18"

// protocolVersions are the revisions a client may ask for and get.
var protocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// JSON-RPC's own error codes.
const (
	errParse          = -32700
	errInvalidRequest = -32600
	errMethodNotFound = -32601
)

// request is one incoming message. ID stays raw so it is echoed as it
// came (a string or a number), and so a notification (no id) can be told
// from a call.
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Tool is one tool as tools/list describes it.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations *Annotations   `json:"annotations,omitempty"`
}

// Annotations are a tool's behaviour hints (MCP 2025-03-26): hints, not
// guarantees. They are pointers because a hint left out is not false: it
// takes the spec's default, which is the worst case.
type Annotations struct {
	ReadOnlyHint    *bool `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool `json:"openWorldHint,omitempty"`
}

// Result is what tools/call answers. A tool that fails says so here
// (IsError) rather than as a JSON-RPC error, so the model reads why and
// can try again.
type Result struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// Content is one item of a result: text, or an embedded resource.
type Content struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	Resource *Resource `json:"resource,omitempty"`
}

// Resource is a file embedded in a result.
type Resource struct {
	URI      string `json:"uri,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Blob     string `json:"blob,omitempty"`
}

func textResult(text string, isError bool) Result {
	return Result{Content: []Content{{Type: "text", Text: text}}, IsError: isError}
}
