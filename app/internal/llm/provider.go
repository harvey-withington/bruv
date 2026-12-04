// Package llm is BRUV's model layer, independent of what uses it: the
// providers a model is reached through, the accounts, models and routers
// a person has set up, which model serves a turn and why, and what a
// turn cost. Chat and agents sit on top of it; nothing here knows them.
package llm

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// ProviderKind names a kind of provider: which API an account speaks.
type ProviderKind string

const (
	Anthropic ProviderKind = "anthropic"
	OpenAI    ProviderKind = "openai"
	Ollama    ProviderKind = "ollama"
	// OpenAICompatible is an OpenAI-shaped endpoint that isn't OpenAI
	// (OpenRouter, LM Studio, llama.cpp, vLLM, Groq): the same adapter,
	// but the address is required and the key optional.
	OpenAICompatible ProviderKind = "openai_compatible"
)

// Doer sends an HTTP request. Every call to a provider goes through one,
// so a test answers for the provider and nothing touches the network.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Message roles. The system prompt is not a message: see Request.System.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// Message is one message of a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// ToolCalls are the calls an assistant message made.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolCallID names the call a tool message answers.
	ToolCallID string `json:"tool_call_id,omitempty"`
}

// ToolDef describes a tool the model may call.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"` // a JSON Schema object
}

// ToolCall is one call the model made. Arguments is never nil.
type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// DefaultMaxTokens is the output cap of a request that sets none. A
// thinking model spends part of the cap before it writes a word, so a
// small one can come back empty.
const DefaultMaxTokens = 16000

// Request is one completion to ask a provider for.
type Request struct {
	System    string
	Messages  []Message
	Model     string
	MaxTokens int // 0 = DefaultMaxTokens
	Tools     []ToolDef
	// OnDelta, when set, is called as the reply arrives. A provider that
	// streams calls it for each piece; one that doesn't calls it once,
	// with the whole text, so a caller is written one way for both.
	OnDelta func(Delta)
}

// Delta is a piece of a reply in progress.
type Delta struct {
	// Text is the visible text this piece adds; empty while the model
	// writes a tool call.
	Text string
	// OutputTokens estimates the output so far: visible text and tool
	// input. Hidden thinking is only counted in the final Usage.
	OutputTokens int
}

func (r Request) maxTokens() int {
	if r.MaxTokens > 0 {
		return r.MaxTokens
	}
	return DefaultMaxTokens
}

// StopReason is why a reply ended, the same for every provider.
type StopReason string

const (
	StopEnd       StopReason = "end"        // finished on its own
	StopToolUse   StopReason = "tool_use"   // wants tool results
	StopMaxTokens StopReason = "max_tokens" // ran out of room; the text may be cut off
	StopRefusal   StopReason = "refusal"    // the provider declined
)

// Usage is what one call consumed. PromptTokens is the whole prompt,
// cached or not; the cache fields say how much of it was read from or
// written to the provider's prompt cache.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int `json:"cache_write_tokens,omitempty"`
}

// Add is the sum of two usages: a turn of several calls.
func (u Usage) Add(o Usage) Usage {
	return Usage{
		PromptTokens:     u.PromptTokens + o.PromptTokens,
		CompletionTokens: u.CompletionTokens + o.CompletionTokens,
		TotalTokens:      u.TotalTokens + o.TotalTokens,
		CacheReadTokens:  u.CacheReadTokens + o.CacheReadTokens,
		CacheWriteTokens: u.CacheWriteTokens + o.CacheWriteTokens,
	}
}

// Response is a finished reply.
type Response struct {
	Content string
	// Model is the model as the provider names it in its answer.
	Model string
	// ToolCalls are the calls that arrived whole. After StopMaxTokens a
	// call cut off part-way is not among them.
	ToolCalls  []ToolCall
	Usage      *Usage // nil when the provider didn't say
	StopReason StopReason
}

// Provider completes requests against one account.
type Provider interface {
	Kind() ProviderKind
	Complete(ctx context.Context, req Request) (*Response, error)
}

// Options are what a provider needs beyond its account.
type Options struct {
	// HTTP sends the requests; nil is http.DefaultClient.
	HTTP Doer
	// PromptCacheTTL is how long a caching provider keeps a prompt after
	// its last use; empty is the provider's own default.
	PromptCacheTTL PromptCacheTTL
}

func (o Options) doer() Doer {
	if o.HTTP != nil {
		return o.HTTP
	}
	return http.DefaultClient
}

// NewProvider is the provider for an account of the given kind.
func NewProvider(kind ProviderKind, apiKey, baseURL string, opts Options) (Provider, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	switch kind {
	case Anthropic:
		return newAnthropic(apiKey, baseURL, opts), nil
	case OpenAI:
		return newOpenAI(kind, apiKey, baseURL, opts), nil
	case OpenAICompatible:
		if baseURL == "" {
			return nil, fmt.Errorf("an OpenAI-compatible provider needs an address")
		}
		return newOpenAI(kind, apiKey, baseURL, opts), nil
	case Ollama:
		return newOllama(baseURL, opts), nil
	}
	return nil, fmt.Errorf("unknown provider %q", kind)
}
