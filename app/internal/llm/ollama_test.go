package llm

import (
	"testing"
)

func TestOllamaShapesTheRequest(t *testing.T) {
	api := provider(t, ok(fixture(t, "ollama_text.json")))
	p := mustProvider(t, Ollama, "ignored", "", Options{HTTP: api})

	if _, err := p.Complete(background, toolConversation); err != nil {
		t.Fatal(err)
	}
	got := api.only()
	wantEqual(t, "method", got.method, "POST")
	wantEqual(t, "url", got.url, "http://localhost:11434/api/chat")
	if _, signed := got.header["Authorization"]; signed {
		t.Error("Ollama takes no key, but the request carries one")
	}
	// Tool arguments are an object here, where OpenAI takes a string,
	// and the link between a call and its answer is carried both ways.
	wantJSON(t, "body", got.body, `{
		"model": "the-model",
		"stream": false,
		"tools": [{"type": "function", "function": {
			"name": "set_card_title",
			"description": "Rename a card.",
			"parameters": {"type": "object", "properties": {"title": {"type": "string"}}}
		}}],
		"messages": [
			{"role": "system", "content": "You keep a board."},
			{"role": "user", "content": "Retitle the card."},
			{"role": "assistant", "content": "On it.", "tool_calls": [
				{"id": "call_1", "type": "function", "function": {"name": "set_card_title", "arguments": {"title": "New"}}},
				{"id": "call_2", "type": "function", "function": {"name": "list_card_types", "arguments": {}}}
			]},
			{"role": "tool", "content": "done", "tool_call_id": "call_1"},
			{"role": "tool", "content": "note, task", "tool_call_id": "call_2"},
			{"role": "user", "content": "Thanks."}
		]
	}`)
}

func TestOllamaReadsText(t *testing.T) {
	p := mustProvider(t, Ollama, "", "http://box:11434/", Options{HTTP: provider(t, ok(fixture(t, "ollama_text.json")))})

	var deltas []Delta
	resp, err := p.Complete(background, Request{Model: "llama3.1", OnDelta: func(d Delta) { deltas = append(deltas, d) }})
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "content", resp.Content, "Hello, board keeper.")
	wantEqual(t, "model", resp.Model, "llama3.1")
	wantEqual(t, "stop", resp.StopReason, StopEnd)
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 26, CompletionTokens: 7, TotalTokens: 33})
	wantEqual(t, "deltas", deltas, []Delta{{Text: "Hello, board keeper.", OutputTokens: 7}})
}

func TestOllamaReadsToolCalls(t *testing.T) {
	p := mustProvider(t, Ollama, "", "", Options{HTTP: provider(t, ok(fixture(t, "ollama_tool_call.json")))})

	resp, err := p.Complete(background, Request{Model: "llama3.1"})
	if err != nil {
		t.Fatal(err)
	}
	// Ollama gives its calls no ids and says "stop" when it stopped to
	// call tools: both are put right.
	wantEqual(t, "tool calls", resp.ToolCalls, []ToolCall{
		{ID: "ollama-0", Name: "set_card_title", Arguments: map[string]any{"card_id": "c1", "title": "Ship 2.0"}},
		{ID: "ollama-1", Name: "list_card_types", Arguments: map[string]any{}},
	})
	wantEqual(t, "stop", resp.StopReason, StopToolUse)
	wantEqual(t, "usage", *resp.Usage, Usage{PromptTokens: 410, CompletionTokens: 28, TotalTokens: 438})
}

func TestOllamaErrorMapping(t *testing.T) {
	cases := []struct {
		name    string
		reply   reply
		kind    ErrorKind
		message string
	}{
		{"a model that isn't pulled", failure(404, `{"error":"model 'nope' not found"}`), ErrNotFound, "model 'nope' not found"},
		{"a model that can't call tools", failure(400, `{"error":"registry.ollama.ai/library/llama3:latest does not support tools"}`), ErrBadRequest, "registry.ollama.ai/library/llama3:latest does not support tools"},
		{"a server failure", failure(500, `{"error":"llama runner process has terminated"}`), ErrServer, "llama runner process has terminated"},
		{"a rate limit from a proxy", failure(429, `Too Many Requests`), ErrRateLimit, "Too Many Requests"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustProvider(t, Ollama, "", "", Options{HTTP: provider(t, c.reply)})
			_, err := p.Complete(background, Request{Model: "m"})
			failed := wantFailure(t, err, c.kind)
			wantEqual(t, "message", failed.Message, c.message)
			wantEqual(t, "provider", failed.Provider, Ollama)
		})
	}
}

func TestAnUnknownProviderIsRefused(t *testing.T) {
	if _, err := NewProvider("gemini", "k", "", Options{}); err == nil {
		t.Error("a provider BRUV doesn't know was built")
	}
}
