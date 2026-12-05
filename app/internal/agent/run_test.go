package agent

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func agentCard() *core.Card {
	return &core.Card{ID: "c1", Title: "Watch the feed", Type: "agent", Blocks: []core.Block{
		{ID: "b1", Key: "status", Type: core.BlockSelect, Label: "Status", Value: "idle", Meta: map[string]any{"options": []any{"idle", "running", "success", "failed"}}},
		{ID: "b2", Key: "last_run", Type: core.BlockText, Label: "Last Run", Value: ""},
		{ID: "b3", Key: "last_run_at", Type: core.BlockDate, Label: "Last Run At", Value: "", Meta: map[string]any{"format": "date-time"}},
		{ID: "b4", Key: "findings", Type: core.BlockText, Label: "Findings", Value: "Nothing yet"},
		{ID: "b5", Key: "score", Type: core.BlockNumber, Label: "Score", Value: float64(3)},
		{ID: "b6", Type: core.BlockText, Label: "Notes", Value: "free"},
	}}
}

func value(card *core.Card, key string) any {
	for _, block := range card.Blocks {
		if block.Key == key {
			return block.Value
		}
	}
	return nil
}

func TestStampShowsARunOnItsCard(t *testing.T) {
	card := agentCard()
	if !Stamp(card, StartValues(), nil) || value(card, "status") != "running" {
		t.Fatalf("status: %v", value(card, "status"))
	}
	if Stamp(card, StartValues(), nil) {
		t.Fatal("stamping what is already there is not a change")
	}
	Stamp(card, FinalValues(core.AgentRun{Status: RunSuccess, Summary: "Found two posts."}, noon), SnapshotOf(card))
	if value(card, "status") != "success" || value(card, "last_run") != "Found two posts." || !strings.HasPrefix(value(card, "last_run_at").(string), "2026-03-04") {
		t.Fatalf("got %v / %v / %v", value(card, "status"), value(card, "last_run"), value(card, "last_run_at"))
	}
}

func TestStampLeavesWhatTheModelWroteDuringTheRun(t *testing.T) {
	card := agentCard()
	Stamp(card, StartValues(), nil)
	afterStart := SnapshotOf(card)
	card.Blocks[1].Value = "The model's own summary."
	Stamp(card, FinalValues(core.AgentRun{Status: RunFailure, Error: "ran out of turns", Summary: "Half done."}, noon), afterStart)
	if value(card, "last_run") != "The model's own summary." || value(card, "status") != "failed" {
		t.Fatalf("got %v / %v", value(card, "last_run"), value(card, "status"))
	}
}

func TestFinalValuesSayHowTheRunEnded(t *testing.T) {
	failed := FinalValues(core.AgentRun{Status: RunFailure, Error: "blocked", Summary: strings.Repeat("x", 700)}, noon)
	if failed["status"] != "failed" || failed["error"] != "blocked" || !strings.HasPrefix(failed["last_run"].(string), "Failed: blocked\n\nxxx") || len([]rune(failed["last_run"].(string))) != lastRunLimit+1 {
		t.Fatalf("got %v", failed)
	}
	cancelled := FinalValues(core.AgentRun{Status: RunCancelled}, noon)
	if cancelled["status"] != "idle" || cancelled["last_run"] != "Cancelled." {
		t.Fatalf("got %v", cancelled)
	}
}

func TestPromptTellsTheAgentItsGoalItsCardAndWhatToFillIn(t *testing.T) {
	prompt := Prompt(PromptContext{
		Now: noon, Card: *agentCard(), Config: core.AgentConfig{Goal: "Check the feed and notify me.", AllowedTools: []string{"create_card_type"}},
		UserContext: "I live in Brisbane.", VaultName: "Home", VaultDescription: "Everything.",
	})
	for _, want := range []string{
		"Today is 2026-03-04 (Wednesday).", "## Your Goal\n\nCheck the feed and notify me.", "## Card Types",
		"- **`last_run`** (type: `text`)", "- **`findings`** (type: `text`) — Append new findings", "- **`score`** (type: `number`) — This is a custom tracking field",
		"Title: Watch the feed\nCard id: c1\nType: agent", "- **Notes** (type: `text`, key: `(none — match by label)`)\n    current value: free",
		"## Vault: Home\nEverything.", "## User Context\nI live in Brisbane.", "- Current time: 2026-03-04 12:00:00 UTC",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("missing %q", want)
		}
	}
	// What every run stamps itself is not asked of the model.
	for _, never := range []string{"- **`status`**", "- **`last_run_at`**"} {
		if strings.Contains(prompt, never) {
			t.Errorf("%q should not be asked for", never)
		}
	}
	if plain := Prompt(PromptContext{Now: noon, Card: core.Card{Title: "Plain"}}); strings.Contains(plain, "MANDATORY") || strings.Contains(plain, "## Card Types") {
		t.Error("a card with no tracking fields is asked for none")
	}
}

