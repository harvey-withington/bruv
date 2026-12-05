package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// Turn is one answer to ask a model for: what it is told, what it may do,
// and the limits it runs under.
type Turn struct {
	System string
	// History is the conversation, the message being answered last.
	History []core.ChatMessage
	// Tools is what the model may do; nil is nothing.
	Tools Toolset
	// Stage holds every write back as a pending edit for the user to
	// review, instead of making it.
	Stage bool
	// MaxIter is how many calls to the model the turn may make.
	MaxIter int
	// Fallback is the reply when MaxIter runs out with the model still
	// calling tools.
	Fallback string
	// WrapUp, when set, buys one more call with no tools after MaxIter
	// runs out, sent as a user message, so the model writes its report
	// instead of Fallback standing in for it.
	WrapUp string
	// Halt is asked after every round of tool calls whether the turn
	// should end there, and why: a run that keeps failing is going
	// nowhere. Empty goes on; nil never ends a turn.
	Halt   func() string
	Budget Budget

	Provider llm.Provider
	Model    string
	// Route is how the model was chosen, recorded on the closing message.
	Route *core.RouteDecision
	// Cost prices a call's usage in US dollars; nil records no cost.
	Cost func(llm.Usage) float64

	// OnProgress hears how far the reply has got, throttled.
	OnProgress func(Progress)
	// Now is the clock; nil is time.Now.
	Now func() time.Time
}

// Outcome is how a turn ended.
type Outcome struct {
	// Message closes the turn: the reply with what the turn did, or a
	// system message saying why there is none.
	Message core.ChatMessage
	// Usage is every call's usage summed.
	Usage llm.Usage
	// Exhausted is true when MaxIter ran out before the model finished.
	Exhausted bool
	// Halted is why Turn.Halt ended the turn; empty when it didn't.
	Halted string
	// Err is the provider failure the turn ended on, for a caller that
	// retries (see llm.IsRateLimit); the message already says it.
	Err error
}

// errStopped is a turn's cancel cause when the user presses Stop, so the
// loop can tell it from a timeout.
var errStopped = errors.New("stopped by the user")

// stopped reports whether ctx ended because the turn was stopped on
// purpose.
func stopped(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errStopped)
}

// turnState is a turn in progress.
type turnState struct {
	turn    Turn
	meter   *meter
	now     func() time.Time
	actions []core.ToolAction
	edits   []core.PendingEdit
	pin     *core.PinSuggestion
	usage   llm.Usage
	calls   int
	cost    float64
}

// Run runs a turn to its end and returns the message that closes it. It
// always returns one: a failure is a message too.
func Run(ctx context.Context, turn Turn) Outcome {
	now := turn.Now
	if now == nil {
		now = time.Now
	}
	s := &turnState{turn: turn, now: now, meter: newMeter(turn.Budget, turn.OnProgress, now)}
	messages := conversation(turn.History)

	for range max(turn.MaxIter, 1) {
		if s.meter.exhausted() {
			return s.finish("", s.meter.notice(core.ChatNoticeBudgetReached))
		}
		resp, err := s.complete(ctx, llm.Request{
			System:    turn.System,
			Messages:  messages,
			Model:     turn.Model,
			Tools:     s.definitions(),
			MaxTokens: s.meter.maxTokens(),
		})
		if err != nil {
			return s.failed(ctx, err)
		}
		switch resp.StopReason {
		case llm.StopRefusal:
			return s.finish(resp.Content, &core.ChatNotice{Code: core.ChatNoticeRefused})
		case llm.StopMaxTokens:
			// Out of room: what text arrived is kept, but no tool call is
			// run. The turn can't go on, and a call cut off part-way
			// never arrived whole.
			return s.finish(resp.Content, s.meter.cutOffNotice())
		}
		if len(resp.ToolCalls) == 0 || turn.Tools == nil {
			return s.finish(resp.Content, s.meter.overNotice())
		}

		messages = append(messages, llm.Message{Role: llm.RoleAssistant, Content: resp.Content, ToolCalls: resp.ToolCalls})
		messages = append(messages, s.runTools(ctx, resp.ToolCalls)...)
		if stopped(ctx) {
			return s.finish("", s.meter.notice(core.ChatNoticeStopped))
		}
		if turn.Halt != nil {
			if reason := turn.Halt(); reason != "" {
				out := s.finish(resp.Content, s.meter.overNotice())
				out.Halted = reason
				return out
			}
		}
		for _, nudge := range turn.Tools.Nudges(resp.ToolCalls, s.edits) {
			messages = append(messages, llm.Message{Role: llm.RoleUser, Content: nudge})
		}
	}

	// MaxIter ran out with the model still calling tools.
	content := turn.Fallback
	if turn.WrapUp != "" {
		wrapUp := append(messages, llm.Message{Role: llm.RoleUser, Content: turn.WrapUp})
		if resp, err := s.complete(ctx, llm.Request{System: turn.System, Messages: wrapUp, Model: turn.Model}); err == nil && strings.TrimSpace(resp.Content) != "" {
			content = strings.TrimSpace(resp.Content)
		}
	}
	out := s.finish(content, s.meter.overNotice())
	out.Exhausted = true
	return out
}

