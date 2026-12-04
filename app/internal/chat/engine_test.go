package chat

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

var cardChat = ChatRef{Kind: KindCard, ID: "card-1"}

// heard is what an engine told its host.
type heard struct {
	mu       sync.Mutex
	progress []ChatTurn
	changed  []bool
	ended    chan struct{}
}

func newEngine(t *testing.T) (*Engine, *heard) {
	t.Helper()
	h := &heard{ended: make(chan struct{}, 8)}
	engine := NewEngine(NewStore(t.TempDir()), Hooks{
		Progress: func(_ ChatRef, turn ChatTurn, _ string) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.progress = append(h.progress, turn)
		},
		Changed: func(_ ChatRef, running bool) {
			h.mu.Lock()
			h.changed = append(h.changed, running)
			h.mu.Unlock()
			if !running {
				h.ended <- struct{}{}
			}
		},
	})
	t.Cleanup(engine.Close)
	return engine, h
}

func (h *heard) waitForEnd(t *testing.T) {
	t.Helper()
	select {
	case <-h.ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the turn never ended")
	}
}

// answering prepares a turn on a scripted provider.
func answering(provider llm.Provider, tools Toolset, stage bool) func([]core.ChatMessage) (Prepared, error) {
	return func([]core.ChatMessage) (Prepared, error) {
		return Prepared{Turn: Turn{Provider: provider, Tools: tools, Stage: stage, MaxIter: 3}}, nil
	}
}

func TestAStartedTurnSavesBothMessagesAndSaysWhenItEnds(t *testing.T) {
	engine, h := newEngine(t)
	var done Outcome
	file, err := engine.Start(cardChat, "  Hello  ", func(history []core.ChatMessage) (Prepared, error) {
		if len(history) != 1 || history[0].Content != "Hello" {
			t.Errorf("prepare saw %+v", history)
		}
		return Prepared{Turn: Turn{Provider: &script{t: t, steps: []step{says("Hi back", 2)}}}, Done: func(o Outcome) { done = o }}, nil
	})
	if err != nil || len(file.Messages) != 1 || file.Messages[0].Role != core.RoleUser {
		t.Fatalf("Start: %+v %v", file, err)
	}
	h.waitForEnd(t)

	saved, err := engine.Store().Load(cardChat)
	if err != nil || len(saved.Messages) != 2 || saved.Messages[1].Content != "Hi back" || done.Message.Content != "Hi back" {
		t.Fatalf("saved chat = %+v %v", saved, err)
	}
	if engine.Turn(cardChat) != nil {
		t.Error("the chat is still marked as answering")
	}
	if len(h.changed) < 2 || !h.changed[0] || h.changed[len(h.changed)-1] {
		t.Errorf("changed hooks = %v, want running first and ended last", h.changed)
	}
}

func TestAChatAnswersOneMessageAtATimeAndCanBeStopped(t *testing.T) {
	engine, h := newEngine(t)
	release := make(chan struct{})
	provider := &script{t: t, steps: []step{{
		deltas: []string{"Thinking"},
		before: func(ctx context.Context) {
			select {
			case <-release:
			case <-ctx.Done():
			}
		},
		resp: &llm.Response{Content: "never sent", StopReason: llm.StopEnd},
	}}}
	if _, err := engine.Start(cardChat, "First", answering(provider, nil, false)); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Start(cardChat, "Second", answering(provider, nil, false)); core.CodeOf(err) != core.ErrConflict {
		t.Fatalf("a second message while answering: %v", err)
	}
	if err := engine.Clear(cardChat); core.CodeOf(err) != core.ErrConflict {
		t.Errorf("clearing a chat that is answering: %v", err)
	}
	// Another chat is not held up.
	other := ChatRef{Kind: KindProject, ID: "project-1"}
	if _, err := engine.Start(other, "Hello", answering(&script{t: t, steps: []step{says("Yes", 1)}}, nil, false)); err != nil {
		t.Fatalf("another chat: %v", err)
	}
	h.waitForEnd(t)

	deadline := time.Now().Add(5 * time.Second)
	for engine.Turn(cardChat).Text == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if turn := engine.Turn(cardChat); turn == nil || turn.Text != "Thinking" || turn.Call != 1 {
		t.Fatalf("the turn in progress = %+v", turn)
	}
	if !engine.Stop(cardChat) {
		t.Fatal("Stop found nothing to stop")
	}
	h.waitForEnd(t)
	close(release)

	saved, _ := engine.Store().Load(cardChat)
	last := saved.Messages[len(saved.Messages)-1]
	if last.Content != "Thinking" || last.Notice == nil || last.Notice.Code != core.ChatNoticeStopped {
		t.Errorf("the stopped reply = %+v", last)
	}
	if engine.Stop(cardChat) {
		t.Error("Stop stopped a chat that had finished")
	}
}

