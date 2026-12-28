package uncliengine

import (
	"context"
	"errors"
	"time"

	"github.com/harvey-withington/uncli/app/uncli"
)

// A task is one prompt a CLI answers with no chat open: a card's agent on
// a CLI. UNCLI runs it unattended (its RunTask): anything that would wait
// for the user is refused, with a note to the model, and nothing of it is
// kept.

// errNotRunning is a call on an engine that isn't running.
var errNotRunning = errors.New("BRUV's UNCLI isn't running")

// Task is one prompt for a CLI, answered with no page open.
type Task struct {
	// Provider is the CLI (claude, …); Model its model, "" for the
	// CLI's own.
	Provider string
	Model    string
	// Meta says what the task is for, as a chat's does (AgentMeta), so its
	// board tools can be found.
	Meta  string
	Title string
	// System is the model's instructions, and Prompt what it is asked.
	System string
	Prompt string
	// NoWeb takes the CLI's own ways to the web away: its web tools, and
	// its shell, since a command can fetch a page. A CLI that isn't known
	// to do without them doesn't start (UncliProvider.WebLimit).
	NoWeb bool
	// Time is the longest it may take; 0 is no limit.
	Time time.Duration
	// CostUSD is what it may cost, on a CLI that can keep to that; others
	// run without the limit. 0 is no limit.
	CostUSD float64
}

// TaskResult is how a task ended.
type TaskResult struct {
	// Answer is what there was of one, however the task ended.
	Answer string
	// Failed is UNCLI's word on why the task didn't finish; "" when it did.
	Failed string
	// Model is the one it ran on, as the CLI names it.
	Model        string
	InputTokens  int
	OutputTokens int
	// CostUSD is what the CLI said it cost; 0 when it doesn't say.
	CostUSD float64
}

// RunTask has a CLI answer a prompt, until ctx ends (it is then stopped).
// The error is for a task that never started.
func (e *Engine) RunTask(ctx context.Context, t Task) (TaskResult, error) {
	if e == nil || e.core == nil {
		return TaskResult{}, errNotRunning
	}
	task := uncli.Task{
		Provider: t.Provider, Model: t.Model, System: t.System, Prompt: t.Prompt, Meta: t.Meta, Title: t.Title,
		HostTools: true, Limits: uncli.TaskLimits{Time: t.Time},
	}
	if t.NoWeb {
		task.Tools.No = noWeb
	}
	if t.CostUSD > 0 && e.limitsCost(ctx, t.Provider) {
		task.Limits.CostUSD = t.CostUSD
	}
	r, err := e.core.RunTask(ctx, task)
	if err != nil {
		return TaskResult{}, err
	}
	return taskResult(r), nil
}

func taskResult(r uncli.TaskResult) TaskResult {
	out := TaskResult{Answer: r.Answer, Model: r.Model, InputTokens: r.Usage.InputTokens, OutputTokens: r.Usage.OutputTokens, CostUSD: r.Usage.CostUSD}
	if r.Status != uncli.TaskDone {
		out.Failed = r.Reason
		if out.Failed == "" {
			out.Failed = "the CLI's run ended early (" + string(r.Status) + ")"
		}
	}
	return out
}

// limitsCost is whether a task on the CLI can have a cost limit.
func (e *Engine) limitsCost(ctx context.Context, provider string) bool {
	for _, p := range e.core.Providers(ctx) {
		if p.ID == provider {
			return p.CostLimit
		}
	}
	return false
}

// noWeb are the CLI's own tools a session without the web does without.
var noWeb = []uncli.ToolKind{uncli.ToolWeb, uncli.ToolShell}

// Busy is whether closing the engine now would cut something off: a turn
// under way or waiting on the user, or a command one left running.
func (e *Engine) Busy() bool {
	return e != nil && e.core != nil && len(e.core.Busy()) > 0
}

// ResumeCutOff carries on the turns cut off when the engine last stopped,
// each a turn of its CLI's. Call it once its board tools can be reached.
func (e *Engine) ResumeCutOff() {
	if e != nil && e.core != nil {
		e.core.ResumeCutOff()
	}
}
