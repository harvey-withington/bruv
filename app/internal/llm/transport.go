package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// maxBody bounds an answer read whole into memory.
const maxBody = 32 << 20

// transport is how an adapter reaches its provider: one address, one way
// of signing a request, one Doer.
type transport struct {
	kind    ProviderKind
	baseURL string
	headers map[string]string
	http    Doer
}

// send makes one request and returns the answer when its status is 200.
// Any other status, and any failure to get an answer, is an *Error. The
// caller closes the body.
func (t transport) send(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, &Error{Provider: t.kind, Kind: ErrBadRequest, Message: "the request couldn't be encoded", Err: err}
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, t.baseURL+path, body)
	if err != nil {
		return nil, &Error{Provider: t.kind, Kind: ErrBadRequest, Message: "the address isn't usable", Err: err}
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range t.headers {
		req.Header.Set(name, value)
	}
	resp, err := t.http.Do(req)
	if err != nil {
		return nil, &Error{Provider: t.kind, Kind: ErrNetwork, Message: "the request failed", Err: err}
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer resp.Body.Close()
	failure, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return nil, statusError(t.kind, resp, failure)
}

// sendJSON makes one request and decodes its whole answer into out.
func (t transport) sendJSON(ctx context.Context, method, path string, payload, out any) error {
	resp, err := t.send(ctx, method, path, payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return t.decode(resp.Body, out)
}

// decode reads a whole JSON answer into out.
func (t transport) decode(body io.Reader, out any) error {
	raw, err := io.ReadAll(io.LimitReader(body, maxBody))
	if err != nil {
		return &Error{Provider: t.kind, Kind: ErrNetwork, Message: "the answer couldn't be read", Err: err}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &Error{Provider: t.kind, Kind: ErrMalformed, Message: "the answer isn't what the API promises", Err: err}
	}
	return nil
}

// parseToolArguments decodes tool arguments sent as a JSON string. No
// arguments at all is legitimate (providers spell it "", "null" or "{}")
// and is an empty map. Anything else that doesn't parse is an error: it
// is most often a reply cut off part-way, and a tool run with half its
// arguments can't be undone.
func parseToolArguments(raw string) (map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return map[string]any{}, nil
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(trimmed), &args); err != nil {
		return nil, err
	}
	if args == nil {
		args = map[string]any{}
	}
	return args, nil
}

// functionTool is a tool as the OpenAI and Ollama APIs take it.
type functionTool struct {
	Type     string      `json:"type"`
	Function functionDef `json:"function"`
}

type functionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

func functionTools(tools []ToolDef) []functionTool {
	out := make([]functionTool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, functionTool{Type: "function", Function: functionDef{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		}})
	}
	return out
}

// finishReason maps the finish_reason of the chat-completions API, and
// Ollama's done_reason, which uses the same words.
func finishReason(reason string) StopReason {
	switch reason {
	case "tool_calls", "function_call":
		return StopToolUse
	case "length":
		return StopMaxTokens
	case "content_filter":
		return StopRefusal
	}
	return StopEnd
}

// finished is why a reply ended, given the reason the API gave and the
// calls it made: some servers say "stop" when they stopped to call tools.
func finished(reason string, calls []ToolCall) StopReason {
	stop := finishReason(reason)
	if stop == StopEnd && len(calls) > 0 {
		return StopToolUse
	}
	return stop
}

// whole reports a reply that arrived in one piece to a caller listening
// for deltas.
func whole(req Request, resp *Response) {
	if req.OnDelta == nil || resp.Content == "" {
		return
	}
	tokens := EstimateTokens(resp.Content)
	if resp.Usage != nil && resp.Usage.CompletionTokens > 0 {
		tokens = resp.Usage.CompletionTokens
	}
	req.OnDelta(Delta{Text: resp.Content, OutputTokens: tokens})
}

// EstimateTokens is the four-characters-a-token rule of thumb: good
// enough to rank prompts and show progress, never used for billing.
func EstimateTokens(text string) int {
	return (len([]rune(text)) + 3) / 4
}
