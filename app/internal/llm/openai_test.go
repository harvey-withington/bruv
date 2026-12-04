package llm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestOpenAIShapesTheRequest(t *testing.T) {
	api := provider(t, ok(fixture(t, "openai_text.json")))
	p := mustProvider(t, OpenAI, "sk-key", "", Options{HTTP: api})

	if _, err := p.Complete(background, toolConversation); err != nil {
		t.Fatal(err)
	}
	got := api.only()
	wantEqual(t, "method", got.method, "POST")
	wantEqual(t, "url", got.url, "https://api.openai.com/v1/chat/completions")
	wantEqual(t, "authorization", got.header.Get("Authorization"), "Bearer sk-key")
	wantJSON(t, "body", got.body, `{
		"model": "the-model",
		"max_completion_tokens": 16000,
		"tools": [{"type": "function", "function": {
			"name": "set_card_title",
			"description": "Rename a card.",
			"parameters": {"type": "object", "properties": {"title": {"type": "string"}}}
		}}],
		"messages": [
			{"role": "system", "content": "You keep a board."},
			{"role": "user", "content": "Retitle the card."},
			{"role": "assistant", "content": "On it.", "tool_calls": [
				{"id": "call_1", "type": "function", "function": {"name": "set_card_title", "arguments": "{\"title\":\"New\"}"}},
				{"id": "call_2", "type": "function", "function": {"name": "list_card_types", "arguments": "{}"}}
			]},
			{"role": "tool", "content": "done", "tool_call_id": "call_1"},
			{"role": "tool", "content": "note, task", "tool_call_id": "call_2"},
			{"role": "user", "content": "Thanks."}
		]
	}`)
}

func TestOpenAICompatibleNeedsAnAddressAndNoKey(t *testing.T) {
	if _, err := NewProvider(OpenAICompatible, "", "", Options{}); err == nil {
		t.Fatal("a compatible provider with no address was built: it would have called OpenAI")
	}

	api := provider(t, ok(fixture(t, "openai_text.json")))
	p := mustProvider(t, OpenAICompatible, "", " http://localhost:1234/v1/ ", Options{HTTP: api})
	wantEqual(t, "kind", p.Kind(), OpenAICompatible)
	if _, err := p.Complete(background, Request{Model: "local", Messages: []Message{{Role: RoleUser, Content: "Hi"}}}); err != nil {
		t.Fatal(err)
	}
	got := api.only()
	wantEqual(t, "url", got.url, "http://localhost:1234/v1/chat/completions")
	if _, signed := got.header["Authorization"]; signed {
		t.Error("a request with no key carries an Authorization header")
	}
	if _, has := got.body["tools"]; has {
		t.Error("a request with no tools sends a tools list")
	}
}

func TestOpenAIReadsText(t *testing.T) {
	p := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, ok(fixture(t, "openai_text.json")))})

	var deltas []Delta
	resp, err := p.Complete(background, Request{Model: "gpt-5.5", OnDelta: func(d Delta) { deltas = append(deltas, d) }})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "content", resp.Content, "Hello, board keeper.")
	wantEqual(t, "model", resp.Model, "gpt-5.5-2026-04-01")
	wantEqual(t, "stop", resp.StopReason, StopEnd)
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 31, CompletionTokens: 6, TotalTokens: 37})
	// OpenAI isn't streamed: the listener hears the whole reply once.
	wantEqual(t, "deltas", deltas, []Delta{{Text: "Hello, board keeper.", OutputTokens: 6}})
}

func TestOpenAIReadsToolCalls(t *testing.T) {
	p := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, ok(fixture(t, "openai_tool_call.json")))})

	resp, err := p.Complete(background, Request{Model: "gpt-5.5"})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "stop", resp.StopReason, StopToolUse)
	wantEqual(t, "tool calls", resp.ToolCalls, []ToolCall{
		{ID: "call_a", Name: "set_card_title", Arguments: map[string]any{"card_id": "c1", "title": `Ship "2.0"`}},
		// No arguments at all is legitimate: an empty map.
		{ID: "call_b", Name: "list_card_types", Arguments: map[string]any{}},
	})
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 820, CompletionTokens: 37, TotalTokens: 857, CacheReadTokens: 512})
}

func TestOpenAIRefusesToolArgumentsItCannotParse(t *testing.T) {
	p := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, ok(fixture(t, "openai_tool_call_bad_arguments.json")))})

	resp, err := p.Complete(background, Request{Model: "gpt-5.5"})
	if resp != nil {
		t.Errorf("a response came back with half a tool call: %+v", resp)
	}
	failed := wantFailure(t, err, ErrMalformed)
	if !strings.Contains(failed.Message, "set_card_title") {
		t.Errorf("the failure doesn't name the tool: %v", err)
	}
}

