package chat

import (
	"context"
	"sync"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// step is one answer of a scripted provider: a reply, or a failure.
type step struct {
	resp *llm.Response
	err  error
	// before runs inside the call, after the deltas: a test stops the
	// turn from here, or waits to be let go.
	before func(ctx context.Context)
	// deltas are streamed before the call answers.
	deltas []string
}

// script is a provider that answers each call with the next step. A call
// past the end fails the test.
type script struct {
	t     *testing.T
	mu    sync.Mutex
	steps []step
	seen  []llm.Request
}

func (s *script) Kind() llm.ProviderKind { return llm.Anthropic }

func (s *script) Complete(ctx context.Context, req llm.Request) (*llm.Response, error) {
	s.mu.Lock()
	s.seen = append(s.seen, req)
	if len(s.steps) == 0 {
		s.mu.Unlock()
		s.t.Error("the provider was called more often than the test scripted")
		return &llm.Response{Content: "unscripted", StopReason: llm.StopEnd}, nil
	}
	next := s.steps[0]
	s.steps = s.steps[1:]
	s.mu.Unlock()
	for _, text := range next.deltas {
		if req.OnDelta != nil {
			req.OnDelta(llm.Delta{Text: text, OutputTokens: len(text)})
		}
	}
	if next.before != nil {
		next.before(ctx)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return next.resp, next.err
}

func (s *script) requests() []llm.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]llm.Request(nil), s.seen...)
}

// says is a reply of plain text using a number of output tokens.
func says(text string, tokens int) step {
	return step{resp: &llm.Response{Content: text, StopReason: llm.StopEnd, Usage: &llm.Usage{PromptTokens: 10, CompletionTokens: tokens, TotalTokens: 10 + tokens}}}
}

// calls is a reply that calls tools.
func calls(tools ...llm.ToolCall) step {
	return step{resp: &llm.Response{ToolCalls: tools, StopReason: llm.StopToolUse, Usage: &llm.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15}}}
}

func tool(id, name string, arguments map[string]any) llm.ToolCall {
	if arguments == nil {
		arguments = map[string]any{}
	}
	return llm.ToolCall{ID: id, Name: name, Arguments: arguments}
}

// fakeTools is a toolset with one reading tool ("read") and one writing
// tool ("write"), which records what it was called with.
type fakeTools struct {
	mu     sync.Mutex
	ran    []llm.ToolCall
	nudges []string
	// refuse makes Stage turn "write" away, as a pre-check would.
	refuse bool
}

func (f *fakeTools) Definitions() []llm.ToolDef {
	return []llm.ToolDef{{Name: "read"}, {Name: "write"}}
}

func (f *fakeTools) IsWrite(name string) bool { return name == "write" }

func (f *fakeTools) Call(_ context.Context, call llm.ToolCall) ToolResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran = append(f.ran, call)
	if call.Arguments["fail"] == true {
		return ToolResult{Text: "error: the vault said no", IsError: true}
	}
	if call.Name == "write" {
		return ToolResult{Text: `{"ok":true}`, Summary: "Wrote " + str(call.Arguments["what"])}
	}
	return ToolResult{Text: "the card says hello"}
}

func (f *fakeTools) Stage(call llm.ToolCall) Staging {
	if f.refuse {
		return Staging{Text: "error: that can't be done"}
	}
	label := "Write " + str(call.Arguments["what"])
	return Staging{Text: "Staged for the user's approval: " + label, Edits: []ProposedEdit{{Tool: call.Name, Input: call.Arguments, Label: label}}}
}

func (f *fakeTools) Nudges([]llm.ToolCall, []core.PendingEdit) []string {
	out := f.nudges
	f.nudges = nil
	return out
}

func (f *fakeTools) calls() []llm.ToolCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]llm.ToolCall(nil), f.ran...)
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// asked is a history of one user message.
func asked(text string) []core.ChatMessage {
	return []core.ChatMessage{{ID: "u1", Role: core.RoleUser, Content: text}}
}
