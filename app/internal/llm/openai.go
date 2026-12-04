package llm

import (
	"context"
	"encoding/json"
	"net/http"
)

// openAIProvider speaks the chat-completions API: OpenAI's own, and
// every endpoint shaped like it.
type openAIProvider struct {
	transport
}

func newOpenAI(kind ProviderKind, apiKey, baseURL string, opts Options) *openAIProvider {
	return &openAIProvider{transport: openAITransport(kind, apiKey, baseURL, opts)}
}

func openAITransport(kind ProviderKind, apiKey, baseURL string, opts Options) transport {
	if baseURL == "" {
		baseURL = defaultBaseURL(OpenAI)
	}
	headers := map[string]string{}
	if apiKey != "" {
		headers["Authorization"] = "Bearer " + apiKey
	}
	return transport{kind: kind, baseURL: baseURL, headers: headers, http: opts.doer()}
}

func (p *openAIProvider) Kind() ProviderKind { return p.kind }

type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
	// max_completion_tokens is the current name for the output cap. The
	// gpt-5 family and the reasoning models refuse the older max_tokens,
	// while older chat models and the compatible local servers take the
	// new name.
	MaxCompletionTokens int            `json:"max_completion_tokens"`
	Tools               []functionTool `json:"tools,omitempty"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name string `json:"name"`
		// Arguments is a JSON object encoded as a string.
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content   string           `json:"content"`
			ToolCalls []openAIToolCall `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		TotalTokens         int `json:"total_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
}

func (p *openAIProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	body := openAIRequest{
		Model:               req.Model,
		Messages:            openAIMessages(req),
		MaxCompletionTokens: req.maxTokens(),
		Tools:               functionTools(req.Tools),
	}
	var result openAIResponse
	if err := p.sendJSON(ctx, http.MethodPost, "/chat/completions", body, &result); err != nil {
		return nil, err
	}
	if len(result.Choices) == 0 {
		return nil, malformed(p.kind, "the answer has no choices")
	}

	choice := result.Choices[0]
	out := &Response{Content: choice.Message.Content, Model: result.Model}
	if u := result.Usage; u.TotalTokens > 0 {
		out.Usage = &Usage{
			PromptTokens:     u.PromptTokens,
			CompletionTokens: u.CompletionTokens,
			TotalTokens:      u.TotalTokens,
			CacheReadTokens:  u.PromptTokensDetails.CachedTokens,
		}
	}
	for _, call := range choice.Message.ToolCalls {
		args, err := parseToolArguments(call.Function.Arguments)
		if err != nil {
			// Never guessed at: a reply cut off inside the arguments
			// would otherwise run the tool with nothing.
			return nil, &Error{Provider: p.kind, Kind: ErrMalformed, Message: "the arguments of the tool call " + call.Function.Name + " aren't JSON", Err: err}
		}
		out.ToolCalls = append(out.ToolCalls, ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: args})
	}
	out.StopReason = finished(choice.FinishReason, out.ToolCalls)
	whole(req, out)
	return out, nil
}

func openAIMessages(req Request) []openAIMessage {
	out := make([]openAIMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		out = append(out, openAIMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		message := openAIMessage{Role: m.Role, Content: m.Content}
		if m.Role == RoleTool {
			message.ToolCallID = m.ToolCallID
		}
		for _, call := range m.ToolCalls {
			args := call.Arguments
			if args == nil {
				args = map[string]any{}
			}
			encoded, err := json.Marshal(args)
			if err != nil {
				encoded = []byte("{}")
			}
			sent := openAIToolCall{ID: call.ID, Type: "function"}
			sent.Function.Name = call.Name
			sent.Function.Arguments = string(encoded)
			message.ToolCalls = append(message.ToolCalls, sent)
		}
		out = append(out, message)
	}
	return out
}
