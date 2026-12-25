package app

import (
	"context"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// withCLI has the fixture's agents run their CLI turns on play, which
// stands in for the CLI: it is given the turn and the run's tools, as its
// session's board tools would be reached.
func (f *fixture) withCLI(t *testing.T, allowed bool, play func(uncliengine.Turn, *CLIChat) (uncliengine.TurnResult, error)) {
	t.Helper()
	f.withAgents()
	must(f.svc.Server().UpdateLLMConfig(llm.LLMConfigEdit{AgentsOnCLI: &allowed}))(t)
	f.api.v.agents.cliTurn = func(_ context.Context, turn uncliengine.Turn) (uncliengine.TurnResult, error) {
		meta, ok := uncliengine.ParseSessionMeta(turn.Meta)
		if !ok || meta.Kind != uncliengine.KindAgent {
			t.Errorf("the session's meta = %q", turn.Meta)
		}
		tools, err := f.svc.CLIChat(meta.Repo, meta.Kind, meta.ID)
		if err != nil {
			t.Fatalf("the run's tools: %v", err)
		}
		return play(turn, tools)
	}
}

func TestAnAgentSetToACLIRunsATurnOnItWithItsTools(t *testing.T) {
	f := newFixture(t)
	var asked uncliengine.Turn
	f.withCLI(t, true, func(turn uncliengine.Turn, tools *CLIChat) (uncliengine.TurnResult, error) {
		asked = turn
		call := llm.ToolCall{Name: "retitle", Arguments: map[string]any{"title": "Watched"}}
		if d := tools.Decide(call); d.Decision != DecisionAllow {
			t.Errorf("an agent's own tool was decided %+v", d)
		}
		tools.Tools.Call(context.Background(), call)
		return uncliengine.TurnResult{Answer: "Renamed the card.", Model: "gemini-3", InputTokens: 20, OutputTokens: 5, CostUSD: 0.5}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("antigravity", "")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]

	if run.Status != agent.RunSuccess || run.Summary != "Renamed the card." || run.ModelUsed != "gemini-3" || run.ProviderUsed != "antigravity" || run.TokensUsed != 25 || run.CostUSD != 0.5 {
		t.Fatalf("the run = %+v", run)
	}
	if len(run.ToolCalls) != 1 || run.ToolCalls[0].Tool != "retitle" || run.ToolCalls[0].Result != "Did retitle" {
		t.Errorf("tool calls = %+v", run.ToolCalls)
	}
	if asked.Provider != "antigravity" || asked.Model != "" || !strings.Contains(asked.Prompt, "## Your Goal\n\nWatch the feed.") || !strings.Contains(asked.Prompt, "`bruv` MCP server") {
		t.Errorf("the CLI was asked %+v", asked)
	}
	if card := must(f.api.GetCard(id))(t).Card; card.Title != "Watched" {
		t.Errorf("title = %q", card.Title)
	}
	// Its tools are gone with the run.
	_, err := f.svc.CLIChat(f.repoID, uncliengine.KindAgent, id)
	wantCode(t, err, core.ErrNotFound)
}

func TestAnAgentSetToACLIDoesNotRunUnlessTheSettingsAllowIt(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, false, func(uncliengine.Turn, *CLIChat) (uncliengine.TurnResult, error) {
		t.Error("the CLI was asked")
		return uncliengine.TurnResult{}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("claude", "sonnet")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || !strings.Contains(run.Error, "allow it in Settings, AI") {
		t.Errorf("the run = %+v", run)
	}
}

func TestACLITurnThatFailsIsAFailedRun(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, true, func(uncliengine.Turn, *CLIChat) (uncliengine.TurnResult, error) {
		return uncliengine.TurnResult{Answer: "Half done", Failed: "the CLI isn't signed in"}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("claude", "")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || run.Error != "the CLI isn't signed in" || run.Summary != "Half done" || run.ModelUsed != "claude" {
		t.Errorf("the run = %+v", run)
	}
}

func TestACLITurnWithNoReportIsAFailedRun(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, true, func(_ uncliengine.Turn, tools *CLIChat) (uncliengine.TurnResult, error) {
		tools.Tools.Call(context.Background(), llm.ToolCall{Name: "retitle", Arguments: map[string]any{"title": "Watched"}})
		return uncliengine.TurnResult{Answer: " \n"}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("antigravity", "")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || !strings.Contains(run.Error, "without a report") {
		t.Errorf("the run = %+v", run)
	}
	// What it did do is still on record.
	if len(run.ToolCalls) != 1 {
		t.Errorf("tool calls = %+v", run.ToolCalls)
	}
}

func TestAnAgentsToolsAreNotThereWithNoRun(t *testing.T) {
	f := newFixture(t)
	f.withAgents()
	_, err := f.svc.CLIChat(f.repoID, uncliengine.KindAgent, "nope")
	wantCode(t, err, core.ErrNotFound)
}
