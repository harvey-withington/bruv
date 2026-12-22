package agent

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// The tools only an agent has: about its own run, and the open web beyond
// reading it. Everything else an agent may be given is a board tool or a
// web tool, which chats have too.
const (
	ToolNotify      = "notify"
	ToolUpdateSelf  = "update_self"
	ToolHTTPRequest = "http_request"
)

// What an agent may be asked to tell the user about, and where besides
// the app, which always hears.
var (
	NotifyTriggers = []string{RunSuccess, RunFailure}
	NotifyChannels = []string{"system", "email", "webhook"}
)

// oldToolIDs are names tools had before agents used the board's own.
var oldToolIDs = map[string]string{"read_card": "get_card"}

// CanonicalTool is the name a tool goes by now.
func CanonicalTool(id string) string {
	if now, ok := oldToolIDs[id]; ok {
		return now
	}
	return id
}

// CanonicalTools is a list of tools by the names they go by now.
func CanonicalTools(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = CanonicalTool(id)
	}
	return out
}

// withheld are board tools no agent may be given: one that could start or
// change agents, itself included, could spend without limit. A person
// still has them, in chat and over MCP.
var withheld = map[string]bool{"configure_card_agent": true, "run_card_agent": true}

// MayUse reports whether an agent can be given a tool at all.
func MayUse(tool string) bool { return !withheld[CanonicalTool(tool)] }

var hhmmRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// Validate checks settings for what the scheduler would ignore or
// misread. Every problem is reported at once, so a model that set them
// can put them all right in one go.
func Validate(cfg core.AgentConfig, now time.Time) error {
	var errs []error
	fail := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if cfg.Enabled && strings.TrimSpace(cfg.Goal) == "" {
		fail("an enabled agent needs a goal")
	}
	if cfg.Schedule != "" {
		if _, err := Next(cfg.Schedule, now); err != nil {
			fail("schedule: %w", err)
		}
	}
	if cfg.Timezone != "" {
		if _, err := time.LoadLocation(cfg.Timezone); err != nil {
			fail("timezone %q is not an IANA zone name", cfg.Timezone)
		}
	}
	if (cfg.ActiveWindowStart == "") != (cfg.ActiveWindowEnd == "") {
		fail("active window needs both a start and an end (or neither)")
	}
	for _, hm := range []string{cfg.ActiveWindowStart, cfg.ActiveWindowEnd} {
		if hm != "" && !hhmmRe.MatchString(hm) {
			fail("active window time %q is not HH:MM (24-hour)", hm)
		}
	}
	if cfg.StartDate != nil && cfg.EndDate != nil && !cfg.EndDate.After(*cfg.StartDate) {
		fail("end date must be after start date")
	}
	for _, trigger := range cfg.NotifyOn {
		if !slices.Contains(NotifyTriggers, trigger) {
			fail("notify_on %q is not one of %v", trigger, NotifyTriggers)
		}
	}
	for _, channel := range strings.Split(cfg.NotifyChannel, ",") {
		if channel = strings.TrimSpace(channel); channel != "" && channel != "in-app" && !slices.Contains(NotifyChannels, channel) {
			fail("notify channel %q is not one of %v", channel, NotifyChannels)
		}
	}
	for _, limit := range []struct {
		name  string
		value int
	}{
		{"max_tokens_budget", cfg.MaxTokensBudget}, {"max_turns", cfg.MaxTurns}, {"min_interval_minutes", cfg.MinIntervalMins},
		{"max_retries", cfg.MaxRetries}, {"retry_backoff_minutes", cfg.RetryBackoffMins},
	} {
		if limit.value < 0 {
			fail("%s must not be negative", limit.name)
		}
	}
	if cfg.MaxTurns > core.MaxAgentMaxTurns {
		fail("max_turns must be at most %d", core.MaxAgentMaxTurns)
	}
	if cfg.MaxRetries > MaxRetriesLimit {
		fail("max_retries must be at most %d", MaxRetriesLimit)
	}
	if cfg.CostBudgetUSD < 0 {
		fail("cost_budget_usd must not be negative")
	}
	return errors.Join(errs...)
}

