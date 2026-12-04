package core

import (
	"fmt"
	"time"
)

// ProjectChatContextLevel controls how much card detail is serialised into the
// Project Chat system prompt. Unlike ContextLevel (which is per-card for Card
// chat), this is a session-level setting for the project chat panel.
type ProjectChatContextLevel string

const (
	// ProjectChatContextAll includes every pinned card in every category with
	// title, type, tags, due date, and description snippet. This is the default.
	ProjectChatContextAll ProjectChatContextLevel = "all"
	// ProjectChatContextMetadata includes category names and card titles/types
	// only — no tags, descriptions, or due dates. Keeps the prompt small while
	// still giving the LLM a rough map of the board.
	ProjectChatContextMetadata ProjectChatContextLevel = "metadata"
	// ProjectChatContextNone omits card enumeration entirely. The LLM sees only
	// brand/stream/project metadata. Useful for pure-generation tasks where
	// board state is irrelevant and you want to minimise token usage.
	ProjectChatContextNone ProjectChatContextLevel = "none"
)

// Chat role constants.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"
)

// ToolAction records a tool call the AI made and what happened.
type ToolAction struct {
	Tool   string `json:"tool"`             // tool name (set_card_type, update_blocks, add_tags, suggest_pin)
	Input  any    `json:"input"`            // arguments the AI passed
	Result string `json:"result,omitempty"` // brief outcome description
}

// PinSuggestion is a pending suggestion to pin the card to a category.
type PinSuggestion struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Breadcrumb   string `json:"breadcrumb"`
	Reason       string `json:"reason"`
	Confidence   string `json:"confidence,omitempty"` // "high", "medium", "low"
	Status       string `json:"status"`               // "pending", "accepted", "rejected"
}

// PendingEdit is a staged LLM-proposed change awaiting user approval in Suggest mode.
type PendingEdit struct {
	ID     string         `json:"id"`
	Tool   string         `json:"tool"`
	Input  map[string]any `json:"input"`
	Label  string         `json:"label"`  // short human-readable summary
	Detail string         `json:"detail"` // longer description for hover tooltip
	Status string         `json:"status"` // "pending", "accepted", "rejected", "failed"
	// Error is why an accepted edit could not be applied (Status ==
	// "failed"). Kept apart from Detail so the row still shows what
	// was proposed and the tooltip can say why it did not happen.
	Error string `json:"error,omitempty"`
}

// PendingEditFailed is the status of an accepted edit whose tool call
// returned an error at apply time. It is terminal: the user fixes the
// cause (a card type the category refuses, say) and asks the AI again.
const PendingEditFailed = "failed"

// ChatMessage is a single message in a card's chat history.
type ChatMessage struct {
	ID            string         `json:"id"`
	Role          string         `json:"role"`
	Content       string         `json:"content"`
	Timestamp     time.Time      `json:"timestamp"`
	ToolActions   []ToolAction   `json:"tool_actions,omitempty"`
	PinSuggestion *PinSuggestion `json:"pin_suggestion,omitempty"`
	PendingEdits  []PendingEdit  `json:"pending_edits,omitempty"`
	// Bookmarked marks a message the user wants to jump back to via the
	// chat panel's bookmark navigation. Persisted with the chat file.
	Bookmarked bool `json:"bookmarked,omitempty"`
	// Route records which model answered and why, on assistant replies
	// and on provider-error messages.
	Route *RouteDecision `json:"route,omitempty"`
	// Notice says why a turn ended unusually (cut off, refused, stopped,
	// over budget). On an assistant reply it annotates the text; a turn
	// that produced nothing to show ends in a system message carrying
	// only the notice.
	Notice *ChatNotice `json:"notice,omitempty"`
	// Usage is what the turn consumed and cost, on the message that
	// closes it; nil when no call to a provider was answered.
	Usage *ChatUsage `json:"usage,omitempty"`
}

// ChatUsage is what one turn consumed: the sum of every call it made to
// the provider, and what those cost.
type ChatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int `json:"cache_write_tokens,omitempty"`
	// Calls is how many calls to the provider the turn made.
	Calls int `json:"calls"`
	// CostUSD is the turn's cost by the price list, in US dollars: the
	// prompt at the input price, the reply at the output price.
	CostUSD float64 `json:"cost_usd"`
}

// ChatNotice is structured so each surface words it in the user's
// language; Text is the English form for logs and agent run records.
type ChatNotice struct {
	Code   string `json:"code"`             // one of the ChatNotice* codes
	Budget int    `json:"budget,omitempty"` // the turn's output budget, in tokens
	Used   int    `json:"used,omitempty"`   // output tokens the turn used
	// RetryAfter is how many seconds the provider asked to wait
	// (rate_limited only); 0 when it didn't say.
	RetryAfter int `json:"retry_after,omitempty"`
}

// Chat notice codes.
const (
	ChatNoticeBudgetReached = "budget_reached" // hard budget: the reply was cut off at it
	ChatNoticeOverBudget    = "over_budget"    // warn budget: the reply finished over it
	ChatNoticeCutOff        = "cut_off"        // the reply hit the per-call output cap
	ChatNoticeRefused       = "refused"        // the provider declined the request
	ChatNoticeEmpty         = "empty"          // the model finished without saying anything
	ChatNoticeStopped       = "stopped"        // the user pressed Stop
	// The two below are on the system message a failed turn ends in; the
	// message's content is the failure as a sentence.
	ChatNoticeFailed      = "failed"       // the provider couldn't be reached, or refused the call
	ChatNoticeRateLimited = "rate_limited" // the provider asked callers to slow down
)

// Text is the notice in English.
func (n ChatNotice) Text() string {
	switch n.Code {
	case ChatNoticeBudgetReached:
		return fmt.Sprintf("The reply reached the %d-token budget and was cut off.", n.Budget)
	case ChatNoticeOverBudget:
		return fmt.Sprintf("The reply used %d output tokens, over the %d-token budget.", n.Used, n.Budget)
	case ChatNoticeCutOff:
		return "The reply ran out of room and was cut off."
	case ChatNoticeRefused:
		return "The model declined to answer this request."
	case ChatNoticeEmpty:
		return "The model finished without writing a reply."
	case ChatNoticeStopped:
		return "Stopped."
	case ChatNoticeFailed:
		return "The AI couldn't answer."
	case ChatNoticeRateLimited:
		return "The AI provider is limiting requests; try again later."
	default:
		return n.Code
	}
}

// ChatFile is the on-disk format of one chat's history
// (chats/<repo-id>/<chat-id>.messages.json in the data folder). CardID is
// the chat's id: a card's id, or "__project__<project-id>".
type ChatFile struct {
	CardID   string        `json:"card_id"`
	Messages []ChatMessage `json:"messages"`
}
