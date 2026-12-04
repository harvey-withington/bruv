package llm

import (
	"strings"
	"testing"
	"time"
)

func TestAnthropicShapesTheRequest(t *testing.T) {
	api := provider(t, stream(fixture(t, "anthropic_text.sse")))
	p := mustProvider(t, Anthropic, "sk-ant-key", "", Options{HTTP: api})

	if _, err := p.Complete(background, toolConversation); err != nil {
		t.Fatal(err)
	}
	got := api.only()
	wantEqual(t, "method", got.method, "POST")
	wantEqual(t, "url", got.url, "https://api.anthropic.com/v1/messages")
	wantEqual(t, "x-api-key", got.header.Get("x-api-key"), "sk-ant-key")
	wantEqual(t, "anthropic-version", got.header.Get("anthropic-version"), "2023-06-01")
	wantEqual(t, "content type", got.header.Get("Content-Type"), "application/json")
	wantJSON(t, "body", got.body, `{
		"model": "the-model",
		"max_tokens": 16000,
		"stream": true,
		"system": "You keep a board.",
		"cache_control": {"type": "ephemeral"},
		"tools": [{
			"name": "set_card_title",
			"description": "Rename a card.",
			"input_schema": {"type": "object", "properties": {"title": {"type": "string"}}}
		}],
		"messages": [
			{"role": "user", "content": "Retitle the card."},
			{"role": "assistant", "content": [
				{"type": "text", "text": "On it."},
				{"type": "tool_use", "id": "call_1", "name": "set_card_title", "input": {"title": "New"}},
				{"type": "tool_use", "id": "call_2", "name": "list_card_types", "input": {}}
			]},
			{"role": "user", "content": [
				{"type": "tool_result", "tool_use_id": "call_1", "content": "done"},
				{"type": "tool_result", "tool_use_id": "call_2", "content": "note, task"}
			]},
			{"role": "user", "content": "Thanks."}
		]
	}`)
}

func TestAnthropicSendsTheLongCacheTimeAndItsOwnCap(t *testing.T) {
	api := provider(t, stream(fixture(t, "anthropic_text.sse")))
	p := mustProvider(t, Anthropic, "k", "https://proxy.example/anthropic/", Options{HTTP: api, PromptCacheTTL: PromptCacheLong})

	_, err := p.Complete(background, Request{Model: "m", MaxTokens: 512, Messages: []Message{{Role: RoleUser, Content: "Hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	got := api.only()
	wantEqual(t, "url", got.url, "https://proxy.example/anthropic/v1/messages")
	wantJSON(t, "body", got.body, `{
		"model": "m", "max_tokens": 512, "stream": true,
		"cache_control": {"type": "ephemeral", "ttl": "1h"},
		"messages": [{"role": "user", "content": "Hi"}]
	}`)
}

func TestAnthropicReadsAStreamOfText(t *testing.T) {
	api := provider(t, stream(fixture(t, "anthropic_text.sse")))
	p := mustProvider(t, Anthropic, "k", "", Options{HTTP: api})

	var deltas []Delta
	req := Request{Model: "claude-opus-5", Messages: []Message{{Role: RoleUser, Content: "Hi"}}, OnDelta: func(d Delta) { deltas = append(deltas, d) }}
	resp, err := p.Complete(background, req)
	if err != nil {
		t.Fatal(err)
	}
	// The thinking block is hidden: neither in the text nor in a delta.
	wantEqual(t, "content", resp.Content, "Hello, board keeper.")
	wantEqual(t, "model", resp.Model, "claude-opus-5")
	wantEqual(t, "stop", resp.StopReason, StopEnd)
	wantEqual(t, "tool calls", len(resp.ToolCalls), 0)
	// The prompt is everything sent, cached or not; the output count is
	// the last one the stream gave.
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 2312, CompletionTokens: 42, TotalTokens: 2354, CacheReadTokens: 2000, CacheWriteTokens: 300})
	wantEqual(t, "deltas", deltas, []Delta{{Text: "Hello, ", OutputTokens: 1}, {Text: "board keeper.", OutputTokens: 5}})
}

func TestAnthropicAssemblesToolCallsFromAStream(t *testing.T) {
	api := provider(t, stream(fixture(t, "anthropic_tool_use.sse")))
	p := mustProvider(t, Anthropic, "k", "", Options{HTTP: api})

	var text strings.Builder
	last := 0
	resp, err := p.Complete(background, Request{Model: "m", OnDelta: func(d Delta) {
		text.WriteString(d.Text)
		last = d.OutputTokens
	}})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "content", resp.Content, "I'll retitle it.")
	wantEqual(t, "stop", resp.StopReason, StopToolUse)
	wantEqual(t, "tool calls", resp.ToolCalls, []ToolCall{
		{ID: "toolu_01", Name: "set_card_title", Arguments: map[string]any{"card_id": "c1", "title": `Ship "2.0"`}},
		// A call with no input still has arguments: an empty map.
		{ID: "toolu_02", Name: "list_card_types", Arguments: map[string]any{}},
	})
	wantEqual(t, "streamed text", text.String(), "I'll retitle it.")
	if last < 10 {
		t.Errorf("the last estimate was %d tokens: tool input should count", last)
	}
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 900, CompletionTokens: 61, TotalTokens: 961})
}

