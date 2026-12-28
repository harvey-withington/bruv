package uncliengine

import (
	"context"
	"slices"
	"strings"

	"github.com/harvey-withington/uncli/app/uncli"
)

// UncliProvider is a CLI the engine's sessions can run on, for the settings'
// choice of what chats open on.
type UncliProvider struct {
	// ID is what a new session's provider takes: claude, …
	ID string `json:"id"`
	// Name is the CLI's: Claude Code.
	Name string `json:"name"`
	// Ready is true when a session can start on it now.
	Ready bool `json:"ready"`
	// Reason says why not, in a sentence to show.
	Reason string       `json:"reason,omitempty"`
	Models []UncliModel `json:"models"`
	// DefaultModel is what a session on it starts on when none is chosen;
	// "" where the CLI picks.
	DefaultModel string `json:"default_model,omitempty"`
	// BoardTools: its sessions get the board tools BRUV gives them.
	BoardTools bool `json:"board_tools"`
	// WebLimit: a session on it can be kept off the web (Task.NoWeb). The
	// pages are told where it matters, in an agent's choice of model.
	WebLimit bool `json:"-"`
}

// UncliModel is one a provider's sessions can run on.
type UncliModel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Providers lists the engine's CLIs, the default first; none when it
// isn't running. Checking a CLI's sign-in can take a few seconds.
func (e *Engine) Providers(ctx context.Context) []UncliProvider {
	out := []UncliProvider{}
	if e == nil || e.core == nil {
		return out
	}
	for _, p := range e.core.Providers(ctx) {
		q := UncliProvider{ID: p.ID, Name: p.Name, Ready: p.Ready, Reason: plainReason(p.Reason), DefaultModel: p.DefaultModel, Models: []UncliModel{},
			BoardTools: p.HostTools, WebLimit: canLimit(p.CanLimit, noWeb)}
		for _, m := range p.Models {
			q.Models = append(q.Models, UncliModel{ID: m.ID, Label: m.Label})
		}
		out = append(out, q)
	}
	return out
}

// canLimit is whether a CLI known to do without the kinds of tool in can
// does without all of those wanted.
func canLimit(can, wanted []uncli.ToolKind) bool {
	for _, kind := range wanted {
		if !slices.Contains(can, kind) {
			return false
		}
	}
	return true
}

// plainReason is UNCLI's reason without its "in this UNCLI yet": the page
// says which computer the CLI is missing from, and "this" wouldn't.
func plainReason(reason string) string { return strings.TrimSuffix(reason, " in this UNCLI yet") }