// Settle works out an agent's status and next run from whether it is
// switched on and its schedule, so every way of saving schedules an agent
// the same way. A run under way stays under way: only its end ends it.
func Settle(cfg *core.AgentConfig, now time.Time) {
	running := cfg.Status == core.AgentStatusRunning
	if !cfg.Enabled {
		if !running {
			cfg.Status = core.AgentStatusDisabled
		}
		cfg.NextRunAt = nil
		return
	}
	if cfg.Status == core.AgentStatusDisabled || cfg.Status == "" {
		cfg.Status = core.AgentStatusIdle
	}
	cfg.NextRunAt = nil
	if cfg.Schedule == "" {
		return // switched on with no schedule: it runs when asked to
	}
	if next, err := NextRun(cfg.Schedule, now, TimingOf(*cfg)); err == nil {
		cfg.NextRunAt = &next
	}
}

// MergeEdit is settings as an editor saved them, with what only a run
// writes taken from the settings on disk. The editor holds a copy read
// before any run since: taking its copy of those would fire a one-shot
// agent again, forget what it has cost and call a running agent idle. A
// cost of 0 over one already spent is the exception: the editor's "reset
// what it has cost".
func MergeEdit(disk, edited core.AgentConfig) core.AgentConfig {
	out := edited
	out.AllowedTools = CanonicalTools(edited.AllowedTools)
	out.Status, out.LastRunAt, out.RunStartedAt, out.RetryCount = disk.Status, disk.LastRunAt, disk.RunStartedAt, disk.RetryCount
	if edited.CostSpentUSD != 0 {
		out.CostSpentUSD = disk.CostSpentUSD
	}
	if out.LLM != "" {
		out.LLMAccountID, out.LLMModel = "", ""
	}
	return out
}

// Summary is an agent's settings in a line.
func Summary(cfg core.AgentConfig) string {
	state := "disabled"
	if cfg.Enabled {
		state = "enabled"
	}
	schedule := cfg.Schedule
	if schedule == "" {
		schedule = "none (runs only when triggered)"
	}
	tools := "none (it can only reply in text)"
	if len(cfg.AllowedTools) > 0 {
		tools = strings.Join(cfg.AllowedTools, ", ")
	}
	out := fmt.Sprintf("Agent %s — schedule: %s, tools: %s", state, schedule, tools)
	if cfg.NextRunAt != nil {
		out += ", next run: " + cfg.NextRunAt.Format(time.RFC3339)
	}
	return out
}

// Warnings says what would stop saved settings from running on their own,
// so whoever saved them hears it now and not from a scheduler that says
// nothing.
func Warnings(cfg core.AgentConfig, modelReady bool) []string {
	if !cfg.Enabled {
		return []string{"agent is disabled; set enabled=true for it to run on its schedule"}
	}
	var out []string
	if len(cfg.AllowedTools) == 0 {
		out = append(out, "no tools are allowed, so the agent can only reply in text; grant the tools its goal needs in allowed_tools")
	}
	if _, _, onCLI := llm.ModelRef(cfg.LLM).CLI(); !modelReady && !onCLI {
		out = append(out, "no AI model is set up in BRUV, so runs will fail until the user adds one in Settings")
	}
	switch {
	case cfg.Schedule == "":
		out = append(out, "no schedule: the agent runs only when triggered")
	case cfg.NextRunAt == nil:
		out = append(out, "schedule has no upcoming run (one-shot already ran, or the end date has passed)")
	}
	return out
}

// IsBlank reports whether settings are those of a card that has no agent
// to speak of: never switched on, told nothing, scheduled for nothing.
func IsBlank(cfg core.AgentConfig) bool {
	return !cfg.Enabled && cfg.Goal == "" && cfg.Schedule == ""
}
