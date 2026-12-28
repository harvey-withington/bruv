package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// A card's agent as a model's tools read and change it. A model names
// only the settings it wants changed and has to be told what the others
// may be, so it reads a view with the options beside the settings, and
// configures with a patch that is checked whole before it is saved.

// agentViewRuns is how many runs a view carries.
const agentViewRuns = 5

// AgentView is everything a model needs to read, then change, an agent.
type AgentView struct {
	CardID     string            `json:"card_id"`
	CardTitle  string            `json:"card_title"`
	CardType   string            `json:"card_type"`
	Config     core.AgentConfig  `json:"config"`
	Running    bool              `json:"running"`
	RecentRuns []AgentRunSummary `json:"recent_runs"`
	Options    AgentViewOptions  `json:"options"`
}

// AgentRunSummary is a run in brief.
type AgentRunSummary struct {
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Status     string     `json:"status"`
	Summary    string     `json:"summary,omitempty"`
	Error      string     `json:"error,omitempty"`
	ToolCalls  int        `json:"tool_calls"`
	TokensUsed int        `json:"tokens_used,omitempty"`
	ModelUsed  string     `json:"model_used,omitempty"`
}

// AgentViewOptions is the values an agent's settings accept, so a model
// can set an agent up without guessing at ids.
type AgentViewOptions struct {
	Tools          []AgentToolOption  `json:"tools"`
	LLM            []AgentModelOption `json:"llm"`
	LLMConfigured  bool               `json:"llm_configured"`
	NotifyOn       []string           `json:"notify_on"`
	NotifyChannels []string           `json:"notify_channel"`
	ScheduleSyntax string             `json:"schedule_syntax"`
}

// AgentToolOption is one id allowed_tools accepts.
type AgentToolOption struct {
	ID          string `json:"id"`
	Description string `json:"description,omitempty"`
}

// AgentModelOption is one value the llm setting accepts: a model or a
// router, as a reference.
type AgentModelOption struct {
	Ref           string `json:"ref"`
	Label         string `json:"label"`
	Kind          string `json:"kind"` // "model" | "router" | "cli"
	Tier          string `json:"tier,omitempty"`
	SupportsTools *bool  `json:"supports_tools,omitempty"`
	// NeedsWeb is a CLI that can't be kept off the web, so an agent given
	// no web tool doesn't run on it.
	NeedsWeb bool `json:"needs_web,omitempty"`
}

// AgentConfigured is what configuring an agent came to: the settings as
// saved, and anything that would stop them running on their own.
type AgentConfigured struct {
	CardID   string           `json:"card_id"`
	Summary  string           `json:"summary"`
	Config   core.AgentConfig `json:"config"`
	Warnings []string         `json:"warnings,omitempty"`
}

// agentOptions is what an agent of this vault may be set to.
func (t *Tools) agentOptions() (AgentViewOptions, error) {
	options := AgentViewOptions{
		Tools: []AgentToolOption{}, LLM: []AgentModelOption{},
		NotifyOn: agent.NotifyTriggers, NotifyChannels: agent.NotifyChannels, ScheduleSyntax: agent.ScheduleSyntax,
	}
	offered, err := t.GetAgentOptions()
	if err != nil {
		return options, err
	}
	for _, tool := range offered.Tools {
		options.Tools = append(options.Tools, AgentToolOption{ID: tool.ID, Description: firstSentence(tool.Description)})
	}
	host := t.v.agents
	if host == nil {
		return options, nil
	}
	if options.LLMConfigured, err = host.svc.llm.Configured(); err != nil {
		return options, fmt.Errorf("read the AI's setup: %w", err)
	}
	routing, err := host.svc.llm.Routing()
	if err != nil {
		return options, fmt.Errorf("read the models: %w", err)
	}
	for _, model := range routing.Models {
		if !model.Enabled {
			continue
		}
		tools := model.SupportsTools
		options.LLM = append(options.LLM, AgentModelOption{
			Ref: string(llm.RefTo(llm.RefModel, model.ID)), Label: firstNonBlank(model.Label, model.Name),
			Kind: string(llm.RefModel), Tier: string(model.Tier), SupportsTools: &tools,
		})
	}
	for _, router := range routing.Routers {
		options.LLM = append(options.LLM, AgentModelOption{Ref: string(llm.RefTo(llm.RefRouter, router.ID)), Label: router.Name, Kind: string(llm.RefRouter)})
	}
	options.LLM = append(options.LLM, host.svc.agentCLIOptions()...)
	return options, nil
}

