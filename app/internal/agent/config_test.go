package agent

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

func TestValidateReportsEveryProblemAtOnce(t *testing.T) {
	err := Validate(core.AgentConfig{
		Enabled: true, Schedule: "soon", Timezone: "Mars/Olympus", ActiveWindowStart: "9am",
		StartDate: &noon, EndDate: &noon, NotifyOn: []string{"maybe"}, NotifyChannel: "in-app,pigeon",
		MaxTurns: 101, MaxRetries: 11, MinIntervalMins: -1, CostBudgetUSD: -1,
	}, noon)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{
		"an enabled agent needs a goal", "schedule:", `timezone "Mars/Olympus"`, "both a start and an end", `"9am" is not HH:MM`,
		"end date must be after start date", `notify_on "maybe"`, `notify channel "pigeon"`, "max_turns must be at most 100",
		"max_retries must be at most 10", "min_interval_minutes must not be negative", "cost_budget_usd must not be negative",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	if err := Validate(core.AgentConfig{Enabled: true, Goal: "Watch", Schedule: "@daily", NotifyChannel: "system, email", ActiveWindowStart: "09:00", ActiveWindowEnd: "17:30"}, noon); err != nil {
		t.Errorf("good settings were refused: %v", err)
	}
}

func TestSettle(t *testing.T) {
	t.Run("switched off has no next run", func(t *testing.T) {
		cfg := core.AgentConfig{Schedule: "1h", Status: core.AgentStatusIdle, NextRunAt: &noon}
		Settle(&cfg, noon)
		if cfg.Status != core.AgentStatusDisabled || cfg.NextRunAt != nil {
			t.Fatalf("got %+v", cfg)
		}
	})
	t.Run("switched on is scheduled", func(t *testing.T) {
		cfg := core.AgentConfig{Enabled: true, Schedule: "1h", Status: core.AgentStatusDisabled}
		Settle(&cfg, noon)
		if cfg.Status != core.AgentStatusIdle || !cfg.NextRunAt.Equal(at(13, 0)) {
			t.Fatalf("got %+v", cfg)
		}
	})
	t.Run("with no schedule it waits to be asked", func(t *testing.T) {
		cfg := core.AgentConfig{Enabled: true, NextRunAt: &noon}
		Settle(&cfg, noon)
		if cfg.Status != core.AgentStatusIdle || cfg.NextRunAt != nil {
			t.Fatalf("got %+v", cfg)
		}
	})
	t.Run("a run under way stays under way", func(t *testing.T) {
		for _, enabled := range []bool{true, false} {
			cfg := core.AgentConfig{Enabled: enabled, Schedule: "1h", Status: core.AgentStatusRunning}
			Settle(&cfg, noon)
			if cfg.Status != core.AgentStatusRunning {
				t.Fatalf("enabled=%v: got %q", enabled, cfg.Status)
			}
		}
	})
	t.Run("a failed agent stays failed until it runs again", func(t *testing.T) {
		cfg := core.AgentConfig{Enabled: true, Schedule: "1h", Status: core.AgentStatusFailed}
		Settle(&cfg, noon)
		if cfg.Status != core.AgentStatusFailed {
			t.Fatalf("got %q", cfg.Status)
		}
	})
}

func TestMergeEditKeepsWhatOnlyARunWrites(t *testing.T) {
	disk := core.AgentConfig{Status: core.AgentStatusRunning, LastRunAt: &noon, RunStartedAt: &noon, RetryCount: 2, CostSpentUSD: 3, Goal: "old"}
	edited := core.AgentConfig{Status: core.AgentStatusIdle, Goal: "new", CostSpentUSD: 1, AllowedTools: []string{"read_card", "notify"}, LLM: "model:m1", LLMAccountID: "a", LLMModel: "m"}
	got := MergeEdit(disk, edited)
	if got.Goal != "new" || got.Status != core.AgentStatusRunning || got.LastRunAt != disk.LastRunAt || got.RunStartedAt != disk.RunStartedAt || got.RetryCount != 2 || got.CostSpentUSD != 3 {
		t.Fatalf("got %+v", got)
	}
	if !reflect.DeepEqual(got.AllowedTools, []string{"get_card", "notify"}) || got.LLMAccountID != "" || got.LLMModel != "" {
		t.Fatalf("old tool names and the old model pair should be gone: %+v", got)
	}
	edited.CostSpentUSD = 0
	if got := MergeEdit(disk, edited); got.CostSpentUSD != 0 {
		t.Fatal("a cost of 0 resets what the agent has cost")
	}
}

func TestMayUseWithholdsTheToolsThatStartOrChangeAgents(t *testing.T) {
	if MayUse("configure_card_agent") || MayUse("run_card_agent") || !MayUse("get_card_agent") || !MayUse("read_card") {
		t.Fatal("an agent may read agents, and never start or change them")
	}
}

func TestPatchFromArgsReadsOnlyWhatIsThere(t *testing.T) {
	p, err := PatchFromArgs(map[string]any{
		"enabled": true, "goal": "  Watch the feed ", "allowed_tools": []any{"read_card", " ", "notify"},
		"notify_channel": []any{"system"}, "max_turns": float64(40), "cost_budget_usd": 2.5,
		"start_date": "2026-03-05", "end_date": "", "next_run_at": "2026-03-04T15:00:00+10:00",
	}, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	cfg := core.AgentConfig{Schedule: "1h", EndDate: &noon, LLMAccountID: "kept", Timezone: "UTC"}
	if err := p.Save(&cfg, noon); err != nil {
		t.Fatal(err)
	}
	if !cfg.Enabled || cfg.Goal != "Watch the feed" || cfg.Schedule != "1h" || cfg.MaxTurns != 40 || cfg.CostBudgetUSD != 2.5 || cfg.NotifyChannel != "system" || cfg.LLMAccountID != "kept" {
		t.Fatalf("got %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.AllowedTools, []string{"get_card", "notify"}) {
		t.Fatalf("tools: %v", cfg.AllowedTools)
	}
	if cfg.EndDate != nil || !cfg.StartDate.Equal(time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("dates: start %v end %v", cfg.StartDate, cfg.EndDate)
	}
	if !cfg.NextRunAt.Equal(at(5, 0)) {
		t.Fatalf("the pinned run should win over the schedule's: %v", cfg.NextRunAt)
	}
	if (Patch{}).IsEmpty() == false || p.IsEmpty() {
		t.Fatal("IsEmpty")
	}
}

func TestPatchFromArgsSaysEverythingThatIsTheWrongKind(t *testing.T) {
	_, err := PatchFromArgs(map[string]any{"enabled": "yes", "goal": 3, "max_turns": 2.5, "allowed_tools": "notify", "start_date": "next week"}, time.UTC)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"enabled must be a boolean", "goal must be a string", "max_turns must be a whole number", "allowed_tools must be an array of strings", `start_date: "next week" is not a time`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}

func TestPatchSaveRefusesSettingsThatWouldNotRun(t *testing.T) {
	cfg := core.AgentConfig{Goal: "kept"}
	p := Patch{Enabled: ptr(true), Goal: ptr("")}
	if err := p.Save(&cfg, noon); err == nil || !strings.Contains(err.Error(), "needs a goal") {
		t.Fatalf("got %v", err)
	}
}

func TestSummaryAndWarnings(t *testing.T) {
	if got := Summary(core.AgentConfig{}); got != "Agent disabled — schedule: none (runs only when triggered), tools: none (it can only reply in text)" {
		t.Errorf("got %q", got)
	}
	if got := Summary(core.AgentConfig{Enabled: true, Schedule: "1h", AllowedTools: []string{"notify"}, NextRunAt: &noon}); got != "Agent enabled — schedule: 1h, tools: notify, next run: 2026-03-04T12:00:00Z" {
		t.Errorf("got %q", got)
	}
	if got := Warnings(core.AgentConfig{}, true); len(got) != 1 || !strings.Contains(got[0], "disabled") {
		t.Errorf("got %v", got)
	}
	got := strings.Join(Warnings(core.AgentConfig{Enabled: true, Schedule: "1h"}, false), "\n")
	for _, want := range []string{"no tools are allowed", "no AI model is set up", "no upcoming run"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if got := Warnings(core.AgentConfig{Enabled: true, AllowedTools: []string{"notify"}}, true); len(got) != 1 || !strings.Contains(got[0], "no schedule") {
		t.Errorf("got %v", got)
	} // An agent on a CLI needs no API model.
	if got := Warnings(core.AgentConfig{Enabled: true, AllowedTools: []string{"notify"}, LLM: "cli:antigravity"}, false); len(got) != 1 || !strings.Contains(got[0], "no schedule") {
		t.Errorf("on a CLI: %v", got)
	}
}