// runs records which agents a scheduler ran, and holds each run open
// until released.
type runs struct {
	mu      sync.Mutex
	started []string
	release chan struct{}
	active  atomic.Int32
	most    atomic.Int32
}

func (r *runs) run(ctx context.Context, cardID string) {
	r.mu.Lock()
	r.started = append(r.started, cardID)
	r.mu.Unlock()
	now := r.active.Add(1)
	for {
		most := r.most.Load()
		if now <= most || r.most.CompareAndSwap(most, now) {
			break
		}
	}
	defer r.active.Add(-1)
	select {
	case <-r.release:
	case <-ctx.Done():
	}
}

func (r *runs) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.started)
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("never happened: %s", what)
}

func TestSchedulerRunsWhatIsDueOnceAndAFewAtATime(t *testing.T) {
	r := &runs{release: make(chan struct{})}
	due := []string{"a", "b", "c", "d", "e"}
	s := NewScheduler(func() []string { return due }, r.run)
	defer s.Stop()
	s.Tick()
	s.Tick() // still claimed: nothing is run twice
	eventually(t, "three runs under way", func() bool { return r.active.Load() == MaxConcurrent })
	if s.Claimed() != 5 || !s.IsClaimed("e") {
		t.Fatalf("claimed %d", s.Claimed())
	}
	if err := s.Trigger("a"); core.CodeOf(err) != core.ErrConflict {
		t.Fatalf("a second run of a claimed agent: %v", err)
	}
	close(r.release)
	eventually(t, "all five ran", func() bool { return r.count() == 5 && s.Claimed() == 0 })
	if r.most.Load() > MaxConcurrent {
		t.Fatalf("%d ran at once", r.most.Load())
	}
}

func TestSchedulerPausedHoldsScheduledRunsButNotOnesAskedFor(t *testing.T) {
	r := &runs{release: make(chan struct{})}
	s := NewScheduler(func() []string { return []string{"a"} }, r.run)
	defer s.Stop()
	s.SetPaused(true)
	s.Tick()
	if s.Claimed() != 0 || !s.Paused() {
		t.Fatal("a paused scheduler started a scheduled run")
	}
	if err := s.Trigger("b"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the run asked for started", func() bool { return r.count() == 1 })
	s.SetPaused(false)
	s.Tick()
	eventually(t, "the scheduled run started", func() bool { return r.count() == 2 })
}

func TestSchedulerCancelsARunWaitingOrUnderWay(t *testing.T) {
	r := &runs{release: make(chan struct{})}
	s := NewScheduler(func() []string { return nil }, r.run)
	defer s.Stop()
	for _, id := range []string{"a", "b", "c"} {
		_ = s.Trigger(id)
	}
	eventually(t, "three under way", func() bool { return r.active.Load() == 3 })
	_ = s.Trigger("waiting")
	if found, waiting := s.Cancel("waiting"); !found || !waiting {
		t.Fatalf("found %v waiting %v", found, waiting)
	}
	if found, waiting := s.Cancel("a"); !found || waiting {
		t.Fatalf("found %v waiting %v", found, waiting)
	}
	if found, _ := s.Cancel("nobody"); found {
		t.Fatal("found a run nobody asked for")
	}
	eventually(t, "both gone", func() bool { return s.Claimed() == 2 })
	if r.count() != 3 {
		t.Fatal("the cancelled run that was waiting started anyway")
	}
}

func TestSchedulerStopEndsEveryRunAndTakesNoMore(t *testing.T) {
	r := &runs{release: make(chan struct{})}
	s := NewScheduler(func() []string { return []string{"a"} }, r.run)
	s.Start(time.Hour)
	eventually(t, "the first tick ran it", func() bool { return r.active.Load() == 1 })
	s.Stop()
	if r.active.Load() != 0 || s.Claimed() != 0 {
		t.Fatal("Stop returned with a run under way")
	}
	if err := s.Trigger("b"); core.CodeOf(err) != core.ErrUnavailable {
		t.Fatalf("a run after Stop: %v", err)
	}
	s.Stop() // twice is fine
}