// agentCLIOptions are the CLIs an agent may run on (agent_cli.go): none
// unless the AI settings allow it and this server's UNCLI runs.
func (s *Service) agentCLIOptions() []AgentModelOption {
	config, err := s.llm.Config()
	host := s.uncliHost()
	if err != nil || !config.AgentsOnCLI || host == nil || !host.engine.Status().Ready {
		return nil
	}
	var out []AgentModelOption
	for _, p := range host.engine.Providers(context.Background()) {
		if !p.Ready {
			continue
		}
		tools := p.BoardTools
		option := func(model, label string) AgentModelOption {
			return AgentModelOption{Ref: string(llm.CLIRef(p.ID, model)), Label: label, Kind: agentModelCLI, SupportsTools: &tools, NeedsWeb: !p.WebLimit}
		}
		out = append(out, option("", p.Name+" (CLI)"))
		for _, m := range p.Models {
			out = append(out, option(m.ID, p.Name+" (CLI) · "+m.Label))
		}
	}
	return out
}

// agentModelCLI is AgentModelOption.Kind for a CLI.
const agentModelCLI = "cli"

// firstSentence cuts a tool's description to its first sentence. It ends
// at ". " before a capital, so "e.g. one" doesn't cut it short.
func firstSentence(text string) string {
	for i := 0; i+2 < len(text); i++ {
		if text[i] == '.' && text[i+1] == ' ' && text[i+2] >= 'A' && text[i+2] <= 'Z' {
			return text[:i+1]
		}
	}
	return strings.TrimSpace(text)
}

// DescribeAgent is a card's agent for a model: its settings (the goal
// whole), its last few runs, and the values its settings accept.
func (t *Tools) DescribeAgent(cardID string) (AgentView, error) {
	card, err := t.v.repo.GetCard(cardID)
	if err != nil {
		return AgentView{}, err
	}
	current, err := t.cardAgent(cardID)
	if err != nil {
		return AgentView{}, err
	}
	options, err := t.agentOptions()
	if err != nil {
		return AgentView{}, err
	}
	view := AgentView{
		CardID: cardID, CardTitle: card.Title, CardType: card.Type,
		Config: current.Config, Running: current.Running, RecentRuns: []AgentRunSummary{}, Options: options,
	}
	for _, run := range current.Runs[:min(len(current.Runs), agentViewRuns)] {
		view.RecentRuns = append(view.RecentRuns, AgentRunSummary{
			StartedAt: run.StartedAt, FinishedAt: run.FinishedAt, Status: run.Status, Summary: run.Summary, Error: run.Error,
			ToolCalls: len(run.ToolCalls), TokensUsed: run.TokensUsed, ModelUsed: run.ModelUsed,
		})
	}
	return view, nil
}

// ConfigureAgent changes the settings of a card's agent that arguments
// names (by the settings' own JSON names), making the agent if the card
// had none. The tools and the model are checked against what there is,
// and the settings as a whole against what would run.
func (t *Tools) ConfigureAgent(cardID string, arguments map[string]any) (AgentConfigured, error) {
	patch, err := agent.PatchFromArgs(arguments, time.Local)
	if err != nil {
		return AgentConfigured{}, core.Errorf(core.ErrInvalid, "%v", err)
	}
	if patch.IsEmpty() {
		return AgentConfigured{}, core.Errorf(core.ErrInvalid, "no agent settings given")
	}
	options, err := t.agentOptions()
	if err != nil {
		return AgentConfigured{}, err
	}
	var warnings []string
	if patch.AllowedTools != nil {
		var unknown []string
		for _, id := range agent.CanonicalTools(*patch.AllowedTools) {
			switch {
			case !agent.MayUse(id):
				return AgentConfigured{}, core.Errorf(core.ErrInvalid, "agents can't be granted %s: an agent must never start or reconfigure agents", id)
			case !slices.ContainsFunc(options.Tools, func(tool AgentToolOption) bool { return tool.ID == id }):
				unknown = append(unknown, id)
			}
		}
		if len(unknown) > 0 {
			return AgentConfigured{}, core.Errorf(core.ErrInvalid, "unknown allowed_tools %v; read the agent's options.tools for valid ids", unknown)
		}
	}
	if patch.LLM != nil && *patch.LLM != "" {
		i := slices.IndexFunc(options.LLM, func(option AgentModelOption) bool { return option.Ref == *patch.LLM })
		if i < 0 {
			return AgentConfigured{}, core.Errorf(core.ErrInvalid, "llm %q is not a configured model or router; read the agent's options.llm for valid refs", *patch.LLM)
		}
		if tools := options.LLM[i].SupportsTools; tools != nil && !*tools {
			warnings = append(warnings, fmt.Sprintf("model %q doesn't support tool calls, so the agent can't use any of its tools", options.LLM[i].Label))
		}
	}
	now := t.now()
	var saved core.AgentConfig
	err = t.saveAgent(cardID, func(cfg *core.AgentConfig) error {
		if err := patch.Save(cfg, now); err != nil {
			return core.Errorf(core.ErrInvalid, "%v", err)
		}
		saved = *cfg
		return nil
	})
	if err != nil {
		return AgentConfigured{}, err
	}
	warnings = append(warnings, agent.Warnings(saved, options.LLMConfigured)...)
	return AgentConfigured{CardID: cardID, Summary: agent.Summary(saved), Config: saved, Warnings: warnings}, nil
}
