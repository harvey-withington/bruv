package llm

import (
	"strings"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// AIMode is what the AI may do with what it proposes.
type AIMode string

const (
	AIModeEdit    AIMode = "edit"    // change cards directly
	AIModeSuggest AIMode = "suggest" // stage changes for the user to accept
	AIModeChat    AIMode = "chat"    // talk only
)

// Confidence is how sure a suggestion must be to be shown.
type Confidence string

const (
	ConfidenceAny    Confidence = ""
	ConfidenceLow    Confidence = "low"
	ConfidenceMedium Confidence = "medium"
	ConfidenceHigh   Confidence = "high"
)

var confidenceRank = map[Confidence]int{ConfidenceAny: 0, ConfidenceLow: 1, ConfidenceMedium: 2, ConfidenceHigh: 3}

// Meets reports whether a suggestion this sure passes the minimum. No
// minimum, or one that isn't a level, passes everything.
func (c Confidence) Meets(minimum Confidence) bool {
	return confidenceRank[c] >= confidenceRank[minimum]
}

// BudgetMode is what happens when a chat turn's output passes its budget.
type BudgetMode string

const (
	BudgetWarn BudgetMode = "warn" // finish, then say so
	BudgetHard BudgetMode = "hard" // cut the reply off at the budget
	BudgetOff  BudgetMode = "off"  // no budget
)

// PromptCacheTTL is how long a provider keeps a chat's prompt cached
// after its last use. The long one survives long pauses but costs more
// to write.
type PromptCacheTTL string

const (
	PromptCacheShort PromptCacheTTL = "5m"
	PromptCacheLong  PromptCacheTTL = "1h"
)

const (
	// DefaultChatBudgetTokens leaves a thinking model room to think and
	// still write a long answer.
	DefaultChatBudgetTokens = 16000
	// MaxChatOutputTokens is the most one chat call may generate: the
	// cap under the warn and off modes, and the largest budget allowed.
	MaxChatOutputTokens = 64000
)

// LLMConfig is how the AI behaves, whichever model serves it
// (llm_config.json). The name is the contract's: it is LLMConfig in the
// generated TypeScript, as the types beside it are.
type LLMConfig struct {
	// Context is the user's own text, put into every system prompt.
	Context          string         `json:"context"`
	AIMode           AIMode         `json:"ai_mode"`
	MinConfidence    Confidence     `json:"min_confidence"`
	ChatBudgetMode   BudgetMode     `json:"chat_budget_mode"`
	ChatBudgetTokens int            `json:"chat_budget_tokens"`
	PromptCache      PromptCacheTTL `json:"prompt_cache"`
	// ChatEngine is what chats run on for devices that have no UNCLI of
	// their own (phones, browsers): BRUV's own engine, or this server's
	// UNCLI, whose CLIs' one sign-in they then all share (decision 0011).
	ChatEngine ChatEngine `json:"chat_engine"`
	// UncliRunsOn is the CLI and model those devices' new chats open on,
	// on this server's UNCLI.
	UncliRunsOn UncliRunsOn `json:"uncli_runs_on"`
	// UncliProjectRunsOn is the same for project chats, when they have a
	// choice of their own; blank: as card chats, UncliRunsOn.
	UncliProjectRunsOn UncliRunsOn `json:"uncli_project_runs_on"`
	// UncliCarryOn has those devices' chats that a restart cut off carry on
	// by themselves, each a turn of its CLI's.
	UncliCarryOn bool `json:"uncli_carry_on"`
	// AgentsOnCLI lets an agent be set to run on one of this server's
	// CLIs, through its UNCLI, instead of an API key: off, an agent set to
	// one doesn't run.
	AgentsOnCLI bool `json:"agents_on_cli"`
}

// LLMConfigEdit changes the AI's behaviour. Nil fields are left alone.
type LLMConfigEdit struct {
	Context            *string         `json:"context,omitempty"`
	AIMode             *AIMode         `json:"ai_mode,omitempty"`
	MinConfidence      *Confidence     `json:"min_confidence,omitempty"`
	ChatBudgetMode     *BudgetMode     `json:"chat_budget_mode,omitempty"`
	ChatBudgetTokens   *int            `json:"chat_budget_tokens,omitempty"`
	PromptCache        *PromptCacheTTL `json:"prompt_cache,omitempty"`
	ChatEngine         *ChatEngine     `json:"chat_engine,omitempty"`
	UncliRunsOn        *UncliRunsOn    `json:"uncli_runs_on,omitempty"`
	UncliProjectRunsOn *UncliRunsOn    `json:"uncli_project_runs_on,omitempty"`
	UncliCarryOn       *bool           `json:"uncli_carry_on,omitempty"`
	AgentsOnCLI        *bool           `json:"agents_on_cli,omitempty"`
}

// DefaultConfig is the behaviour of an AI nobody has configured.
func DefaultConfig() LLMConfig {
	return LLMConfig{
		AIMode:           AIModeEdit,
		ChatBudgetMode:   BudgetWarn,
		ChatBudgetTokens: DefaultChatBudgetTokens,
		PromptCache:      PromptCacheShort,
		ChatEngine:       EngineBuiltin,
	}
}

// tidy repairs what an older or hand-edited file can hold: every field
// ends as a value the rest of BRUV understands.
func (c *LLMConfig) tidy() {
	if c.AIMode != AIModeSuggest && c.AIMode != AIModeChat {
		c.AIMode = AIModeEdit
	}
	if _, ok := confidenceRank[c.MinConfidence]; !ok {
		c.MinConfidence = ConfidenceAny
	}
	if c.ChatBudgetMode != BudgetHard && c.ChatBudgetMode != BudgetOff {
		c.ChatBudgetMode = BudgetWarn
	}
	if c.ChatBudgetTokens <= 0 {
		c.ChatBudgetTokens = DefaultChatBudgetTokens
	}
	c.ChatBudgetTokens = min(c.ChatBudgetTokens, MaxChatOutputTokens)
	if c.PromptCache != PromptCacheLong {
		c.PromptCache = PromptCacheShort
	}
	if c.ChatEngine != EngineUncli {
		c.ChatEngine = EngineBuiltin
	}
}

// apply writes an edit onto the config, or refuses a value it can't use.
func (c *LLMConfig) apply(edit LLMConfigEdit) error {
	if edit.Context != nil {
		c.Context = strings.TrimSpace(*edit.Context)
	}
	if edit.AIMode != nil {
		switch *edit.AIMode {
		case AIModeEdit, AIModeSuggest, AIModeChat:
			c.AIMode = *edit.AIMode
		default:
			return core.Errorf(core.ErrInvalid, "%q is not an AI mode: use edit, suggest or chat", *edit.AIMode)
		}
	}
	if edit.MinConfidence != nil {
		if _, ok := confidenceRank[*edit.MinConfidence]; !ok {
			return core.Errorf(core.ErrInvalid, "%q is not a confidence: use high, medium, low or nothing", *edit.MinConfidence)
		}
		c.MinConfidence = *edit.MinConfidence
	}
	if edit.ChatBudgetMode != nil {
		switch *edit.ChatBudgetMode {
		case BudgetWarn, BudgetHard, BudgetOff:
			c.ChatBudgetMode = *edit.ChatBudgetMode
		default:
			return core.Errorf(core.ErrInvalid, "%q is not a budget mode: use warn, hard or off", *edit.ChatBudgetMode)
		}
	}
	if edit.ChatBudgetTokens != nil {
		if *edit.ChatBudgetTokens < 1 || *edit.ChatBudgetTokens > MaxChatOutputTokens {
			return core.Errorf(core.ErrInvalid, "a chat budget is between 1 and %d tokens", MaxChatOutputTokens)
		}
		c.ChatBudgetTokens = *edit.ChatBudgetTokens
	}
	if edit.PromptCache != nil {
		switch *edit.PromptCache {
		case PromptCacheShort, PromptCacheLong:
			c.PromptCache = *edit.PromptCache
		default:
			return core.Errorf(core.ErrInvalid, "%q is not a prompt cache time: use 5m or 1h", *edit.PromptCache)
		}
	}
	if edit.ChatEngine != nil {
		switch *edit.ChatEngine {
		case EngineBuiltin, EngineUncli:
			c.ChatEngine = *edit.ChatEngine
		default:
			return core.Errorf(core.ErrInvalid, "%q is not a chat engine: use builtin or uncli", *edit.ChatEngine)
		}
	}
	if edit.UncliRunsOn != nil {
		c.UncliRunsOn = edit.UncliRunsOn.tidy()
	}
	if edit.UncliProjectRunsOn != nil {
		c.UncliProjectRunsOn = edit.UncliProjectRunsOn.tidy()
	}
	if edit.UncliCarryOn != nil {
		c.UncliCarryOn = *edit.UncliCarryOn
	}
	if edit.AgentsOnCLI != nil {
		c.AgentsOnCLI = *edit.AgentsOnCLI
	}
	return nil
}

// legacyConfig is the part of llm_config.json from before accounts: one
// provider, written into the config itself. It is still read, never
// written, and never leaves this package: it may hold an API key.
type legacyConfig struct {
	Provider         ProviderKind `json:"provider"`
	Model            string       `json:"model"`
	APIKey           string       `json:"api_key"`
	BaseURL          string       `json:"base_url"`
	DefaultAccountID string       `json:"default_account_id"`
}