func TestAChatWithNoModelKeepsNothingOfTheAttempt(t *testing.T) {
	engine, _ := newEngine(t)
	unset := core.Errorf(core.ErrUnavailable, "the AI isn't set up yet")
	if _, err := engine.Start(cardChat, "Hello", func([]core.ChatMessage) (Prepared, error) { return Prepared{}, unset }); !errors.Is(err, unset) {
		t.Fatalf("Start = %v", err)
	}
	if saved, _ := engine.Store().Load(cardChat); len(saved.Messages) != 0 {
		t.Errorf("the chat kept %+v", saved.Messages)
	}
	if _, err := engine.Start(cardChat, "   ", answering(nil, nil, false)); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("an empty message: %v", err)
	}
	if _, err := engine.Start(ChatRef{Kind: "brand", ID: "x"}, "Hi", answering(nil, nil, false)); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("an unknown kind of chat: %v", err)
	}
}

func TestSuggestedChangesAreAcceptedInOrderRejectedOrLeft(t *testing.T) {
	engine, h := newEngine(t)
	tools := &fakeTools{}
	provider := &script{t: t, steps: []step{
		calls(tool("a", "write", map[string]any{"what": "one"}), tool("b", "write", map[string]any{"what": "two", "fail": true}), tool("c", "write", map[string]any{"what": "three"}), tool("d", "write", map[string]any{"what": "four"})),
		says("Four suggestions", 2),
	}}
	if _, err := engine.Start(cardChat, "Tidy", answering(provider, tools, true)); err != nil {
		t.Fatal(err)
	}
	h.waitForEnd(t)
	saved, _ := engine.Store().Load(cardChat)
	reply := saved.Messages[1]
	if len(reply.PendingEdits) != 4 || len(tools.calls()) != 0 {
		t.Fatalf("staged %d edits, ran %d tools", len(reply.PendingEdits), len(tools.calls()))
	}
	ids := make([]string, 4)
	for i, edit := range reply.PendingEdits {
		ids[i] = edit.ID
	}
	applying := &fakeTools{}
	with := func(core.ChatMessage) Toolset { return applying }

	file, err := engine.Decide(context.Background(), cardChat, reply.ID, []string{ids[1], ids[0]}, []string{ids[2]}, with)
	if err != nil {
		t.Fatal(err)
	}
	edits := file.Messages[1].PendingEdits
	if edits[0].Status != EditAccepted || edits[1].Status != EditFailed || edits[1].Error != "the vault said no" || edits[2].Status != EditRejected || edits[3].Status != EditPending {
		t.Fatalf("after deciding: %+v", edits)
	}
	// Accepted in the order they were proposed, not the order named.
	if ran := applying.calls(); len(ran) != 2 || ran[0].Arguments["what"] != "one" || ran[1].Arguments["what"] != "two" {
		t.Errorf("applied %+v", ran)
	}

	// Deciding again changes nothing more.
	if _, err := engine.Decide(context.Background(), cardChat, reply.ID, []string{ids[0], ids[2]}, nil, with); err != nil {
		t.Fatal(err)
	}
	if len(applying.calls()) != 2 {
		t.Error("a settled edit was applied again")
	}
	if _, err := engine.Decide(context.Background(), cardChat, reply.ID, []string{"nope"}, nil, with); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("an unknown edit: %v", err)
	}
	if _, err := engine.Decide(context.Background(), cardChat, "no-message", nil, nil, with); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("an unknown message: %v", err)
	}
}

