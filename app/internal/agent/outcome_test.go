package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

func TestRetryDelay(t *testing.T) {
	limited := Failure{RateLimited: true}
	for name, test := range map[string]struct {
		failure Failure
		backoff time.Duration
		count   int
		want    time.Duration
	}{
		"the default backoff":                  {Failure{}, 0, 1, 5 * time.Minute},
		"once more each time":                  {Failure{}, 2 * time.Minute, 3, 6 * time.Minute},
		"what the provider asked, and a tenth": {Failure{RateLimited: true, RetryAfter: 10 * time.Minute}, time.Minute, 1, 11 * time.Minute},
		"told nothing: a quarter hour":         {limited, time.Minute, 1, 15*time.Minute + 90*time.Second},
		"doubling":                             {limited, time.Minute, 3, 66 * time.Minute},
		"up to two hours":                      {limited, time.Minute, 9, 132 * time.Minute},
	} {
		if got := RetryDelay(test.failure, test.backoff, test.count); got != test.want {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestShouldNotifyAndBudgetSpent(t *testing.T) {
	if !ShouldNotify(RunFailure, []string{"failure"}) || ShouldNotify(RunSuccess, []string{"failure"}) || ShouldNotify(RunCancelled, []string{"cancelled", "success"}) {
		t.Error("ShouldNotify goes by the triggers asked for, and never for a cancelled run")
	}
	if BudgetLeft(3, 0) != 0 || BudgetLeft(1.5, 2) != 0.5 || BudgetLeft(3, 2) != 0 {
		t.Error("BudgetLeft")
	}
	if BudgetSpent(100, 0) || !BudgetSpent(2, 2) || BudgetSpent(1.99, 2) {
		t.Error("a budget of 0 is none; otherwise reaching it spends it")
	}
}

func finished(status string) core.AgentRun {
	return core.AgentRun{Status: status, StartedAt: noon.Add(-time.Minute)}
}

func TestFinishSchedulesTheNextRun(t *testing.T) {
	cfg := core.AgentConfig{Enabled: true, Status: core.AgentStatusRunning, Schedule: "1h", RunStartedAt: &noon, RetryCount: 2, Timezone: "UTC"}
	if Finish(&cfg, finished(RunSuccess), noon, Failure{}, 0.25) {
		t.Fatal("no budget, yet it was spent")
	}
	if cfg.Status != core.AgentStatusIdle || cfg.RunStartedAt != nil || !cfg.LastRunAt.Equal(noon) || !cfg.NextRunAt.Equal(at(13, 0)) || cfg.RetryCount != 0 || cfg.CostSpentUSD != 0.25 {
		t.Fatalf("got %+v", cfg)
	}
}

func TestFinishRetriesAFailedRunAndThenGivesUp(t *testing.T) {
	cfg := core.AgentConfig{Enabled: true, Schedule: "1d", MaxRetries: 1, RetryBackoffMins: 10, Timezone: "UTC"}
	Finish(&cfg, finished(RunFailure), noon, Failure{}, 0)
	if cfg.Status != core.AgentStatusIdle || cfg.RetryCount != 1 || !cfg.NextRunAt.Equal(at(12, 10)) {
		t.Fatalf("the first failure should wait for a retry: %+v", cfg)
	}
	Finish(&cfg, finished(RunFailure), at(12, 11), Failure{}, 0)
	if cfg.Status != core.AgentStatusFailed || !cfg.NextRunAt.Equal(at(12, 11).Add(24*time.Hour)) {
		t.Fatalf("out of retries, it goes back to its schedule as failed: %+v", cfg)
	}
}

func TestFinishKeepsAOneShotAgentOnWhileItRetries(t *testing.T) {
	cfg := core.AgentConfig{Enabled: true, Schedule: "1h", OneShot: true, MaxRetries: 2}
	Finish(&cfg, finished(RunFailure), noon, Failure{}, 0)
	if !cfg.Enabled || cfg.NextRunAt == nil {
		t.Fatalf("switched off with a retry to come: %+v", cfg)
	}
	Finish(&cfg, finished(RunSuccess), noon, Failure{}, 0)
	if cfg.Enabled || cfg.Status != core.AgentStatusDisabled || cfg.NextRunAt != nil {
		t.Fatalf("its one run done, it should be off: %+v", cfg)
	}
}

func TestFinishUsesUpAPinnedRunButKeepsOnePinnedMeanwhile(t *testing.T) {
	run := finished(RunSuccess)
	cfg := core.AgentConfig{Enabled: true, NextRunAt: ptr(run.StartedAt.Add(-time.Second))}
	Finish(&cfg, run, noon, Failure{}, 0)
	if cfg.NextRunAt != nil {
		t.Fatal("the time the run came from is still pinned")
	}
	later := noon.Add(time.Hour)
	cfg.NextRunAt = &later
	Finish(&cfg, run, noon, Failure{}, 0)
	if cfg.NextRunAt == nil || !cfg.NextRunAt.Equal(later) {
		t.Fatal("a time pinned during the run was dropped")
	}
}

func TestFinishSwitchesTheAgentOffAtItsBudget(t *testing.T) {
	cfg := core.AgentConfig{Enabled: true, Schedule: "1h", CostBudgetUSD: 1, CostSpentUSD: 0.9}
	if !Finish(&cfg, finished(RunSuccess), noon, Failure{}, 0.1) {
		t.Fatal("the budget was reached and nothing said so")
	}
	if cfg.Enabled || cfg.Status != core.AgentStatusDisabled || cfg.NextRunAt != nil {
		t.Fatalf("got %+v", cfg)
	}
}

func TestFinishLeavesAnAgentTheUserSwitchedOffAlone(t *testing.T) {
	cfg := core.AgentConfig{Enabled: false, Schedule: "1h", Goal: "kept"}
	Finish(&cfg, finished(RunSuccess), noon, Failure{}, 0)
	if cfg.Status != core.AgentStatusDisabled || cfg.NextRunAt != nil || cfg.Goal != "kept" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestGuardSkipsARepeatedCallWhateverOrderItsArgumentsCameIn(t *testing.T) {
	g := NewGuard()
	if _, repeated := g.Repeat("web_fetch", map[string]any{"url": "a", "n": 1}); repeated {
		t.Fatal("the first call is not a repeat")
	}
	if _, repeated := g.Repeat("web_fetch", map[string]any{"url": "b", "n": 1}); repeated {
		t.Fatal("other arguments make another call")
	}
	note, repeated := g.Repeat("web_fetch", map[string]any{"n": 1, "url": "a"})
	if !repeated || !strings.Contains(note, "already made this exact web_fetch call") {
		t.Fatalf("got %q, %v", note, repeated)
	}
}

func TestGuardStopsARunThatKeepsFailing(t *testing.T) {
	g := NewGuard()
	for range maxFailuresInARow - 1 {
		g.Record(true)
	}
	if g.StopReason() != "" {
		t.Fatal("stopped too soon")
	}
	g.Record(false)
	for range maxFailuresInARow {
		g.Record(true)
	}
	if !strings.Contains(g.StopReason(), "6 tool calls in a row failed") {
		t.Fatalf("got %q", g.StopReason())
	}

	g = NewGuard()
	for range maxFailures {
		g.Record(true)
		g.Record(false)
	}
	if !strings.Contains(g.StopReason(), "12 tool calls failed") {
		t.Fatalf("got %q", g.StopReason())
	}
}
