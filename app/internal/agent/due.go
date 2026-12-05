package agent

import (
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Verdict is what the scheduler should do about an agent at a moment.
type Verdict int

const (
	// Wait: nothing to do yet.
	Wait Verdict = iota
	// Run: the agent is due.
	Run
	// Expire: the end date has passed; switch the agent off.
	Expire
	// Unstick: the settings say a run is under way but none is, and has
	// not been for long enough that a crash is the likelier story; put
	// the agent back to idle.
	Unstick
)

const (
	// DefaultMinInterval is the least time between two runs of an agent
	// that names none.
	DefaultMinInterval = 5 * time.Minute
	// StuckAfter is how long a run nobody is running may claim to be
	// under way before it is taken for a crash.
	StuckAfter = 10 * time.Minute
)

// Check decides what to do about an agent now. live says whether a run of
// it is really under way in this process.
func Check(cfg core.AgentConfig, now time.Time, live bool) Verdict {
	if !cfg.Enabled {
		return Wait
	}
	if cfg.Status == core.AgentStatusRunning {
		if !live && cfg.RunStartedAt != nil && now.Sub(*cfg.RunStartedAt) > StuckAfter {
			return Unstick
		}
		return Wait
	}
	if live || cfg.NextRunAt == nil {
		return Wait
	}
	least := time.Duration(cfg.MinIntervalMins) * time.Minute
	if least == 0 {
		least = DefaultMinInterval
	}
	if cfg.LastRunAt != nil && now.Sub(*cfg.LastRunAt) < least {
		return Wait
	}
	if cfg.StartDate != nil && now.Before(*cfg.StartDate) {
		return Wait
	}
	if cfg.EndDate != nil && now.After(*cfg.EndDate) {
		return Expire
	}
	if !TimingOf(cfg).InWindow(now) {
		return Wait
	}
	if cfg.NextRunAt.After(now) {
		return Wait
	}
	return Run
}
