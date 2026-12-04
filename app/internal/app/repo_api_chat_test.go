package app

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// scriptedModel answers each call with the next reply. It stands in for
// a provider: no test calls a real one.
type scriptedModel struct {
	mu      sync.Mutex
	replies []*llm.Response
	seen    []llm.Request
	// hold, when set, keeps a call waiting until it is closed or the turn
	// is stopped.
	hold chan struct{}
}

func (m *scriptedModel) Kind() llm.ProviderKind { return llm.Anthropic }

func (m *scriptedModel) Complete(ctx context.Context, req llm.Request) (*llm.Response, error) {
	m.mu.Lock()
	m.seen = append(m.seen, req)
	hold := m.hold
	var reply *llm.Response
	if len(m.replies) > 0 {
		reply, m.replies = m.replies[0], m.replies[1:]
	}
	m.mu.Unlock()
	if hold != nil {
		if req.OnDelta != nil {
			req.OnDelta(llm.Delta{Text: "Thinking", OutputTokens: 2})
		}
		select {
		case <-hold:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if reply == nil {
		reply = &llm.Response{Content: "Nothing more to say", StopReason: llm.StopEnd}
	}
	return reply, nil
}

func (m *scriptedModel) requests() []llm.Request {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]llm.Request(nil), m.seen...)
}

func text(content string) *llm.Response {
	return &llm.Response{Content: content, StopReason: llm.StopEnd, Usage: &llm.Usage{PromptTokens: 20, CompletionTokens: 5, TotalTokens: 25}}
}

func toolCall(name string, arguments map[string]any) *llm.Response {
	return &llm.Response{ToolCalls: []llm.ToolCall{{ID: "call-" + name, Name: name, Arguments: arguments}}, StopReason: llm.StopToolUse}
}

// retitleTools is a toolset with one tool, "retitle", which renames a
// card through the vault it was given, as the board tools do.
type retitleTools struct{ req ChatToolsRequest }

func (r retitleTools) Definitions() []llm.ToolDef {
	if r.req.Mode == llm.AIModeChat {
		return nil
	}
	return []llm.ToolDef{{Name: "retitle"}}
}
func (retitleTools) IsWrite(name string) bool { return name == "retitle" }
func (r retitleTools) Call(_ context.Context, call llm.ToolCall) chat.ToolResult {
	id, _ := call.Arguments["card_id"].(string)
	title, _ := call.Arguments["title"].(string)
	if _, _, err := r.req.Vault.EditCard(id, func(card *core.Card) error { card.Title = title; return nil }); err != nil {
		return chat.ToolResult{Text: "error: " + err.Error(), IsError: true}
	}
	return chat.ToolResult{Text: "ok", Summary: "Title → " + title}
}
func (retitleTools) Stage(call llm.ToolCall) chat.Staging {
	label := "Title → " + call.Arguments["title"].(string)
	return chat.Staging{Text: "Staged for the user's approval: " + label, Edits: []chat.ProposedEdit{{Tool: call.Name, Input: call.Arguments, Label: label}}}
}
func (retitleTools) Nudges([]llm.ToolCall, []core.PendingEdit) []string { return nil }

// chatting sets the fixture's vault up to chat with a scripted model and
// the retitle tool, and returns the model.
func (f *fixture) chatting(t *testing.T, replies ...*llm.Response) *scriptedModel {
	t.Helper()
	model := &scriptedModel{replies: replies}
	host := f.api.v.chat
	host.web = nil
	host.tools = func(req ChatToolsRequest) chat.Toolset { return retitleTools{req} }
	host.selectModel = func(req llm.SelectRequest) (*llm.Selection, error) {
		return &llm.Selection{Provider: model, Model: "test-model", Decision: core.RouteDecision{Model: "test-model"}}, nil
	}
	return model
}

