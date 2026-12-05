package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/agent"
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// agentKit is an agent's tools for a test: "retitle" renames a card,
// "notify" tells the user, "broken" always fails.
type agentKit struct{ req AgentToolsRequest }

func (k agentKit) Definitions() []llm.ToolDef {
	var defs []llm.ToolDef
	for _, name := range k.req.Allowed {
		defs = append(defs, llm.ToolDef{Name: name})
	}
	return defs
}
func (agentKit) IsWrite(string) bool { return false }
func (k agentKit) Call(_ context.Context, call llm.ToolCall) chat.ToolResult {
	result := chat.ToolResult{Text: "ok", Summary: "Did " + call.Name}
	switch call.Name {
	case "retitle":
		title, _ := call.Arguments["title"].(string)
		if _, _, err := k.req.Vault.EditCard(k.req.CardID, func(card *core.Card) error { card.Title = title; return nil }); err != nil {
			result = chat.ToolResult{Text: "error: " + err.Error(), IsError: true}
		}
	case "notify":
		k.req.Notify("Heads up", "Something happened")
	case "broken":
		result = chat.ToolResult{Text: "error: the site said no", IsError: true}
	}
	k.req.Guard.Record(result.IsError)
	return result
}
func (agentKit) Stage(llm.ToolCall) chat.Staging                    { return chat.Staging{} }
func (agentKit) Nudges([]llm.ToolCall, []core.PendingEdit) []string { return nil }

// withAgents sets the fixture's vault up to run agents on a scripted
// model with the test tools, every call costing a dollar.
func (f *fixture) withAgents(replies ...*llm.Response) *scriptedModel {
	model := &scriptedModel{replies: replies}
	host := f.api.v.agents
	host.web = nil
	host.kit = &AgentToolkit{
		Toolset: func(req AgentToolsRequest) chat.Toolset { return agentKit{req} },
		Options: func(*Tools) []AgentTool { return []AgentTool{{ID: "retitle", Group: "board", Writes: true}} },
	}
	host.selectModel = func(llm.SelectRequest) (*llm.Selection, error) {
		return &llm.Selection{Provider: model, Model: "test-model", Decision: core.RouteDecision{Model: "test-model", Provider: "test"}}, nil
	}
	host.price = func(*llm.Selection, llm.Usage) float64 { return 1 }
	return model
}

// agentCard makes a card of the agent type with an agent set up on it.
func (f *fixture) agentCard(t *testing.T, change func(*core.AgentConfig)) string {
	t.Helper()
	id := must(f.api.CreateCard(CardDraft{Title: "Watcher", Type: "agent", CategoryID: f.todo}))(t).ID
	cfg := core.AgentConfig{Enabled: true, Goal: "Watch the feed.", AllowedTools: []string{"retitle", "notify", "broken"}}
	if change != nil {
		change(&cfg)
	}
	must(f.api.UpdateCardAgent(id, cfg))(t)
	return id
}

