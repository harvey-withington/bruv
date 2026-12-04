package llm

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// ollamaTimeout bounds one call: a local model that hangs must not hold
// a turn for ever.
const ollamaTimeout = 180 * time.Second

type ollamaProvider struct {
	transport
}

func newOllama(baseURL string, opts Options) *ollamaProvider {
	return &ollamaProvider{transport: ollamaTransport(baseURL, opts)}
}

func ollamaTransport(baseURL string, opts Options) transport {
	if baseURL == "" {
		baseURL = defaultBaseURL(Ollama)
	}
	return transport{kind: Ollama, baseURL: baseURL, http: opts.doer()}
}

func (p *ollamaProvider) Kind() ProviderKind { return Ollama }

type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Tools    []functionTool  `json:"tools,omitempty"`
}

type ollamaMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	ToolCalls  []ollamaToolCall `json:"tool_calls,omitempty"`
}

type ollamaToolCall struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name string `json:"name"`
		// Arguments is an object here, where OpenAI sends a string.
		Arguments map[string]any `json:"arguments"`
	} `json:"function"`
}

type ollamaResponse struct {
	Message struct {
		Content   string           `json:"content"`
		ToolCalls []ollamaToolCall `json:"tool_calls"`
	} `json:"message"`
	Model           string `json:"model"`
	DoneReason      string `json:"done_reason"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
}

func (p *ollamaProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, ollamaTimeout)
	defer cancel()

	body := ollamaRequest{Model: req.Model, Messages: ollamaMessages(req), Tools: functionTools(req.Tools)}
	var result ollamaResponse
	if err := p.sendJSON(ctx, http.MethodPost, "/api/chat", body, &result); err != nil {
		return nil, err
	}

	out := &Response{
		Content: result.Message.Content,
		Model:   result.Model,
	}
	if result.PromptEvalCount > 0 || result.EvalCount > 0 {
		out.Usage = &Usage{
			PromptTokens:     result.PromptEvalCount,
			CompletionTokens: result.EvalCount,
			TotalTokens:      result.PromptEvalCount + result.EvalCount,
		}
	}
	for i, call := range result.Message.ToolCalls {
		args := call.Function.Arguments
		if args == nil {
			args = map[string]any{}
		}
		// Ollama gives its calls no ids; the tool's answer needs one.
		out.ToolCalls = append(out.ToolCalls, ToolCall{ID: fmt.Sprintf("ollama-%d", i), Name: call.Function.Name, Arguments: args})
	}
	out.StopReason = finished(result.DoneReason, out.ToolCalls)
	whole(req, out)
	return out, nil
}

func ollamaMessages(req Request) []ollamaMessage {
	out := make([]ollamaMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		out = append(out, ollamaMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		message := ollamaMessage{Role: m.Role, Content: m.Content}
		// The link between a call and its answer is carried both ways.
		// Without it the model sees an answer to nothing and commonly
		// makes the same call again until the turn runs out.
		if m.Role == RoleTool {
			message.ToolCallID = m.ToolCallID
		}
		for _, call := range m.ToolCalls {
			args := call.Arguments
			if args == nil {
				args = map[string]any{}
			}
			sent := ollamaToolCall{ID: call.ID, Type: "function"}
			sent.Function.Name = call.Name
			sent.Function.Arguments = args
			message.ToolCalls = append(message.ToolCalls, sent)
		}
		out = append(out, message)
	}
	return out
}