// settled waits for a chat to stop answering and returns it.
func (f *fixture) settled(t *testing.T, ref chat.ChatRef) Chat {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := must(f.api.GetChat(ref))(t)
		if got.Turn == nil {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatal("the chat never stopped answering")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func cardRef(id string) chat.ChatRef    { return chat.ChatRef{Kind: chat.KindCard, ID: id} }
func projectRef(id string) chat.ChatRef { return chat.ChatRef{Kind: chat.KindProject, ID: id} }
func setMode(t *testing.T, f *fixture, mode llm.AIMode) {
	t.Helper()
	must(f.svc.Server().UpdateLLMConfig(llm.LLMConfigEdit{AIMode: &mode}))(t)
}

func TestAChatAboutACardIsAnsweredWithTheCardInThePrompt(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Plan the launch party", f.todo)
	model := f.chatting(t, text("It is in To do."))
	ref := cardRef(id)

	if empty := must(f.api.GetChat(ref))(t); len(empty.Messages) != 0 || empty.Messages == nil || empty.Engine != llm.EngineBuiltin {
		t.Fatalf("a chat nobody wrote in: %+v", empty)
	}
	sent := must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "Where is this card?"}))(t)
	if len(sent.Messages) != 1 || sent.Messages[0].Content != "Where is this card?" {
		t.Fatalf("CreateChatMessage = %+v", sent)
	}
	done := f.settled(t, ref)
	if len(done.Messages) != 2 || done.Messages[1].Content != "It is in To do." || done.Messages[1].Route == nil || done.Messages[1].Route.Model != "test-model" || done.Messages[1].Usage == nil {
		t.Fatalf("the answered chat = %+v", done.Messages)
	}
	request := model.requests()[0]
	for _, want := range []string{"Plan the launch party", "already filed", "To do"} {
		if !strings.Contains(request.System, want) {
			t.Errorf("the prompt doesn't mention %q", want)
		}
	}
	if len(request.Tools) != 1 || request.Tools[0].Name != "retitle" {
		t.Errorf("tools offered = %+v", request.Tools)
	}
	topics := strings.Join(f.topics(), " ")
	if !strings.Contains(topics, TopicChatChanged) || !strings.Contains(topics, TopicChatProgress) {
		t.Errorf("the feed heard %q", topics)
	}
}

func TestAChangeTheAIMakesIsLoggedAsTheModels(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Old name", f.todo)
	f.chatting(t, toolCall("retitle", map[string]any{"card_id": id, "title": "New name"}), text("Renamed."))
	must(f.api.CreateChatMessage(cardRef(id), ChatMessageDraft{Text: "Rename it"}))(t)
	done := f.settled(t, cardRef(id))

	if got := must(f.api.GetCard(id))(t).Card.Title; got != "New name" {
		t.Fatalf("title = %q", got)
	}
	reply := done.Messages[1]
	if len(reply.ToolActions) != 1 || reply.ToolActions[0].Result != "Title → New name" || len(reply.PendingEdits) != 0 {
		t.Errorf("the reply = %+v", reply)
	}
	activity := must(f.api.ListActivity(1))(t)
	if len(activity) != 1 || activity[0].ActorType != core.ActorLLM || activity[0].Actor != "test-model" {
		t.Errorf("the change was logged as %+v", activity)
	}
}

func TestInSuggestModeChangesWaitToBeAcceptedOrRejected(t *testing.T) {
	f := newFixture(t)
	setMode(t, f, llm.AIModeSuggest)
	id := f.card(t, "Old name", f.todo)
	ref := cardRef(id)
	model := f.chatting(t, toolCall("retitle", map[string]any{"card_id": id, "title": "New name"}), text("I suggest a new name."))
	must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "Rename it"}))(t)
	reply := f.settled(t, ref).Messages[1]

	if got := must(f.api.GetCard(id))(t).Card.Title; got != "Old name" {
		t.Fatalf("a suggestion changed the card: %q", got)
	}
	if len(reply.PendingEdits) != 1 || reply.PendingEdits[0].Status != chat.EditPending {
		t.Fatalf("pending edits = %+v", reply.PendingEdits)
	}
	if !strings.Contains(model.requests()[0].System, "staged") {
		t.Error("the prompt doesn't say changes are staged")
	}

	edit := reply.PendingEdits[0].ID
	after := must(f.api.ApplyChatEdits(context.Background(), ref, reply.ID, ChatEditDecision{Accept: []string{edit}}))(t)
	if after.Messages[1].PendingEdits[0].Status != chat.EditAccepted {
		t.Errorf("after accepting: %+v", after.Messages[1].PendingEdits)
	}
	if got := must(f.api.GetCard(id))(t).Card.Title; got != "New name" {
		t.Errorf("accepting did not make the change: %q", got)
	}
	if activity := must(f.api.ListActivity(1))(t); activity[0].ActorType != core.ActorLLM {
		t.Errorf("an accepted change was logged as %+v", activity[0])
	}

	// Rejecting leaves the card alone.
	f.chatting(t, toolCall("retitle", map[string]any{"card_id": id, "title": "Third name"}), text("Another."))
	must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "Again"}))(t)
	second := f.settled(t, ref).Messages[3]
	after = must(f.api.ApplyChatEdits(context.Background(), ref, second.ID, ChatEditDecision{Reject: []string{second.PendingEdits[0].ID}}))(t)
	if after.Messages[3].PendingEdits[0].Status != chat.EditRejected || must(f.api.GetCard(id))(t).Card.Title != "New name" {
		t.Errorf("after rejecting: %+v", after.Messages[3].PendingEdits)
	}
}