// ran waits for an agent to have no run under way and count runs behind it.
func (f *fixture) ran(t *testing.T, cardID string, count int) CardAgent {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := must(f.api.GetCardAgent(cardID))(t)
		if !got.Running && len(got.Runs) >= count {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("the agent never finished run %d: %+v", count, got)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func fieldOf(t *testing.T, f *fixture, cardID, key string) any {
	t.Helper()
	for _, block := range must(f.api.GetCard(cardID))(t).Card.Blocks {
		if block.Key == key {
			return block.Value
		}
	}
	t.Fatalf("the card has no field %q", key)
	return nil
}

func TestACardHasNoAgentUntilOneIsSetUp(t *testing.T) {
	f := newFixture(t)
	f.withAgents()
	id := f.card(t, "Plain", f.todo)
	before := must(f.api.GetCardAgent(id))(t)
	if before.Exists || before.Config.Enabled || before.Running || before.Runs == nil || before.Config.Status != core.AgentStatusDisabled {
		t.Fatalf("a plain card's agent = %+v", before)
	}
	if list := must(f.api.ListAgents())(t); len(list) != 0 {
		t.Fatalf("agents = %+v", list)
	}
	f.topics()

	saved := must(f.api.UpdateCardAgent(id, core.AgentConfig{Enabled: true, Goal: "Watch.", Schedule: "1h", AllowedTools: []string{"read_card"}, Status: core.AgentStatusRunning, RetryCount: 9}))(t)
	if !saved.Exists || saved.Config.Status != core.AgentStatusIdle || saved.Config.NextRunAt == nil || saved.Config.RetryCount != 0 || saved.Config.AllowedTools[0] != "get_card" {
		t.Fatalf("saved = %+v", saved.Config)
	}
	same(t, f.topics(), TopicAgentChanged)
	if list := must(f.api.ListAgents())(t); len(list) != 1 || list[0].CardTitle != "Plain" || list[0].LastRun != nil {
		t.Fatalf("agents = %+v", list)
	}

	_, err := f.api.UpdateCardAgent(id, core.AgentConfig{Enabled: true, Schedule: "whenever"})
	if core.CodeOf(err) != core.ErrInvalid || !strings.Contains(err.Error(), "needs a goal") || !strings.Contains(err.Error(), "schedule") {
		t.Fatalf("bad settings: %v", err)
	}
	if _, err := f.api.GetCardAgent("nope"); core.CodeOf(err) != core.ErrNotFound {
		t.Fatalf("no such card: %v", err)
	}

	ok(t, f.api.DeleteCardAgent(id))
	if got := must(f.api.GetCardAgent(id))(t); got.Exists {
		t.Fatal("the agent is still there")
	}
}

func TestARunPursuesTheGoalAndIsRecorded(t *testing.T) {
	f := newFixture(t)
	model := f.withAgents(toolCall("retitle", map[string]any{"title": "Watched"}), text("Renamed the card."))
	id := f.agentCard(t, nil)
	f.topics()

	ok(t, f.api.CreateAgentRun(id))
	done := f.ran(t, id, 1)

	run := done.Runs[0]
	if run.Status != agent.RunSuccess || run.Summary != "Renamed the card." || run.Error != "" || run.ModelUsed != "test-model" || run.ProviderUsed != "test" || run.CostUSD != 1 || run.TokensUsed != 25 || run.FinishedAt == nil {
		t.Fatalf("the run = %+v", run)
	}
	if len(run.ToolCalls) != 1 || run.ToolCalls[0].Tool != "retitle" || run.ToolCalls[0].Result != "Did retitle" {
		t.Errorf("tool calls = %+v", run.ToolCalls)
	}
	cfg := done.Config
	if cfg.Status != core.AgentStatusIdle || cfg.LastRunAt == nil || cfg.RunStartedAt != nil || cfg.CostSpentUSD != 1 || cfg.NextRunAt != nil {
		t.Errorf("settings after the run = %+v", cfg)
	}
	// The model was told its goal and its card, and offered its tools.
	first := model.requests()[0]
	if !strings.Contains(first.System, "## Your Goal\n\nWatch the feed.") || !strings.Contains(first.System, "Title: Watcher") || first.Messages[0].Content != "Watch the feed." || len(first.Tools) != 3 {
		t.Errorf("the first call = %+v", first)
	}
	// The card shows the run, and the change is the model's.
	if fieldOf(t, f, id, "status") != "success" || fieldOf(t, f, id, "last_run") != "Renamed the card." || fieldOf(t, f, id, "last_run_at") == "" {
		t.Errorf("the card's fields: %v / %v / %v", fieldOf(t, f, id, "status"), fieldOf(t, f, id, "last_run"), fieldOf(t, f, id, "last_run_at"))
	}
	if card := must(f.api.GetCard(id))(t).Card; card.Title != "Watched" {
		t.Errorf("title = %q", card.Title)
	}
	activity := must(f.api.ListActivity(1))(t)
	if len(activity) != 1 || activity[0].ActorType != core.ActorLLM || activity[0].Actor != "test-model" {
		t.Errorf("the change was logged as %+v", activity)
	}
	if topics := strings.Join(f.topics(), " "); strings.Count(topics, TopicAgentChanged) < 3 || !strings.Contains(topics, TopicCardUpdated) {
		t.Errorf("the feed heard %q", topics)
	}

	if list := must(f.api.ListAgents())(t); list[0].LastRun == nil || list[0].LastRun.ID != run.ID {
		t.Errorf("agents = %+v", list)
	}
	if runs := must(f.api.ListAgentRuns(0))(t); len(runs) != 1 || runs[0].CardTitle != "Watched" || runs[0].CardID != id {
		t.Errorf("every run = %+v", runs)
	}
	stats := must(f.api.GetAgentStats())(t)
	if stats.Agents != 1 || stats.Enabled != 1 || stats.Runs != 1 || stats.Succeeded != 1 || stats.Tokens != 25 || stats.CostUSD != 1 || stats.CostToday != 1 || len(stats.CostByModel) != 1 || stats.CostByModel[0].Model != "test-model" {
		t.Errorf("stats = %+v", stats)
	}

	ok(t, f.api.DeleteAgentHistory(id))
	if got := must(f.api.GetCardAgent(id))(t); len(got.Runs) != 0 || !got.Exists {
		t.Errorf("after clearing: %+v", got)
	}
}

func TestARunThatDoesNotFinishIsAFailureAndIsRetried(t *testing.T) {
	f := newFixture(t)
	f.withAgents(toolCall("retitle", map[string]any{"title": "One"}), toolCall("retitle", map[string]any{"title": "Two"}), text("I renamed it twice and ran out of turns."))
	id := f.agentCard(t, func(cfg *core.AgentConfig) {
		cfg.MaxTurns, cfg.MaxRetries, cfg.NotifyOn, cfg.NotifyChannel = 2, 1, []string{"failure"}, "system"
	})
	ok(t, f.api.CreateAgentRun(id))
	done := f.ran(t, id, 1)

	run := done.Runs[0]
	if run.Status != agent.RunFailure || !strings.Contains(run.Error, "ran out of turns (2)") || run.Summary != "I renamed it twice and ran out of turns." {
		t.Fatalf("the run = %+v", run)
	}
	if done.Config.Status != core.AgentStatusIdle || done.Config.RetryCount != 1 || done.Config.NextRunAt == nil {
		t.Errorf("a retry should be waiting: %+v", done.Config)
	}
	if fieldOf(t, f, id, "status") != "failed" || !strings.HasPrefix(fieldOf(t, f, id, "last_run").(string), "Failed: ran out of turns") {
		t.Errorf("the card's fields: %v / %v", fieldOf(t, f, id, "status"), fieldOf(t, f, id, "last_run"))
	}
	notes := must(f.svc.Server().ListNotifications())(t)
	if len(notes) != 1 || notes[0].Source != sourceAgent || notes[0].Title != "Agent failure: Two" || notes[0].CardID != id || notes[0].RepoID != f.repoID {
		t.Errorf("notifications = %+v", notes)
	}
}

func TestARunThatKeepsFailingIsStoppedBeforeItSpendsItsBudget(t *testing.T) {
	f := newFixture(t)
	var replies []*llm.Response
	for i := range 6 {
		replies = append(replies, toolCall("broken", map[string]any{"try": i}))
	}
	model := f.withAgents(replies...)
	id := f.agentCard(t, nil)
	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || !strings.Contains(run.Error, "6 tool calls in a row failed") || len(model.requests()) != 6 {
		t.Fatalf("the run = %+v after %d calls", run, len(model.requests()))
	}
}

func TestTheAgentsOwnBudgetsEndARunAndSwitchItOff(t *testing.T) {
	f := newFixture(t)
	spend := &llm.Response{ToolCalls: []llm.ToolCall{{ID: "c", Name: "retitle", Arguments: map[string]any{"title": "x"}}}, StopReason: llm.StopToolUse, Usage: &llm.Usage{TotalTokens: 600}}
	f.withAgents(spend)
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.MaxTokensBudget, cfg.CostBudgetUSD, cfg.Schedule = 500, 1, "1h" })
	ok(t, f.api.CreateAgentRun(id))
	done := f.ran(t, id, 1)
	if run := done.Runs[0]; run.Status != agent.RunFailure || !strings.Contains(run.Error, "used its token budget (500)") {
		t.Fatalf("the run = %+v", run)
	}
	if done.Config.Enabled || done.Config.Status != core.AgentStatusDisabled || done.Config.NextRunAt != nil {
		t.Errorf("the cost budget should have switched it off: %+v", done.Config)
	}
	notes := must(f.svc.Server().ListNotifications())(t)
	if len(notes) != 1 || notes[0].Source != sourceBudget || !strings.Contains(notes[0].Body, "exceeded budget $1.00") {
		t.Errorf("notifications = %+v", notes)
	}
	if err := f.api.CreateAgentRun(id); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a switched-off agent ran: %v", err)
	}
}

