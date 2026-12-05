package chat

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

func TestATurnOfPlainTextEndsInTheReplyWithItsUsageAndCost(t *testing.T) {
	provider := &script{t: t, steps: []step{says("Hello there", 7)}}
	route := &core.RouteDecision{Model: "fast-one"}
	out := Run(context.Background(), Turn{
		System: "be kind", History: asked("Hi"), Provider: provider, Model: "fast-one", Route: route, MaxIter: 3,
		Cost: func(u llm.Usage) float64 { return float64(u.CompletionTokens) / 100 },
	})
	m := out.Message
	if m.Role != core.RoleAssistant || m.Content != "Hello there" || m.Notice != nil || m.Route != route {
		t.Fatalf("message = %+v", m)
	}
	if m.Usage == nil || m.Usage.Calls != 1 || m.Usage.CompletionTokens != 7 || m.Usage.CostUSD != 0.07 {
		t.Errorf("usage = %+v", m.Usage)
	}
	sent := provider.requests()[0]
	if sent.System != "be kind" || sent.Model != "fast-one" || len(sent.Messages) != 1 || sent.Messages[0].Content != "Hi" || sent.MaxTokens != 0 {
		t.Errorf("request = %+v", sent)
	}
}

func TestToolsRunAndTheirAnswersGoBackToTheModel(t *testing.T) {
	tools := &fakeTools{nudges: []string{"[System: one more thing]"}}
	provider := &script{t: t, steps: []step{
		calls(tool("a", "read", nil), tool("b", "write", map[string]any{"what": "the title"}), tool("c", "write", map[string]any{"what": "the title"})),
		says("Done", 3),
	}}
	out := Run(context.Background(), Turn{History: asked("Fix it"), Provider: provider, Tools: tools, MaxIter: 4})

	if out.Message.Content != "Done" || out.Message.Usage.Calls != 2 {
		t.Fatalf("message = %+v", out.Message)
	}
	// The same call twice in one reply runs once.
	if ran := tools.calls(); len(ran) != 2 {
		t.Errorf("tools ran %d times, want 2: %+v", len(ran), ran)
	}
	actions := out.Message.ToolActions
	if len(actions) != 2 || actions[0].Result != "the card says hello" || actions[1].Result != "Wrote the title" {
		t.Errorf("actions = %+v", actions)
	}
	second := provider.requests()[1].Messages
	// user, assistant with calls, three tool answers, the nudge.
	if len(second) != 6 || second[1].Role != llm.RoleAssistant || len(second[1].ToolCalls) != 3 {
		t.Fatalf("second request's messages = %+v", second)
	}
	if second[4].Role != llm.RoleTool || second[4].ToolCallID != "c" || !strings.HasPrefix(second[4].Content, "Skipped") {
		t.Errorf("the repeated call was answered with %+v", second[4])
	}
	if second[5].Role != llm.RoleUser || second[5].Content != "[System: one more thing]" {
		t.Errorf("the nudge = %+v", second[5])
	}
}

func TestWritesAreStagedWhenTheTurnIsReviewedFirst(t *testing.T) {
	tools := &fakeTools{}
	provider := &script{t: t, steps: []step{
		calls(tool("a", "read", nil), tool("b", "write", map[string]any{"what": "the title"})),
		says("I suggested a title", 3),
	}}
	out := Run(context.Background(), Turn{History: asked("Fix it"), Provider: provider, Tools: tools, Stage: true, MaxIter: 4})

	if ran := tools.calls(); len(ran) != 1 || ran[0].Name != "read" {
		t.Errorf("a staged turn ran %+v, want only the read", ran)
	}
	edits := out.Message.PendingEdits
	if len(edits) != 1 || edits[0].Tool != "write" || edits[0].Label != "Write the title" || edits[0].Status != EditPending || edits[0].ID == "" {
		t.Fatalf("pending edits = %+v", edits)
	}
	if answer := provider.requests()[1].Messages[3].Content; !strings.HasPrefix(answer, "Staged for the user's approval") {
		t.Errorf("the model was told %q", answer)
	}

	// A write the pre-check refuses is not staged, and the model hears why.
	refusing := &fakeTools{refuse: true}
	provider = &script{t: t, steps: []step{calls(tool("b", "write", nil)), says("Sorry", 1)}}
	out = Run(context.Background(), Turn{History: asked("Fix it"), Provider: provider, Tools: refusing, Stage: true, MaxIter: 4})
	if len(out.Message.PendingEdits) != 0 {
		t.Errorf("a refused write was staged: %+v", out.Message.PendingEdits)
	}
}