func TestOpenAIFinishReasons(t *testing.T) {
	for reason, want := range map[string]StopReason{
		"stop": StopEnd, "": StopEnd, "tool_calls": StopToolUse, "function_call": StopToolUse,
		"length": StopMaxTokens, "content_filter": StopRefusal,
	} {
		wantEqual(t, "stop for "+reason, finishReason(reason), want)
	}
	// A server that says "stop" though it stopped to call tools.
	wantEqual(t, "stop with calls", finished("stop", []ToolCall{{Name: "x"}}), StopToolUse)
	wantEqual(t, "cut off with calls", finished("length", []ToolCall{{Name: "x"}}), StopMaxTokens)
}

func TestOpenAIErrorMapping(t *testing.T) {
	cases := []struct {
		name    string
		reply   reply
		kind    ErrorKind
		wait    time.Duration
		message string
	}{
		{"a refused key", failure(401, `{"error":{"message":"Incorrect API key provided","type":"invalid_request_error","code":"invalid_api_key"}}`), ErrAuth, 0, "Incorrect API key provided"},
		{"an unknown model", failure(404, `{"error":{"message":"The model nope does not exist","type":"invalid_request_error"}}`), ErrNotFound, 0, "The model nope does not exist"},
		{"a bad request", failure(400, `{"error":{"message":"Unsupported parameter: max_tokens"}}`), ErrBadRequest, 0, "Unsupported parameter: max_tokens"},
		{"a rate limit", failure(429, `{"error":{"message":"Rate limit reached","type":"rate_limit_error"}}`, "Retry-After", "7"), ErrRateLimit, 7 * time.Second, "Rate limit reached"},
		{"a server failure", failure(500, `{"error":{"message":"The server had an error"}}`), ErrServer, 0, "The server had an error"},
		{"unavailable", failure(503, `upstream connect error`), ErrOverloaded, 0, "upstream connect error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, c.reply)})
			_, err := p.Complete(background, Request{Model: "m"})
			failed := wantFailure(t, err, c.kind)
			wantEqual(t, "status", failed.Status, c.reply.status)
			wantEqual(t, "retry after", failed.RetryAfter, c.wait)
			wantEqual(t, "message", failed.Message, c.message)
		})
	}
}

func TestOpenAIAnswersThatMakeNoSense(t *testing.T) {
	for name, body := range map[string]string{
		"no choices": `{"id":"x","model":"m","choices":[]}`,
		"not JSON":   `<html>welcome</html>`,
	} {
		t.Run(name, func(t *testing.T) {
			p := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, ok(body))})
			_, err := p.Complete(background, Request{Model: "m"})
			wantFailure(t, err, ErrMalformed)
		})
	}
}

func TestAProviderThatCannotBeReached(t *testing.T) {
	refused := errors.New("dial tcp 127.0.0.1:1234: connection refused")
	p := mustProvider(t, OpenAICompatible, "", "http://localhost:1234/v1", Options{HTTP: provider(t, reply{err: refused})})
	_, err := p.Complete(background, Request{Model: "m"})
	failed := wantFailure(t, err, ErrNetwork)
	if !errors.Is(err, refused) || !failed.Retryable() {
		t.Errorf("err = %v; it should wrap the cause and be worth retrying", err)
	}

	// A call the user stopped is not worth retrying.
	stopped := mustProvider(t, OpenAI, "k", "", Options{HTTP: provider(t, reply{err: context.Canceled})})
	_, err = stopped.Complete(background, Request{Model: "m"})
	if !errors.Is(err, context.Canceled) || AsError(err).Retryable() {
		t.Errorf("err = %v; a stopped call should say so and not be retried", err)
	}
}

func TestParseToolArguments(t *testing.T) {
	for _, absent := range []string{"", "  ", "null", "{}"} {
		args, err := parseToolArguments(absent)
		if err != nil || args == nil || len(args) != 0 {
			t.Errorf("parseToolArguments(%q) = %v, %v; want an empty map", absent, args, err)
		}
	}
	if _, err := parseToolArguments(`{"title": "Shi`); err == nil {
		t.Error("half an object parsed")
	}
	if _, err := parseToolArguments(`["a"]`); err == nil {
		t.Error("a list parsed as arguments")
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	for value, want := range map[string]time.Duration{
		"":                              0,
		"120":                           2 * time.Minute,
		" 5 ":                           5 * time.Second,
		"-3":                            0,
		"soon":                          0,
		"Sat, 05 Dec 2026 10:01:30 GMT": 90 * time.Second,
		"Sat, 05 Dec 2026 09:00:00 GMT": 0, // already past
	} {
		wantEqual(t, "retry after "+value, parseRetryAfter(value, now), want)
	}
}

func TestTruncateKeepsWholeRunes(t *testing.T) {
	wantEqual(t, "short", truncate("abc", 5), "abc")
	wantEqual(t, "long", truncate("abcdefgh", 5), "abcde...")
	// The cut would fall inside the two bytes of the second "é".
	wantEqual(t, "runes", truncate("éé", 3), "é...")
}