func TestCreateWithAIMakesItsChangesWhateverTheMode(t *testing.T) {
	f := newFixture(t)
	setMode(t, f, llm.AIModeSuggest)
	id := f.card(t, "New Card", f.todo)
	var task llm.Task
	f.chatting(t, toolCall("retitle", map[string]any{"card_id": id, "title": "Trip to Lisbon"}), text("Filled in."))
	selectModel := f.api.v.chat.selectModel
	f.api.v.chat.selectModel = func(req llm.SelectRequest) (*llm.Selection, error) {
		task = req.Task
		return selectModel(req)
	}
	must(f.api.CreateChatMessage(cardRef(id), ChatMessageDraft{Text: "A trip to Lisbon in May", Populate: true}))(t)
	f.settled(t, cardRef(id))
	if got := must(f.api.GetCard(id))(t).Card.Title; got != "Trip to Lisbon" || task != llm.TaskCardPopulate {
		t.Errorf("title %q, task %q", got, task)
	}
	if _, err := f.api.CreateChatMessage(projectRef(f.project), ChatMessageDraft{Text: "x", Populate: true}); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("populating a project: %v", err)
	}
}

func TestAProjectChatIsToldAboutItsCardsByLevel(t *testing.T) {
	f := newFixture(t)
	f.card(t, "Write release notes", f.todo)
	ref := projectRef(f.project)
	model := f.chatting(t, text("One card."), text("No idea."))

	must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "What is open?"}))(t)
	f.settled(t, ref)
	must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "And now?", ContextLevel: core.ProjectChatContextNone}))(t)
	f.settled(t, ref)

	requests := model.requests()
	if !strings.Contains(requests[0].System, "Write release notes") || !strings.Contains(requests[0].System, "BRUV") {
		t.Error("a project chat's prompt doesn't list its cards")
	}
	if strings.Contains(requests[1].System, "Write release notes") {
		t.Error("at the none level the prompt still lists the cards")
	}
	// The second turn is sent the first as history.
	if len(requests[1].Messages) != 3 {
		t.Errorf("the second turn was sent %d messages, want 3", len(requests[1].Messages))
	}
}

func TestStoppingClearingBookmarkingAndChoosingAModel(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Card", f.todo)
	ref := cardRef(id)
	model := f.chatting(t)
	model.hold = make(chan struct{})

	must(f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "Think hard"}))(t)
	if _, err := f.api.CreateChatMessage(ref, ChatMessageDraft{Text: "Hurry"}); core.CodeOf(err) != core.ErrConflict {
		t.Fatalf("a second message while answering: %v", err)
	}
	if err := f.api.DeleteChatMessages(ref); core.CodeOf(err) != core.ErrConflict {
		t.Errorf("clearing while answering: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if turn := must(f.api.GetChat(ref))(t).Turn; turn != nil && turn.Text != "" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if stopped := must(f.api.DeleteChatTurn(ref))(t); !stopped {
		t.Fatal("there was no turn to stop")
	}
	done := f.settled(t, ref)
	last := done.Messages[len(done.Messages)-1]
	if last.Notice == nil || last.Notice.Code != core.ChatNoticeStopped || last.Content != "Thinking" {
		t.Fatalf("the stopped reply = %+v", last)
	}

	marked := must(f.api.UpdateChatMessage(ref, last.ID, ChatMessageEdit{Bookmarked: ptr(true)}))(t)
	if !marked.Messages[len(marked.Messages)-1].Bookmarked {
		t.Error("the bookmark was not kept")
	}
	if chosen := must(f.api.UpdateChatModel(ref, "tier:fast"))(t); chosen.Model != "tier:fast" {
		t.Errorf("model = %q", chosen.Model)
	}
	if _, err := f.api.UpdateChatModel(ref, "whatever"); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a model reference that names nothing: %v", err)
	}
	ok(t, f.api.DeleteChatMessages(ref))
	if cleared := must(f.api.GetChat(ref))(t); len(cleared.Messages) != 0 || cleared.Model != "tier:fast" {
		t.Errorf("after clearing: %+v", cleared)
	}
}

func TestAChatNeedsSomethingToBeAboutAndAModelToAnswer(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Card", f.todo)
	if _, err := f.api.GetChat(cardRef("no-such-card")); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a chat about a card that isn't there: %v", err)
	}
	if _, err := f.api.GetChat(projectRef("no-such-project")); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a chat about a project that isn't there: %v", err)
	}
	// No provider is set up in a fresh data folder.
	if _, err := f.api.CreateChatMessage(cardRef(id), ChatMessageDraft{Text: "Hello"}); core.CodeOf(err) != core.ErrUnavailable || !strings.Contains(err.Error(), "Settings") {
		t.Fatalf("chatting with no model: %v", err)
	}
	if left := must(f.api.GetChat(cardRef(id)))(t); len(left.Messages) != 0 {
		t.Errorf("the failed attempt left %+v", left.Messages)
	}
}