// conversation is a chat's history as a model reads it: what the user
// and the model said. What a turn did (its tool calls, the changes it
// proposed) isn't kept as messages, so a reply that was all action is
// given a line saying what it did; the model would otherwise not know.
func conversation(history []core.ChatMessage) []llm.Message {
	out := make([]llm.Message, 0, len(history))
	for _, m := range history {
		if m.Role != core.RoleUser && m.Role != core.RoleAssistant {
			continue
		}
		content := strings.TrimSpace(m.Content)
		if m.Role == core.RoleAssistant {
			if did := didLine(m); did != "" {
				content = strings.TrimSpace(content + "\n\n" + did)
			}
		}
		if content == "" {
			continue // a provider refuses a message with nothing in it
		}
		out = append(out, llm.Message{Role: m.Role, Content: content})
	}
	return out
}

// didLine says in a line what an earlier reply did besides talk.
func didLine(m core.ChatMessage) string {
	var parts []string
	for _, action := range m.ToolActions {
		if action.Result != "" {
			parts = append(parts, action.Result)
		}
	}
	for _, edit := range m.PendingEdits {
		parts = append(parts, edit.Label+" (suggested; "+edit.Status+")")
	}
	if len(parts) == 0 {
		return ""
	}
	const most = 12
	if len(parts) > most {
		parts = append(parts[:most], "…")
	}
	return "[What this reply did: " + strings.Join(parts, "; ") + "]"
}

// definitions is the tools for the next call.
func (s *turnState) definitions() []llm.ToolDef {
	if s.turn.Tools == nil {
		return nil
	}
	return s.turn.Tools.Definitions()
}

// complete makes one call to the provider and counts what it used.
func (s *turnState) complete(ctx context.Context, req llm.Request) (*llm.Response, error) {
	s.meter.callStarted()
	req.OnDelta = s.meter.streamed
	resp, err := s.turn.Provider.Complete(ctx, req)
	if err != nil {
		return nil, err
	}
	s.calls++
	if resp.Usage != nil {
		s.usage = s.usage.Add(*resp.Usage)
		if s.turn.Cost != nil {
			s.cost += s.turn.Cost(*resp.Usage)
		}
	}
	s.meter.callFinished(resp.Usage)
	return resp, nil
}

// runTools answers one reply's tool calls, in order, and returns the
// answers as the messages the model reads next.
func (s *turnState) runTools(ctx context.Context, calls []llm.ToolCall) []llm.Message {
	out := make([]llm.Message, 0, len(calls))
	// The same call twice in one reply is run once. Different calls to
	// one tool are wanted ("add ten fields" arrives as ten calls), so
	// the arguments are part of what makes a call the same.
	seen := map[string]bool{}
	for _, call := range calls {
		answer := "Skipped: this reply already made the same call"
		switch key := callKey(call); {
		case seen[key]:
		case ctx.Err() != nil:
			answer = "Not run: the turn was stopped"
		default:
			seen[key] = true
			answer = s.runTool(ctx, call)
		}
		out = append(out, llm.Message{Role: llm.RoleTool, Content: answer, ToolCallID: call.ID})
	}
	return out
}

