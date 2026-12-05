package agent

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Patch changes some of an agent's settings: a nil field is left alone.
// For the dates a zero time clears the bound. What only a run writes
// (status, last run, retries, cost) is not here to be changed.
//
// The app's editor saves the settings whole (MergeEdit); a model names
// only what it wants changed, and comes through here.
type Patch struct {
	Enabled           *bool
	Goal              *string
	Schedule          *string
	AllowedTools      *[]string
	NotifyOn          *[]string
	NotifyChannels    *[]string
	LLM               *string // a model reference; "" is whatever agent runs are given
	MaxTokensBudget   *int
	MaxTurns          *int
	MinIntervalMins   *int
	MaxRetries        *int
	RetryBackoffMins  *int
	CostBudgetUSD     *float64
	StartDate         *time.Time
	EndDate           *time.Time
	ActiveWindowStart *string
	ActiveWindowEnd   *string
	OneShot           *bool
	Timezone          *string
	// NextRunAt pins the next run to a time in place of the schedule's.
	// It counts only while the agent is switched on.
	NextRunAt *time.Time
}

// IsEmpty reports whether the patch changes nothing.
func (p Patch) IsEmpty() bool { return p == Patch{} }

// Apply makes the patch's changes to cfg.
func (p Patch) Apply(cfg *core.AgentConfig) {
	set(&cfg.Enabled, p.Enabled)
	set(&cfg.Goal, p.Goal)
	set(&cfg.Schedule, p.Schedule)
	if p.AllowedTools != nil {
		cfg.AllowedTools = CanonicalTools(*p.AllowedTools)
	}
	set(&cfg.NotifyOn, p.NotifyOn)
	if p.NotifyChannels != nil {
		cfg.NotifyChannel = strings.Join(*p.NotifyChannels, ",")
	}
	if p.LLM != nil {
		// A choice made now replaces the account and model of before
		// routing, which would otherwise win again once it was cleared.
		cfg.LLM, cfg.LLMAccountID, cfg.LLMModel = *p.LLM, "", ""
	}
	set(&cfg.MaxTokensBudget, p.MaxTokensBudget)
	set(&cfg.MaxTurns, p.MaxTurns)
	set(&cfg.MinIntervalMins, p.MinIntervalMins)
	set(&cfg.MaxRetries, p.MaxRetries)
	set(&cfg.RetryBackoffMins, p.RetryBackoffMins)
	set(&cfg.CostBudgetUSD, p.CostBudgetUSD)
	setTime(&cfg.StartDate, p.StartDate)
	setTime(&cfg.EndDate, p.EndDate)
	set(&cfg.ActiveWindowStart, p.ActiveWindowStart)
	set(&cfg.ActiveWindowEnd, p.ActiveWindowEnd)
	set(&cfg.OneShot, p.OneShot)
	set(&cfg.Timezone, p.Timezone)
}

// Save is the whole of a patched save: the changes, the check, the
// status and next run that follow, and the pinned next run last so the
// schedule doesn't overwrite it.
func (p Patch) Save(cfg *core.AgentConfig, now time.Time) error {
	cfg.AllowedTools = CanonicalTools(cfg.AllowedTools)
	p.Apply(cfg)
	if err := Validate(*cfg, now); err != nil {
		return err
	}
	Settle(cfg, now)
	if p.NextRunAt != nil && !p.NextRunAt.IsZero() && cfg.Enabled {
		at := *p.NextRunAt
		cfg.NextRunAt = &at
	}
	return nil
}

func set[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}

func setTime(dst **time.Time, value *time.Time) {
	switch {
	case value == nil:
	case value.IsZero():
		*dst = nil
	default:
		at := *value
		*dst = &at
	}
}

// localLayouts are the ways a time may be written with no zone, the most
// exact first. Such a time is the server's local time.
var localLayouts = []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"}

// ParseTime reads a time a model wrote: RFC 3339, or with no zone, which
// is taken as local to loc.
func ParseTime(text string, loc *time.Location) (time.Time, error) {
	if at, err := time.Parse(time.RFC3339, text); err == nil {
		return at, nil
	}
	for _, layout := range localLayouts {
		if at, err := time.ParseInLocation(layout, text, loc); err == nil {
			return at, nil
		}
	}
	return time.Time{}, fmt.Errorf("%q is not a time (use RFC 3339, or YYYY-MM-DD[THH:MM] in the server's local time)", text)
}

// PatchFromArgs reads a patch from the arguments of a tool call. The keys
// are the settings' own JSON names; one that is there is applied, one
// that isn't is left alone. Values of the wrong kind are all reported
// together, not passed over.
func PatchFromArgs(a map[string]any, loc *time.Location) (Patch, error) {
	var p Patch
	var errs []error
	fail := func(key, want string) { errs = append(errs, fmt.Errorf("%s must be %s", key, want)) }

	boolean := func(key string) *bool {
		value, ok := a[key]
		if !ok {
			return nil
		}
		b, ok := value.(bool)
		if !ok {
			fail(key, "a boolean")
			return nil
		}
		return &b
	}
	text := func(key string) *string {
		value, ok := a[key]
		if !ok {
			return nil
		}
		s, ok := value.(string)
		if !ok {
			fail(key, "a string")
			return nil
		}
		s = strings.TrimSpace(s)
		return &s
	}
	number := func(key string) *float64 {
		value, ok := a[key]
		if !ok {
			return nil
		}
		switch n := value.(type) {
		case float64:
			return &n
		case int:
			f := float64(n)
			return &f
		}
		fail(key, "a number")
		return nil
	}
	whole := func(key string) *int {
		n := number(key)
		if n == nil {
			return nil
		}
		if *n != math.Trunc(*n) {
			fail(key, "a whole number")
			return nil
		}
		i := int(*n)
		return &i
	}
	texts := func(key string) *[]string {
		value, ok := a[key]
		if !ok {
			return nil
		}
		items, ok := value.([]any)
		if !ok {
			fail(key, "an array of strings")
			return nil
		}
		out := make([]string, 0, len(items))
		for _, item := range items {
			s, ok := item.(string)
			if !ok {
				fail(key, "an array of strings")
				return nil
			}
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return &out
	}
	// when reads a time; an empty string is the zero time, which clears.
	when := func(key string) *time.Time {
		s := text(key)
		if s == nil {
			return nil
		}
		if *s == "" {
			return &time.Time{}
		}
		at, err := ParseTime(*s, loc)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", key, err))
			return nil
		}
		return &at
	}

	p.Enabled = boolean("enabled")
	p.Goal = text("goal")
	p.Schedule = text("schedule")
	p.AllowedTools = texts("allowed_tools")
	p.NotifyOn = texts("notify_on")
	p.NotifyChannels = texts("notify_channel")
	p.LLM = text("llm")
	p.MaxTokensBudget = whole("max_tokens_budget")
	p.MaxTurns = whole("max_turns")
	p.MinIntervalMins = whole("min_interval_minutes")
	p.MaxRetries = whole("max_retries")
	p.RetryBackoffMins = whole("retry_backoff_minutes")
	p.CostBudgetUSD = number("cost_budget_usd")
	p.StartDate = when("start_date")
	p.EndDate = when("end_date")
	p.ActiveWindowStart = text("active_window_start")
	p.ActiveWindowEnd = text("active_window_end")
	p.OneShot = boolean("one_shot")
	p.Timezone = text("timezone")
	p.NextRunAt = when("next_run_at")
	return p, errors.Join(errs...)
}