func TestAnthropicDropsAToolCallCutOffByTheCap(t *testing.T) {
	api := provider(t, stream(fixture(t, "anthropic_cut_off.sse")))
	p := mustProvider(t, Anthropic, "k", "", Options{HTTP: api})

	resp, err := p.Complete(background, Request{Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "stop", resp.StopReason, StopMaxTokens)
	wantEqual(t, "content", resp.Content, "Setting the description")
	if len(resp.ToolCalls) != 0 {
		t.Errorf("a call with half its arguments was kept: %+v", resp.ToolCalls)
	}
}

func TestAnthropicRefusesHalfAToolCallThatWasNotCutOff(t *testing.T) {
	// The same stream, but claiming it finished normally.
	body := strings.Replace(fixture(t, "anthropic_cut_off.sse"), `"stop_reason":"max_tokens"`, `"stop_reason":"tool_use"`, 1)
	p := mustProvider(t, Anthropic, "k", "", Options{HTTP: provider(t, stream(body))})

	_, err := p.Complete(background, Request{Model: "m"})
	failed := wantFailure(t, err, ErrMalformed)
	if !strings.Contains(failed.Message, "set_card_description") {
		t.Errorf("the failure doesn't name the tool: %v", err)
	}
}

func TestAnthropicStreamFailures(t *testing.T) {
	start := `data: {"type":"message_start","message":{"model":"m","usage":{"input_tokens":1}}}` + "\n\n"
	cases := []struct {
		name string
		body string
		kind ErrorKind
	}{
		{"overloaded part-way", start + `data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}` + "\n\n", ErrOverloaded},
		{"rate limited part-way", start + `data: {"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}` + "\n\n", ErrRateLimit},
		{"an API error part-way", start + `data: {"type":"error","error":{"type":"api_error","message":"boom"}}` + "\n\n", ErrServer},
		{"ends before message_stop", start, ErrNetwork},
		{"an event that isn't JSON", start + "data: {not json\n\n", ErrMalformed},
		{"a delta for a block that never started", start + `data: {"type":"content_block_delta","index":3,"delta":{"type":"text_delta","text":"x"}}` + "\n\n", ErrMalformed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustProvider(t, Anthropic, "k", "", Options{HTTP: provider(t, stream(c.body))})
			_, err := p.Complete(background, Request{Model: "m"})
			wantFailure(t, err, c.kind)
		})
	}
}

func TestAnthropicReadsAPlainJSONAnswer(t *testing.T) {
	// A proxy that ignores "stream" answers with one body.
	api := provider(t, ok(fixture(t, "anthropic_text.json")))
	p := mustProvider(t, Anthropic, "k", "", Options{HTTP: api})

	var deltas []Delta
	resp, err := p.Complete(background, Request{Model: "m", OnDelta: func(d Delta) { deltas = append(deltas, d) }})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "content", resp.Content, "Hello from a proxy.")
	wantEqual(t, "stop", resp.StopReason, StopToolUse)
	wantEqual(t, "tool calls", resp.ToolCalls, []ToolCall{{ID: "toolu_09", Name: "list_card_types", Arguments: map[string]any{}}})
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 20, CompletionTokens: 9, TotalTokens: 29})
	// Not streamed, so the listener hears the whole text once.
	wantEqual(t, "deltas", deltas, []Delta{{Text: "Hello from a proxy.", OutputTokens: 9}})
}

func TestAnthropicStopReasons(t *testing.T) {
	for reason, want := range map[string]StopReason{
		"end_turn": StopEnd, "stop_sequence": StopEnd, "pause_turn": StopEnd, "": StopEnd,
		"tool_use": StopToolUse, "max_tokens": StopMaxTokens, "model_context_window_exceeded": StopMaxTokens,
		"refusal": StopRefusal,
	} {
		wantEqual(t, "stop for "+reason, anthropicStopReason(reason), want)
	}
}

func TestAnthropicErrorMapping(t *testing.T) {
	cases := []struct {
		name    string
		reply   reply
		kind    ErrorKind
		wait    time.Duration
		message string
	}{
		{"a refused key", failure(401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`), ErrAuth, 0, "invalid x-api-key"},
		{"no permission", failure(403, `{"type":"error","error":{"type":"permission_error","message":"not allowed"}}`), ErrAuth, 0, "not allowed"},
		{"an unknown model", failure(404, `{"type":"error","error":{"type":"not_found_error","message":"model: nope"}}`), ErrNotFound, 0, "model: nope"},
		{"a bad request", failure(400, `{"type":"error","error":{"type":"invalid_request_error","message":"max_tokens too large"}}`), ErrBadRequest, 0, "max_tokens too large"},
		{"a rate limit", failure(429, `{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`, "Retry-After", "120"), ErrRateLimit, 2 * time.Minute, "slow down"},
		{"overloaded", failure(529, `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`), ErrOverloaded, 0, "Overloaded"},
		{"a server failure that isn't JSON", failure(502, "<html>Bad Gateway</html>"), ErrServer, 0, "<html>Bad Gateway</html>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustProvider(t, Anthropic, "k", "", Options{HTTP: provider(t, c.reply)})
			_, err := p.Complete(background, Request{Model: "m"})
			failed := wantFailure(t, err, c.kind)
			wantEqual(t, "status", failed.Status, c.reply.status)
			wantEqual(t, "retry after", failed.RetryAfter, c.wait)
			wantEqual(t, "message", failed.Message, c.message)
			wantEqual(t, "provider", failed.Provider, Anthropic)
		})
	}
}