func TestStoppingARunRecordsItCancelledAndTellsNobodyItFailed(t *testing.T) {
	f := newFixture(t)
	model := f.withAgents()
	model.hold = make(chan struct{})
	id := f.agentCard(t, func(cfg *core.AgentConfig) {
		cfg.NotifyOn, cfg.NotifyChannel, cfg.MaxRetries = []string{"failure", "success"}, "system", 3
	})
	ok(t, f.api.CreateAgentRun(id))
	if err := f.api.CreateAgentRun(id); core.CodeOf(err) != core.ErrConflict {
		t.Fatalf("a second run at once: %v", err)
	}
	for len(model.requests()) == 0 {
		time.Sleep(time.Millisecond)
	}
	if got := must(f.api.GetCardAgent(id))(t); !got.Running || got.Config.Status != core.AgentStatusRunning || fieldOf(t, f, id, "status") != "running" {
		t.Fatalf("while running: %+v", got)
	}
	if state := must(f.api.GetAgentScheduler())(t); state.Running != 1 || state.Paused {
		t.Errorf("scheduler = %+v", state)
	}

	if stopped := must(f.api.DeleteAgentRun(id))(t); !stopped {
		t.Fatal("nothing to stop")
	}
	done := f.ran(t, id, 1)
	if run := done.Runs[0]; run.Status != agent.RunCancelled {
		t.Fatalf("the run = %+v", run)
	}
	if done.Config.Status != core.AgentStatusIdle || done.Config.RetryCount != 0 || fieldOf(t, f, id, "status") != "idle" {
		t.Errorf("after stopping: %+v", done.Config)
	}
	if notes := must(f.svc.Server().ListNotifications())(t); len(notes) != 0 {
		t.Errorf("notifications = %+v", notes)
	}
	if stopped := must(f.api.DeleteAgentRun(id))(t); stopped {
		t.Error("stopped a run that wasn't there")
	}
}