func TestWhatAnEarlierReplyDidIsToldToTheModel(t *testing.T) {
	history := []core.ChatMessage{
		{Role: core.RoleUser, Content: "Tidy up"},
		{Role: core.RoleAssistant, ToolActions: []core.ToolAction{{Tool: "write", Result: "Title → Plan"}}, PendingEdits: []core.PendingEdit{{Label: "Add tags", Status: EditAccepted}}},
		{Role: core.RoleSystem, Content: "Stopped."},
		{Role: core.RoleUser, Content: "Thanks"},
	}
	provider := &script{t: t, steps: []step{says("Welcome", 1)}}
	Run(context.Background(), Turn{History: history, Provider: provider})
	sent := provider.requests()[0].Messages
	if len(sent) != 3 || sent[1].Content != "[What this reply did: Title → Plan; Add tags (suggested; accepted)]" {
		t.Errorf("the model read %+v", sent)
	}
}

func TestATurnThatRunsOutOfCallsFallsBackOrWrapsUp(t *testing.T) {
	loop := func() []step {
		return []step{calls(tool("a", "read", map[string]any{"n": 1})), calls(tool("b", "read", map[string]any{"n": 2}))}
	}
	provider := &script{t: t, steps: loop()}
	out := Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Tools: &fakeTools{}, MaxIter: 2, Fallback: "I ran out of steps."})
	if !out.Exhausted || out.Message.Content != "I ran out of steps." || len(out.Message.ToolActions) != 2 {
		t.Fatalf("outcome = %+v", out)
	}

	provider = &script{t: t, steps: append(loop(), says("Here is my report", 4))}
	out = Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Tools: &fakeTools{}, MaxIter: 2, Fallback: "I ran out of steps.", WrapUp: "Write your report now."})
	if !out.Exhausted || out.Message.Content != "Here is my report" {
		t.Fatalf("with a wrap-up: %+v", out.Message)
	}
	last := provider.requests()[2]
	if len(last.Tools) != 0 || last.Messages[len(last.Messages)-1].Content != "Write your report now." {
		t.Errorf("the wrap-up call = %+v", last)
	}
}

func TestATurnIsHaltedBetweenRoundsWhenItsOwnerSaysSo(t *testing.T) {
	tools := &fakeTools{}
	halt := func() string {
		if len(tools.calls()) >= 2 {
			return "two calls is enough"
		}
		return ""
	}
	provider := &script{t: t, steps: []step{calls(tool("a", "read", map[string]any{"n": 1})), calls(tool("b", "read", map[string]any{"n": 2}))}}
	out := Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Tools: tools, MaxIter: 9, Halt: halt})
	if out.Halted != "two calls is enough" || out.Exhausted || len(out.Message.ToolActions) != 2 || len(provider.requests()) != 2 {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestBudgets(t *testing.T) {
	// Hard: each call may use what is left, and a spent budget ends the turn.
	provider := &script{t: t, steps: []step{
		{resp: &llm.Response{ToolCalls: []llm.ToolCall{tool("a", "read", nil)}, StopReason: llm.StopToolUse, Usage: &llm.Usage{CompletionTokens: 100}}},
	}}
	out := Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Tools: &fakeTools{}, MaxIter: 5, Budget: Budget{Mode: llm.BudgetHard, Tokens: 100}})
	if provider.requests()[0].MaxTokens != 100 {
		t.Errorf("the first call's cap = %d, want the whole budget", provider.requests()[0].MaxTokens)
	}
	if n := out.Message.Notice; n == nil || n.Code != core.ChatNoticeBudgetReached || n.Used != 100 || n.Budget != 100 {
		t.Errorf("a spent hard budget: %+v", out.Message)
	}

	// Hard, cut off mid-reply: the text is kept, no tool call is run.
	tools := &fakeTools{}
	provider = &script{t: t, steps: []step{
		{resp: &llm.Response{Content: "Half a sen", ToolCalls: []llm.ToolCall{tool("a", "write", nil)}, StopReason: llm.StopMaxTokens, Usage: &llm.Usage{CompletionTokens: 50}}},
	}}
	out = Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Tools: tools, MaxIter: 5, Budget: Budget{Mode: llm.BudgetHard, Tokens: 50}})
	if out.Message.Content != "Half a sen" || out.Message.Notice.Code != core.ChatNoticeBudgetReached || len(tools.calls()) != 0 {
		t.Errorf("cut off under a hard budget: %+v", out.Message)
	}

	// Warn: the reply finishes, and says it went over.
	provider = &script{t: t, steps: []step{says("A long answer", 300)}}
	out = Run(context.Background(), Turn{History: asked("Go"), Provider: provider, Budget: Budget{Mode: llm.BudgetWarn, Tokens: 200}})
	if out.Message.Content != "A long answer" || out.Message.Notice == nil || out.Message.Notice.Code != core.ChatNoticeOverBudget {
		t.Errorf("over a warn budget: %+v", out.Message)
	}
	if got := provider.requests()[0].MaxTokens; got != llm.MaxChatOutputTokens {
		t.Errorf("a warn budget's cap = %d", got)
	}

	// No budget, cut off at the provider's cap.
	provider = &script{t: t, steps: []step{{resp: &llm.Response{Content: "Trunc", StopReason: llm.StopMaxTokens}}}}
	out = Run(context.Background(), Turn{History: asked("Go"), Provider: provider})
	if out.Message.Notice == nil || out.Message.Notice.Code != core.ChatNoticeCutOff {
		t.Errorf("cut off with no budget: %+v", out.Message)
	}
}

