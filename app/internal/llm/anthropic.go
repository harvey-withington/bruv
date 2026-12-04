package llm

import (
	"context"
	"net/http"
	"strings"
)

// anthropicVersion is the Messages API version every request names.
const anthropicVersion = "2023-06-01"

type anthropicProvider struct {
	transport
	cacheControl anthropicCacheControl
}

func newAnthropic(apiKey, baseURL string, opts Options) *anthropicProvider {
	// Five minutes is the API's own default, so only the hour is sent.
	cache := anthropicCacheControl{Type: "ephemeral"}
	if opts.PromptCacheTTL == PromptCacheLong {
		cache.TTL = string(PromptCacheLong)
	}
	return &anthropicProvider{transport: anthropicTransport(apiKey, baseURL, opts), cacheControl: cache}
}

func anthropicTransport(apiKey, baseURL string, opts Options) transport {
	if baseURL == "" {
		baseURL = defaultBaseURL(Anthropic)
	}
	return transport{
		kind:    Anthropic,
		baseURL: baseURL,
		headers: map[string]string{"x-api-key": apiKey, "anthropic-version": anthropicVersion},
		http:    opts.doer(),
	}
}

func (p *anthropicProvider) Kind() ProviderKind { return Anthropic }

type anthropicCacheControl struct {
	Type string `json:"type"`
	TTL  string `json:"ttl,omitempty"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	Messages  []anthropicTurn    `json:"messages"`
	MaxTokens int                `json:"max_tokens"`
	Stream    bool               `json:"stream"`
	System    string             `json:"system,omitempty"`
	Tools     []anthropicToolDef `json:"tools,omitempty"`
	// CacheControl at the top level is automatic prompt caching: the
	// breakpoint sits on the last block, so each call reads the tools,
	// system prompt and history the call before it cached, and caches
	// the new tail. A chat resends everything every call; without this
	// the whole conversation is billed in full each time.
	CacheControl anthropicCacheControl `json:"cache_control"`
}

// anthropicTurn is one message: Content is a string, or content blocks.
type anthropicTurn struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type anthropicToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// The content blocks sent. A tool_use always carries its input, even an
// empty one: the API refuses the block without it.
type anthropicTextBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicToolUseBlock struct {
	Type  string         `json:"type"`
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

type anthropicToolResultBlock struct {
	Type      string `json:"type"`
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
}

// anthropicBlock is a content block received.
type anthropicBlock struct {
	Type  string         `json:"type"`
	Text  string         `json:"text"`
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

// anthropicUsage is the usage of an answer or a stream event. Its
// input_tokens counts only the part of the prompt that wasn't cached.
type anthropicUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// promptTokens is the whole prompt: uncached, written to the cache and
// read from it.
func (u anthropicUsage) promptTokens() int {
	return u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

// anthropicMessage is a whole answer, however it arrived.
type anthropicMessage struct {
	Content    []anthropicBlock `json:"content"`
	Model      string           `json:"model"`
	StopReason string           `json:"stop_reason"`
	Usage      anthropicUsage   `json:"usage"`
}

func (p *anthropicProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	// Always a stream: a long thinking turn can run for minutes, which an
	// idle connection may not survive, and closing a stream stops the
	// generation (and the bill) when the user presses Stop.
	body := anthropicRequest{
		Model:        req.Model,
		Messages:     anthropicTurns(req.Messages),
		MaxTokens:    req.maxTokens(),
		Stream:       true,
		System:       req.System,
		CacheControl: p.cacheControl,
	}
	for _, tool := range req.Tools {
		schema := tool.Parameters
		if schema == nil {
			schema = map[string]any{"type": "object"}
		}
		body.Tools = append(body.Tools, anthropicToolDef{Name: tool.Name, Description: tool.Description, InputSchema: schema})
	}

	resp, err := p.send(ctx, http.MethodPost, "/v1/messages", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// A proxy may ignore "stream" and answer with one JSON body; both
	// shapes end as the same message.
	message := &anthropicMessage{}
	streamed := strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream")
	if streamed {
		message, err = readAnthropicStream(resp.Body, req.OnDelta)
	} else {
		err = p.decode(resp.Body, message)
	}
	if err != nil {
		return nil, err
	}

	out := &Response{Model: message.Model, StopReason: anthropicStopReason(message.StopReason)}
	if u := message.Usage; u.promptTokens() > 0 || u.OutputTokens > 0 {
		out.Usage = &Usage{
			PromptTokens:     u.promptTokens(),
			CompletionTokens: u.OutputTokens,
			TotalTokens:      u.promptTokens() + u.OutputTokens,
			CacheReadTokens:  u.CacheReadInputTokens,
			CacheWriteTokens: u.CacheCreationInputTokens,
		}
	}
	// Thinking blocks are dropped: reasoning never reaches the answer.
	var text strings.Builder
	for _, block := range message.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "tool_use":
			input := block.Input
			if input == nil {
				input = map[string]any{}
			}
			out.ToolCalls = append(out.ToolCalls, ToolCall{ID: block.ID, Name: block.Name, Arguments: input})
		}
	}
	out.Content = text.String()
	if !streamed {
		whole(req, out)
	}
	return out, nil
}

// anthropicTurns shapes a conversation for the Messages API: a tool's
// answer is a tool_result block in a user message, and the answers to
// one assistant message's calls share a single user message (the API
// reads split answers as a model that shouldn't call tools in parallel).
func anthropicTurns(messages []Message) []anthropicTurn {
	turns := make([]anthropicTurn, 0, len(messages))
	answering := false // the last turn is a user message of tool results
	for _, m := range messages {
		switch {
		case m.Role == RoleTool:
			result := anthropicToolResultBlock{Type: "tool_result", ToolUseID: m.ToolCallID, Content: m.Content}
			if answering {
				last := &turns[len(turns)-1]
				last.Content = append(last.Content.([]any), result)
				continue
			}
			turns = append(turns, anthropicTurn{Role: RoleUser, Content: []any{result}})
			answering = true
			continue
		case len(m.ToolCalls) > 0:
			blocks := []any{}
			if m.Content != "" {
				blocks = append(blocks, anthropicTextBlock{Type: "text", Text: m.Content})
			}
			for _, call := range m.ToolCalls {
				input := call.Arguments
				if input == nil {
					input = map[string]any{}
				}
				blocks = append(blocks, anthropicToolUseBlock{Type: "tool_use", ID: call.ID, Name: call.Name, Input: input})
			}
			turns = append(turns, anthropicTurn{Role: RoleAssistant, Content: blocks})
		default:
			turns = append(turns, anthropicTurn{Role: m.Role, Content: m.Content})
		}
		answering = false
	}
	return turns
}

// anthropicStopReason maps the Messages API's stop_reason. Running out
// of context window is the same "ran out of room" as the output cap;
// anything unrecognised (pause_turn needs server tools, which BRUV
// doesn't send) counts as finished.
func anthropicStopReason(reason string) StopReason {
	switch reason {
	case "tool_use":
		return StopToolUse
	case "max_tokens", "model_context_window_exceeded":
		return StopMaxTokens
	case "refusal":
		return StopRefusal
	}
	return StopEnd
}