func TestBookmarksClearingAndModelChoices(t *testing.T) {
	engine, h := newEngine(t)
	if _, err := engine.Start(cardChat, "Hello", answering(&script{t: t, steps: []step{says("Hi", 1)}}, nil, false)); err != nil {
		t.Fatal(err)
	}
	h.waitForEnd(t)
	saved, _ := engine.Store().Load(cardChat)
	id := saved.Messages[1].ID

	file, err := engine.SetBookmark(cardChat, id, true)
	if err != nil || !file.Messages[1].Bookmarked {
		t.Fatalf("bookmark: %+v %v", file, err)
	}
	if _, err := engine.SetBookmark(cardChat, "nope", true); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("bookmarking a message that isn't there: %v", err)
	}

	store := engine.Store()
	if err := store.SetModelChoice(cardChat, "model:fast"); err != nil {
		t.Fatal(err)
	}
	if err := engine.Clear(cardChat); err != nil {
		t.Fatal(err)
	}
	if cleared, _ := store.Load(cardChat); len(cleared.Messages) != 0 {
		t.Error("the chat was not cleared")
	}
	if choice, err := store.ModelChoice(cardChat); err != nil || choice != "model:fast" {
		t.Errorf("clearing lost the model choice: %q %v", choice, err)
	}
	if err := store.SetModelChoice(cardChat, ""); err != nil {
		t.Fatal(err)
	}
	if choice, _ := store.ModelChoice(cardChat); choice != "" {
		t.Errorf("the choice was not forgotten: %q", choice)
	}
}

func TestChatsAreKeptWhereVersionOneKeptThem(t *testing.T) {
	dir := t.TempDir()
	// A file as 1.0 wrote it: a project's chat, with nulls where lists go.
	old := `{"card_id":"__project__p1","messages":[{"id":"m1","role":"assistant","content":"Hi","timestamp":"2026-01-02T03:04:05Z","pending_edits":[{"id":"e1","tool":"x","input":null,"label":"L","status":"pending"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "__project__p1.messages.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(dir)
	file, err := store.Load(ChatRef{Kind: KindProject, ID: "p1"})
	if err != nil || len(file.Messages) != 1 || file.Messages[0].PendingEdits[0].Input == nil {
		t.Fatalf("an old chat: %+v %v", file, err)
	}
	if _, err := store.Append(cardChat, core.ChatMessage{ID: "m", Role: core.RoleUser, Content: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "card-1.messages.json")); err != nil {
		t.Errorf("a card's chat is not at <card-id>.messages.json: %v", err)
	}
	for _, bad := range []string{"", "..", "a/b", `a\b`, "c:d"} {
		if _, err := store.Load(ChatRef{Kind: KindCard, ID: bad}); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("chat id %q: %v", bad, err)
		}
	}
	if empty, err := store.Load(ChatRef{Kind: KindCard, ID: "never"}); err != nil || empty.Messages == nil || len(empty.Messages) != 0 {
		t.Errorf("a chat nobody wrote to: %+v %v", empty, err)
	}
}

func TestClosingStopsEveryTurnAndRefusesNewOnes(t *testing.T) {
	engine, _ := newEngine(t)
	provider := &script{t: t, steps: []step{{deltas: []string{"Part"}, before: func(ctx context.Context) { <-ctx.Done() }}}}
	if _, err := engine.Start(cardChat, "Go", answering(provider, nil, false)); err != nil {
		t.Fatal(err)
	}
	engine.Close()
	saved, _ := engine.Store().Load(cardChat)
	if len(saved.Messages) != 2 || saved.Messages[1].Notice == nil || saved.Messages[1].Notice.Code != core.ChatNoticeStopped {
		t.Errorf("closing did not save the stopped turn: %+v", saved.Messages)
	}
	if _, err := engine.Start(cardChat, "Again", answering(provider, nil, false)); core.CodeOf(err) != core.ErrUnavailable {
		t.Errorf("starting on a closed engine: %v", err)
	}
}