func TestUnusualEndings(t *testing.T) {
	// Nothing at all becomes a system message, never an empty reply.
	out := Run(context.Background(), Turn{History: asked("Hi"), Provider: &script{t: t, steps: []step{says("  ", 0)}}})
	if out.Message.Role != core.RoleSystem || out.Message.Notice.Code != core.ChatNoticeEmpty || out.Message.Content == "" {
		t.Errorf("an empty reply: %+v", out.Message)
	}

	out = Run(context.Background(), Turn{History: asked("Hi"), Provider: &script{t: t, steps: []step{{resp: &llm.Response{StopReason: llm.StopRefusal}}}}})
	if out.Message.Role != core.RoleSystem || out.Message.Notice.Code != core.ChatNoticeRefused {
		t.Errorf("a refusal: %+v", out.Message)
	}

	// A provider failure is a system message that says so, with the error
	// for a caller that retries.
	limited := &llm.Error{Provider: llm.Anthropic, Kind: llm.ErrRateLimit, Status: 429, RetryAfter: 30 * time.Second, Message: "slow down"}
	out = Run(context.Background(), Turn{History: asked("Hi"), Provider: &script{t: t, steps: []step{{err: limited}}}})
	if out.Message.Role != core.RoleSystem || out.Message.Notice.Code != core.ChatNoticeRateLimited || out.Message.Notice.RetryAfter != 30 || !errors.Is(out.Err, limited) || out.Message.Usage != nil {
		t.Errorf("rate limited: %+v err=%v", out.Message, out.Err)
	}
	out = Run(context.Background(), Turn{History: asked("Hi"), Provider: &script{t: t, steps: []step{{err: errors.New("dial tcp: no route")}}}})
	if out.Message.Notice.Code != core.ChatNoticeFailed || out.Message.Content == "" {
		t.Errorf("a failure: %+v", out.Message)
	}
}

func TestStoppingKeepsWhatHadArrived(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	provider := &script{t: t, steps: []step{{deltas: []string{"So far ", "so good"}, before: func(context.Context) { cancel(errStopped) }}}}
	out := Run(ctx, Turn{History: asked("Go"), Provider: provider})
	if out.Message.Role != core.RoleAssistant || out.Message.Content != "So far so good" || out.Message.Notice.Code != core.ChatNoticeStopped || out.Err != nil {
		t.Errorf("stopped mid-reply: %+v", out.Message)
	}

	// Stopped between tool calls: the rest are not run.
	ctx, cancel = context.WithCancelCause(context.Background())
	tools := &fakeTools{}
	provider = &script{t: t, steps: []step{{
		resp:   &llm.Response{ToolCalls: []llm.ToolCall{tool("a", "read", nil), tool("b", "write", nil)}, StopReason: llm.StopToolUse},
		before: func(context.Context) {},
	}}}
	stopper := &stopAfterFirst{fakeTools: tools, stop: func() { cancel(errStopped) }}
	out = Run(ctx, Turn{History: asked("Go"), Provider: provider, Tools: stopper, MaxIter: 3})
	if len(tools.calls()) != 1 || out.Message.Notice.Code != core.ChatNoticeStopped || len(out.Message.ToolActions) != 1 {
		t.Errorf("stopped between tools: ran %d, message %+v", len(tools.calls()), out.Message)
	}
}

// stopAfterFirst stops the turn once its first tool has run.
type stopAfterFirst struct {
	*fakeTools
	stop func()
}

func (s *stopAfterFirst) Call(ctx context.Context, call llm.ToolCall) ToolResult {
	result := s.fakeTools.Call(ctx, call)
	s.stop()
	return result
}

func TestProgressIsThrottledButTheEndOfACallIsAlwaysReported(t *testing.T) {
	now := time.Unix(1000, 0)
	var reports []Progress
	provider := &script{t: t, steps: []step{{
		deltas: []string{"a", "b", "c"},
		resp:   &llm.Response{Content: "abc", StopReason: llm.StopEnd, Usage: &llm.Usage{CompletionTokens: 9}},
	}}}
	Run(context.Background(), Turn{
		History: asked("Go"), Provider: provider, Budget: Budget{Mode: llm.BudgetWarn, Tokens: 100},
		Now: func() time.Time { return now }, OnProgress: func(p Progress) { reports = append(reports, p) },
	})
	// The first delta is reported (nothing was before it), the next two
	// fall inside the interval, and the finished call reports the rest.
	if len(reports) != 2 || reports[0].Text != "a" || reports[1].Text != "bc" || reports[1].Used != 9 || reports[1].Seq != 2 || reports[1].Call != 1 || reports[1].Budget != 100 {
		t.Errorf("reports = %+v", reports)
	}
}