// runTool runs one call, or stages it when the turn's writes are
// reviewed first, and returns what the model is told.
func (s *turnState) runTool(ctx context.Context, call llm.ToolCall) string {
	tools := s.turn.Tools
	if s.turn.Stage && tools.IsWrite(call.Name) {
		staging := tools.Stage(call)
		for _, edit := range staging.Edits {
			input := edit.Input
			if input == nil {
				input = map[string]any{}
			}
			s.edits = append(s.edits, core.PendingEdit{
				ID: uuid.NewString(), Tool: edit.Tool, Input: input, Label: edit.Label, Detail: edit.Detail, Status: EditPending,
			})
		}
		return staging.Text
	}
	result := tools.Call(ctx, call)
	summary := result.Summary
	if summary == "" {
		summary = result.Text
	}
	s.actions = append(s.actions, core.ToolAction{Tool: call.Name, Input: call.Arguments, Result: clip(summary, maxActionResult)})
	if result.Pin != nil {
		s.pin = result.Pin
	}
	return result.Text
}

// maxActionResult caps what a tool's outcome takes in the chat's file: a
// tool that answered with a page of text is recorded by its start.
const maxActionResult = 400

// clip shortens text to at most n runes.
func clip(text string, n int) string {
	if r := []rune(text); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return text
}

// callKey tells one tool call from another: the name and the arguments,
// whatever order the model wrote them in (json.Marshal sorts a map's
// keys).
func callKey(call llm.ToolCall) string {
	arguments, err := json.Marshal(call.Arguments)
	if err != nil {
		return call.Name + "#" + call.ID
	}
	return call.Name + ":" + string(arguments)
}

// failed closes a turn whose call to the provider failed. Stopped by the
// user, it keeps what had arrived; otherwise it ends in a system message
// saying what went wrong, with whatever the turn had already done.
func (s *turnState) failed(ctx context.Context, err error) Outcome {
	if stopped(ctx) {
		return s.finish(s.meter.partial(), s.meter.notice(core.ChatNoticeStopped))
	}
	notice := &core.ChatNotice{Code: core.ChatNoticeFailed}
	if llm.IsRateLimit(err) {
		notice.Code = core.ChatNoticeRateLimited
		notice.RetryAfter = int(llm.AsError(err).RetryAfter.Seconds())
	}
	message := s.message(core.RoleSystem, llm.UserError(err).Error(), notice)
	return Outcome{Message: message, Usage: s.usage, Err: err}
}

// finish closes a turn with the model's reply. A turn with nothing to
// show ends in a system message carrying only its notice, never an empty
// reply.
func (s *turnState) finish(content string, notice *core.ChatNotice) Outcome {
	message := s.message(core.RoleAssistant, content, notice)
	if strings.TrimSpace(content) == "" && len(s.actions) == 0 && s.pin == nil && len(s.edits) == 0 {
		if notice == nil || notice.Code == core.ChatNoticeOverBudget {
			notice = s.meter.notice(core.ChatNoticeEmpty)
		}
		message.Role, message.Content, message.Notice = core.RoleSystem, notice.Text(), notice
	}
	return Outcome{Message: message, Usage: s.usage}
}

// message is the turn's closing message, with everything the turn did
// and used on it.
func (s *turnState) message(role, content string, notice *core.ChatNotice) core.ChatMessage {
	message := core.ChatMessage{
		ID:            uuid.NewString(),
		Role:          role,
		Content:       content,
		Timestamp:     s.now().UTC(),
		ToolActions:   s.actions,
		PinSuggestion: s.pin,
		PendingEdits:  s.edits,
		Route:         s.turn.Route,
		Notice:        notice,
	}
	if s.calls > 0 {
		message.Usage = &core.ChatUsage{
			PromptTokens:     s.usage.PromptTokens,
			CompletionTokens: s.usage.CompletionTokens,
			TotalTokens:      s.usage.TotalTokens,
			CacheReadTokens:  s.usage.CacheReadTokens,
			CacheWriteTokens: s.usage.CacheWriteTokens,
			Calls:            s.calls,
			CostUSD:          s.cost,
		}
	}
	return message
}
