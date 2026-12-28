package agent

import (
	"slices"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// How a run ended (core.AgentRun.Status).
const (
	RunSuccess   = "success"
	RunFailure   = "failure"
	RunCancelled = "cancelled"
)

// Defaults for the limits an agent leaves at 0.
const (
	DefaultTokenBudget  = 50000
	DefaultRetryBackoff = 5 * time.Minute
	// MaxRetriesLimit is the most retries an agent may ask for.
	MaxRetriesLimit = 10
)

// Failure is what is known about why a run failed, for deciding when to
// try again.
type Failure struct {
	// RateLimited: the provider asked callers to slow down.
	RateLimited bool
	// RetryAfter is how long it asked them to wait; 0 when it didn't say.
	RetryAfter time.Duration
}

// RetryDelay is how long to wait before the count-th retry (the first is
// 1). An ordinary failure waits the agent's backoff once more each time.
// A rate limit ignores the agent's backoff: it waits as long as the
// provider said, or, told nothing, a quarter of an hour doubling up to
// two hours. A tenth is added so agents limited together don't all come
// back together.
func RetryDelay(failure Failure, backoff time.Duration, count int) time.Duration {
	if !failure.RateLimited {
		if backoff <= 0 {
			backoff = DefaultRetryBackoff
		}
		return backoff * time.Duration(count)
	}
	wait := failure.RetryAfter
	if wait <= 0 {
		wait = 15 * time.Minute
		for i := 1; i < count && wait < 2*time.Hour; i++ {
			wait *= 2
		}
	}
	return wait + wait/10
}

// BudgetSpent reports whether what an agent has cost has reached its
// budget. A budget of 0 is none.
func BudgetSpent(spent, budget float64) bool {
	return budget > 0 && spent >= budget
}

// BudgetLeft is what of the budget a run may still spend; 0 is no limit.
// With the budget already spent it is 0 too: such a run, by hand, goes
// ahead, and its end switches the agent off (Finish).
func BudgetLeft(spent, budget float64) float64 {
	if budget <= 0 {
		return 0
	}
	return max(budget-spent, 0)
}

// ShouldNotify reports whether a run that ended with status is one the
// agent was asked to tell the user about.
func ShouldNotify(status string, notifyOn []string) bool {
	return (status == RunSuccess || status == RunFailure) && slices.Contains(notifyOn, status)
}

// Finish records a finished run on the agent's settings: its status, when
// it last ran and next will, how many times it has retried and what it
// has cost. Only these are touched, so what the user changed while the
// run was under way stays as they left it. It reports whether the cost
// reached the budget, which switches the agent off.
func Finish(cfg *core.AgentConfig, run core.AgentRun, finishedAt time.Time, failure Failure, cost float64) (budgetSpent bool) {
	failed := run.Status == RunFailure
	cfg.Status = core.AgentStatusIdle
	if failed {
		cfg.Status = core.AgentStatusFailed
	}

	// A retry owns the next run: the schedule must not overwrite it, and
	// an agent that runs once is not switched off while it has retries.
	retrying := false
	switch {
	case failed && cfg.MaxRetries > 0:
		cfg.RetryCount++
		if cfg.RetryCount <= cfg.MaxRetries {
			at := finishedAt.Add(RetryDelay(failure, time.Duration(cfg.RetryBackoffMins)*time.Minute, cfg.RetryCount))
			cfg.NextRunAt, cfg.Status, retrying = &at, core.AgentStatusIdle, true
		}
	case !failed:
		cfg.RetryCount = 0
	}

	cfg.RunStartedAt = nil
	cfg.LastRunAt = &finishedAt

	switch {
	case retrying:
	case cfg.Schedule != "":
		if next, err := NextRun(cfg.Schedule, finishedAt, TimingOf(*cfg)); err == nil {
			cfg.NextRunAt = &next
		} else {
			cfg.NextRunAt = nil
			if cfg.OneShot {
				cfg.Enabled = false
			}
		}
	case cfg.NextRunAt != nil && !cfg.NextRunAt.After(run.StartedAt):
		// No schedule, and the run came from a time pinned by hand (or a
		// retry): that time is used up. One pinned during the run stays.
		cfg.NextRunAt = nil
	}

	if cost > 0 {
		cfg.CostSpentUSD += cost
		if BudgetSpent(cfg.CostSpentUSD, cfg.CostBudgetUSD) {
			cfg.Enabled, budgetSpent = false, true
		}
	}

	// Switched off: by the above, or by the user during the run.
	if !cfg.Enabled {
		cfg.Status, cfg.NextRunAt = core.AgentStatusDisabled, nil
	}
	return budgetSpent
}
