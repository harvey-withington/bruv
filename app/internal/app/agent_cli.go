package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
	"github.com/harvey-withington/bruv/app/internal/webtool"
)

// A card's agent can run on one of this server's CLIs, through its UNCLI
// (decision 0011), when its model is one ("cli:<provider>[/<model>]")
// and the AI settings allow it (LLMConfig.AgentsOnCLI). The run is one
// unattended task of UNCLI's, and its tools are the task's board tools,
// served while the run lasts at the chat tools' path with kind "agent"
// (CLIChat). An agent given no way to the web has the CLI's own taken away
// too. The CLI keeps to its own turns: the agent's turn and token limits
// can't stop it part-way, only the run's time limit and, on a CLI that
// can keep to it, what is left of the agent's cost budget.

// cliRunPrompt ends what a CLI is asked: its tools are on BRUV's MCP
// server, whatever names the CLI gives them.
const cliRunPrompt = "\n\n---\n\nYour tools are on the `" + uncliengine.BoardServer +
	"` MCP server. Work through the goal with them now, then end with your report as your answer."

// agentCLIRuns are the runs under way on a CLI, by card: what their
// sessions' board tools are.
type agentCLIRuns struct {
	mu   sync.Mutex
	runs map[string]*CLIChat
}

func (r *agentCLIRuns) set(cardID string, c *CLIChat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.runs == nil {
		r.runs = map[string]*CLIChat{}
	}
	if c == nil {
		delete(r.runs, cardID)
	} else {
		r.runs[cardID] = c
	}
}

func (r *agentCLIRuns) get(cardID string) (*CLIChat, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.runs[cardID]
	return c, ok
}

// agentCLIChat is the tools of the run of a card's agent under way on a
// CLI; ErrNotFound when there is none, so a session left over can't
// reach the board.
func (s *Service) agentCLIChat(repoID, cardID string) (*CLIChat, error) {
	api, err := s.Repo(repoID)
	if err != nil {
		return nil, err
	}
	if h := api.v.agents; h != nil {
		if c, ok := h.cliRuns.get(cardID); ok {
			return c, nil
		}
	}
	return nil, core.Errorf(core.ErrNotFound, "no run of card %q's agent is under way on a CLI", cardID)
}

// runCLI is run's twin for an agent set to a CLI.
func (h *agentHost) runCLI(ctx context.Context, cfg core.AgentConfig, run *core.AgentRun, provider, model string) agent.Failure {
	fail := func(format string, a ...any) agent.Failure {
		run.Error = fmt.Sprintf(format, a...)
		return agent.Failure{}
	}
	run.ProviderUsed, run.ModelUsed = provider, firstNonBlank(model, provider)
	config, err := h.svc.llm.Config()
	if err != nil {
		return fail("the AI's settings can't be read: %v", err)
	}
	if !config.AgentsOnCLI {
		return fail("this agent is set to run on a CLI, which the AI settings don't let agents do: allow it in Settings, AI, or choose a model")
	}
	task := h.cliTask
	if task == nil {
		host := h.svc.uncliHost()
		if host == nil || !host.engine.Status().Ready {
			return fail("this agent is set to run on a CLI, and this server's UNCLI isn't running")
		}
		task = host.engine.RunTask
	}
	card, err := h.v.repo.GetCard(run.CardID)
	if err != nil {
		return fail("the card couldn't be read: %v", err)
	}
	system := agent.Prompt(agent.PromptContext{
		Now: h.svc.now(), Card: *card, Config: cfg, UserContext: config.Context,
		VaultName: h.v.repo.Manifest.Name, VaultDescription: h.v.repo.Manifest.Description,
	})

	acting := &Tools{RepoAPI: h.api()}
	acting.llmActor = run.ModelUsed + " (CLI)"
	guard := agent.NewGuard()
	tools := &recordedTools{Toolset: noTools{}}
	if kit := h.toolkit(); kit != nil && len(cfg.AllowedTools) > 0 {
		tools.Toolset = kit.Toolset(AgentToolsRequest{
			Vault: acting, CardID: run.CardID, Allowed: agent.CanonicalTools(cfg.AllowedTools), Web: h.web, Guard: guard, External: h.external(),
			Notify: func(title, body string) { h.notify(run.CardID, card.Title, cfg, title, body) },
		})
	}
	h.cliRuns.set(run.CardID, &CLIChat{Tools: tools, Brief: "The tools of BRUV Agent's run on the card " + card.Title + ".", VaultName: acting.VaultName(), svc: h.svc, agent: true})
	defer h.cliRuns.set(run.CardID, nil)

	out, err := task(ctx, uncliengine.Task{
		Provider: provider, Model: model, Meta: uncliengine.AgentMeta(h.v.repo.Manifest.ID, run.CardID),
		Title: "Agent: " + card.Title, System: system, Prompt: cfg.Goal + cliRunPrompt,
		NoWeb: !hasWeb(cfg.AllowedTools), Time: agentRunTimeout, CostUSD: agent.BudgetLeft(cfg.CostSpentUSD, cfg.CostBudgetUSD),
	})
	run.ToolCalls = tools.actions()
	if out.Model != "" {
		run.ModelUsed = out.Model
	}
	run.TokensUsed, run.CostUSD, run.Summary = out.InputTokens+out.OutputTokens, out.CostUSD, out.Answer
	switch {
	case ctx.Err() != nil:
		run.Status, run.Error = agent.RunCancelled, "cancelled"
	case err != nil:
		run.Error = "the CLI couldn't start: " + err.Error()
	case out.Failed != "":
		run.Error = out.Failed
	case guard.StopReason() != "":
		run.Error = guard.StopReason()
	case strings.TrimSpace(out.Answer) == "":
		// Some CLIs end without a word when a call is declined.
		run.Error = "the CLI ended without a report, so the goal may not be finished"
	default:
		run.Status, run.Error = agent.RunSuccess, ""
	}
	return agent.Failure{}
}

// hasWeb is whether an agent's tools include a way to the web.
func hasWeb(allowed []string) bool {
	return slices.ContainsFunc(allowed, func(id string) bool { return webtool.Is(id) || id == agent.ToolHTTPRequest })
}

// recordedTools keeps what a CLI's calls of an agent's tools did, for the
// run's record, as BRUV's own engine does for its runs.
type recordedTools struct {
	chat.Toolset
	mu   sync.Mutex
	done []core.ToolAction
}

// maxRecordedResult is how much of a call's outcome the record keeps.
const maxRecordedResult = 300

func (t *recordedTools) Call(ctx context.Context, call llm.ToolCall) chat.ToolResult {
	result := t.Toolset.Call(ctx, call)
	summary := []rune(firstNonBlank(result.Summary, result.Text))
	if len(summary) > maxRecordedResult {
		summary = append(summary[:maxRecordedResult], '…')
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.done = append(t.done, core.ToolAction{Tool: call.Name, Input: call.Arguments, Result: string(summary)})
	return result
}

func (t *recordedTools) actions() []core.ToolAction {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]core.ToolAction(nil), t.done...)
}