func TestTheNotifyToolReachesTheUser(t *testing.T) {
	f := newFixture(t)
	f.withAgents(toolCall("notify", nil), text("Told you."))
	id := f.agentCard(t, nil)
	ok(t, f.api.CreateAgentRun(id))
	f.ran(t, id, 1)
	notes := must(f.svc.Server().ListNotifications())(t)
	if len(notes) != 1 || notes[0].Title != "Heads up" || notes[0].Source != sourceAgent || notes[0].CardTitle != "Watcher" {
		t.Errorf("notifications = %+v", notes)
	}
}

func TestAnAgentRunsWhenItsScheduleSaysUnlessPaused(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	f.svc.setClock(func() time.Time { return now })
	f.withAgents(text("Looked."), text("Looked again."))
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.Schedule = "1h" })
	host := f.api.v.agents

	host.sched.Tick()
	if got := must(f.api.GetCardAgent(id))(t); got.Running || len(got.Runs) != 0 {
		t.Fatal("it ran before it was due")
	}
	now = now.Add(61 * time.Minute)
	if state := must(f.api.UpdateAgentScheduler(true))(t); !state.Paused {
		t.Fatalf("scheduler = %+v", state)
	}
	host.sched.Tick()
	if got := must(f.api.GetCardAgent(id))(t); got.Running || len(got.Runs) != 0 {
		t.Fatal("it ran while paused")
	}
	must(f.api.UpdateAgentScheduler(false))(t) // letting go looks at once
	done := f.ran(t, id, 1)
	if done.Config.NextRunAt == nil || !done.Config.NextRunAt.Equal(now.Add(time.Hour)) {
		t.Errorf("next run = %v", done.Config.NextRunAt)
	}

	// Past its end date it is switched off, not run.
	must(f.api.UpdateCardAgent(id, func() core.AgentConfig {
		cfg := done.Config
		cfg.EndDate = ptr(now.Add(30 * time.Minute))
		cfg.NextRunAt = nil
		return cfg
	}()))(t)
	ok(t, f.api.v.repo.SaveAgentConfig(id, func() core.AgentConfig {
		cfg := must(f.api.GetCardAgent(id))(t).Config
		cfg.NextRunAt, cfg.LastRunAt = ptr(now), nil
		return cfg
	}()))
	now = now.Add(2 * time.Hour)
	host.sched.Tick()
	if got := must(f.api.GetCardAgent(id))(t); got.Config.Enabled || got.Config.Status != core.AgentStatusDisabled || len(got.Runs) != 1 {
		t.Errorf("past its end date: %+v", got.Config)
	}
}

