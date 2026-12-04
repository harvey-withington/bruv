package chat

import (
	"context"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// Toolset is what a model may do during a turn: the tools it is shown and
// what happens when it calls one. A chat about a card, a chat about a
// project and an agent's run each bring their own (the same board tools,
// held to a different part of the vault), and a test brings a fake.
type Toolset interface {
	// Definitions is the tools to offer for the next call to the model.
	// It is asked again after every round of tool calls, since a tool's
	// shape can follow what an earlier call changed (a card's fields).
	Definitions() []llm.ToolDef
	// IsWrite reports whether a tool changes anything. A turn whose
	// changes are reviewed first stages exactly these and runs the rest.
	IsWrite(name string) bool
	// Call runs a tool now.
	Call(ctx context.Context, call llm.ToolCall) ToolResult
	// Stage turns a call that IsWrite into the changes it proposes,
	// without making any. It checks first what would make the call fail
	// when applied, while the model can still act on the refusal.
	Stage(call llm.ToolCall) Staging
	// Nudges are reminders to send the model after a round of tool calls
	// (a field still empty, a card still unfiled); none is usual.
	Nudges(calls []llm.ToolCall, staged []core.PendingEdit) []string
}

// ToolResult is what a tool call came to.
type ToolResult struct {
	// Text is the answer the model reads.
	Text    string
	IsError bool
	// Summary is the outcome in a line, for the list of what a turn did;
	// Text when empty.
	Summary string
	// Pin is where the call filed, or would file, the chat's card.
	Pin *core.PinSuggestion
}

// Staging is a write held back for review.
type Staging struct {
	// Text is what the model is told: that the change was staged, or why
	// it can't be.
	Text string
	// Edits are the changes proposed: none when the call was refused. One
	// call can propose several (a batch splits into one for each card),
	// and each names a tool and input that Call can run as they are.
	Edits []ProposedEdit
}

// ProposedEdit is one change a staged call proposes.
type ProposedEdit struct {
	Tool   string
	Input  map[string]any
	Label  string // what it does, in a few words
	Detail string // the longer account, for a tooltip
}

// Pending-edit statuses (core.PendingEdit.Status).
const (
	EditPending  = "pending"
	EditAccepted = "accepted"
	EditRejected = "rejected"
	EditFailed   = core.PendingEditFailed
)
