package core

import "time"

// AgentStatus represents the current state of a card's agent.
type AgentStatus string

const (
	AgentStatusIdle     AgentStatus = "idle"
	AgentStatusRunning  AgentStatus = "running"
	AgentStatusFailed   AgentStatus = "failed"
	AgentStatusDisabled AgentStatus = "disabled"
)

// AgentConfig holds the agent configuration for a card.
// Persisted separately as cards/<card-uuid>.agent.json.
type AgentConfig struct {
	Enabled       bool        `json:"enabled"`
	Goal          string      `json:"goal"`
	Schedule      string      `json:"schedule"`
	AllowedTools  []string    `json:"allowed_tools"`
	Status        AgentStatus `json:"status"`
	NotifyOn      []string    `json:"notify_on,omitempty"`
	NotifyChannel string      `json:"notify_channel,omitempty"`
	// LLM is the agent's model choice (a model reference string:
	// "model:<id>" / "router:<id>"); empty = the agent_run task's
	// assignment. LLMAccountID / LLMModel are the pre-routing pair, still
	// honoured when LLM is empty and cleared by the agent editor on save.
	LLM               string     `json:"llm,omitempty"`
	LLMAccountID      string     `json:"llm_account_id,omitempty"`
	LLMModel          string     `json:"llm_model,omitempty"`
	LastRunAt         *time.Time `json:"last_run_at,omitempty"`
	NextRunAt         *time.Time `json:"next_run_at,omitempty"`
	MaxTokensBudget   int        `json:"max_tokens_budget,omitempty"`     // 0 = default (50000)
	MaxTurns          int        `json:"max_turns,omitempty"`             // 0 = default (DefaultAgentMaxTurns); model↔tool rounds per run
	RunStartedAt      *time.Time `json:"run_started_at,omitempty"`        // set when entering running state; used for stuck detection
	MinIntervalMins   int        `json:"min_interval_minutes,omitempty"`  // 0 = default (5); minimum minutes between runs
	MaxRetries        int        `json:"max_retries,omitempty"`           // 0 = no retry
	RetryCount        int        `json:"retry_count,omitempty"`           // current consecutive failure count
	RetryBackoffMins  int        `json:"retry_backoff_minutes,omitempty"` // 0 = default (5)
	CostBudgetUSD     float64    `json:"cost_budget_usd,omitempty"`
	CostSpentUSD      float64    `json:"cost_spent_usd,omitempty"`
	StartDate         *time.Time `json:"start_date,omitempty"`
	EndDate           *time.Time `json:"end_date,omitempty"`
	ActiveWindowStart string     `json:"active_window_start,omitempty"` // "09:00" format
	ActiveWindowEnd   string     `json:"active_window_end,omitempty"`   // "17:00" format
	OneShot           bool       `json:"one_shot,omitempty"`
	Timezone          string     `json:"timezone,omitempty"` // IANA timezone, empty = local
}

// Agent run turn limits: each turn is one model response plus the tool
// calls it made. The default leaves room for a multi-step goal to reach
// its report step.
const (
	DefaultAgentMaxTurns = 25
	MaxAgentMaxTurns     = 100
)

// AgentRun records a single execution of a card's agent.
type AgentRun struct {
	ID         string       `json:"id"`
	CardID     string       `json:"card_id"`
	StartedAt  time.Time    `json:"started_at"`
	FinishedAt *time.Time   `json:"finished_at,omitempty"`
	Status     string       `json:"status"`
	Summary    string       `json:"summary,omitempty"`
	ToolCalls  []ToolAction `json:"tool_calls,omitempty"`
	Error      string       `json:"error,omitempty"`
	TokensUsed int          `json:"tokens_used,omitempty"`
	// CostUSD is what the run cost, as priced when it ran; 0 on a run
	// recorded before runs kept it, which is then estimated from its tokens.
	CostUSD      float64 `json:"cost_usd,omitempty"`
	ModelUsed    string  `json:"model_used,omitempty"`
	ProviderUsed string  `json:"provider_used,omitempty"`
	// Route is the full model decision; ModelUsed/ProviderUsed stay for
	// cost roll-ups and runs recorded before routing existed.
	Route *RouteDecision `json:"route,omitempty"`
}

// AgentFile is the on-disk format for cards/<card-uuid>.agent.json.
type AgentFile struct {
	CardID string      `json:"card_id"`
	Config AgentConfig `json:"config"`
	Runs   []AgentRun  `json:"runs,omitempty"`
}