func TestAnAgentLeftRunningByACrashIsPutRight(t *testing.T) {
	f := newFixture(t)
	f.withAgents()
	id := f.agentCard(t, nil)
	stuck := must(f.api.GetCardAgent(id))(t).Config
	stuck.Status, stuck.RunStartedAt = core.AgentStatusRunning, ptr(time.Now().Add(-time.Hour))
	ok(t, f.api.v.repo.SaveAgentConfig(id, stuck))

	f.api.v.agents.sched.Tick()
	if got := must(f.api.GetCardAgent(id))(t); got.Config.Status != core.AgentStatusIdle || got.Config.RunStartedAt != nil {
		t.Fatalf("after a look: %+v", got.Config)
	}

	ok(t, f.api.v.repo.SaveAgentConfig(id, stuck))
	if stopped := must(f.api.DeleteAgentRun(id))(t); !stopped {
		t.Fatal("Stop should put a stuck agent right too")
	}
	if got := must(f.api.GetCardAgent(id))(t); got.Config.Status != core.AgentStatusIdle {
		t.Fatalf("after Stop: %+v", got.Config)
	}
}

func TestAnAgentGoesWithItsCard(t *testing.T) {
	f := newFixture(t)
	f.withAgents(text("Done."))
	id := f.agentCard(t, nil)
	ok(t, f.api.CreateAgentRun(id))
	f.ran(t, id, 1)
	ok(t, f.api.DeleteCard(id))
	if ids := must(f.api.v.repo.ListAgentCardIDs())(t); len(ids) != 0 {
		t.Errorf("agent files left: %v", ids)
	}
	if runs := must(f.api.v.repo.ListAgentRuns(id))(t); len(runs) != 0 {
		t.Errorf("run history left: %+v", runs)
	}
	if err := f.api.CreateAgentRun(id); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a run for a card that is gone: %v", err)
	}
}

func TestAgentOptionsAndSchedulePreview(t *testing.T) {
	f := newFixture(t)
	f.withAgents()
	options := must(f.api.GetAgentOptions())(t)
	if len(options.Tools) != 1 || options.Tools[0].ID != "retitle" || len(options.NotifyOn) != 2 || len(options.NotifyChannels) != 3 {
		t.Errorf("options = %+v", options)
	}
	now := time.Date(2026, 3, 4, 12, 0, 0, 0, time.UTC)
	f.svc.setClock(func() time.Time { return now })
	runs := must(f.api.ListAgentScheduleRuns(SchedulePreview{Schedule: "2h", EndDate: ptr(now.Add(5 * time.Hour)), Timezone: "UTC"}))(t)
	if len(runs) != 2 || !runs[0].Equal(now.Add(2*time.Hour)) {
		t.Errorf("runs = %v", runs)
	}
	if _, err := f.api.ListAgentScheduleRuns(SchedulePreview{Schedule: "whenever"}); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a schedule that isn't one: %v", err)
	}
}

func TestOpenVaultsOpensEveryVaultThatIsOn(t *testing.T) {
	f := newFixture(t)
	off := must(f.svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "off"), Name: "Off"}))(t)
	must(f.svc.Server().UpdateRepo(off.ID, RepoEdit{Disabled: ptr(true)}))(t)
	f.svc.mu.Lock()
	for id, v := range f.svc.vaults {
		f.svc.closeVault(id, v)
	}
	f.svc.mu.Unlock()

	f.svc.OpenVaults()

	f.svc.mu.Lock()
	defer f.svc.mu.Unlock()
	if len(f.svc.vaults) != 1 || f.svc.vaults[off.ID] != nil {
		t.Errorf("%d vaults open, want the one that is on", len(f.svc.vaults))
	}
}
