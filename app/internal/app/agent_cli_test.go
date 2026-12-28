package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// withCLI has the fixture's agents run their CLI tasks on play, which
// stands in for the CLI: it is given the task and the run's tools, as its
// session's board tools would be reached.
func (f *fixture) withCLI(t *testing.T, allowed bool, play func(uncliengine.Task, *CLIChat) (uncliengine.TaskResult, error)) {
	t.Helper()
	f.withAgents()
	must(f.svc.Server().UpdateLLMConfig(llm.LLMConfigEdit{AgentsOnCLI: &allowed}))(t)
	f.api.v.agents.cliTask = func(_ context.Context, task uncliengine.Task) (uncliengine.TaskResult, error) {
		meta, ok := uncliengine.ParseSessionMeta(task.Meta)
		if !ok || meta.Kind != uncliengine.KindAgent {
			t.Errorf("the session's meta = %q", task.Meta)
		}
		tools, err := f.svc.CLIChat(meta.Repo, meta.Kind, meta.ID)
		if err != nil {
			t.Fatalf("the run's tools: %v", err)
		}
		return play(task, tools)
	}
}

func TestAnAgentSetToACLIRunsATaskOnItWithItsTools(t *testing.T) {
	f := newFixture(t)
	var asked uncliengine.Task
	f.withCLI(t, true, func(task uncliengine.Task, tools *CLIChat) (uncliengine.TaskResult, error) {
		asked = task
		call := llm.ToolCall{Name: "retitle", Arguments: map[string]any{"title": "Watched"}}
		if d := tools.Decide(call); d.Decision != DecisionAllow {
			t.Errorf("an agent's own tool was decided %+v", d)
		}
		tools.Tools.Call(context.Background(), call)
		return uncliengine.TaskResult{Answer: "Renamed the card.", Model: "gemini-3", InputTokens: 20, OutputTokens: 5, CostUSD: 0.5}, nil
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
	if asked.Provider != "antigravity" || asked.Model != "" || !strings.Contains(asked.System, "## Your Goal\n\nWatch the feed.") || !strings.HasPrefix(asked.Prompt, "Watch the feed.") || !strings.Contains(asked.Prompt, "`bruv` MCP server") {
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
	f.withCLI(t, false, func(uncliengine.Task, *CLIChat) (uncliengine.TaskResult, error) {
		t.Error("the CLI was asked")
		return uncliengine.TaskResult{}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("claude", "sonnet")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || !strings.Contains(run.Error, "allow it in Settings, AI") {
		t.Errorf("the run = %+v", run)
	}
}

func TestACLITaskThatFailsIsAFailedRun(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, true, func(uncliengine.Task, *CLIChat) (uncliengine.TaskResult, error) {
		return uncliengine.TaskResult{Answer: "Half done", Failed: "the CLI isn't signed in"}, nil
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("claude", "")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || run.Error != "the CLI isn't signed in" || run.Summary != "Half done" || run.ModelUsed != "claude" {
		t.Errorf("the run = %+v", run)
	}
}

func TestAnAgentOnACLIHasTheWebOnlyWhenGivenIt(t *testing.T) {
	f := newFixture(t)
	var asked []uncliengine.Task
	f.withCLI(t, true, func(task uncliengine.Task, _ *CLIChat) (uncliengine.TaskResult, error) {
		asked = append(asked, task)
		return uncliengine.TaskResult{Answer: "Done.", CostUSD: 0.25}, nil
	})
	for _, tools := range [][]string{{"get_card"}, {"get_card", "web_fetch"}, {"http_request"}, nil} {
		id := f.agentCard(t, func(cfg *core.AgentConfig) {
			cfg.LLM, cfg.AllowedTools, cfg.CostBudgetUSD = string(llm.CLIRef("claude", "")), tools, 2
		})
		ok(t, f.api.CreateAgentRun(id))
		f.ran(t, id, 1)
	}
	for i, noWeb := range []bool{true, false, false, true} {
		if asked[i].NoWeb != noWeb || asked[i].CostUSD != 2 || asked[i].Time != agentRunTimeout {
			t.Errorf("task %d = %+v, want NoWeb %v", i, asked[i], noWeb)
		}
	}
}

func TestACLITaskThatNeverStartsSaysSo(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, true, func(uncliengine.Task, *CLIChat) (uncliengine.TaskResult, error) {
		return uncliengine.TaskResult{}, errors.New("Goose can't be kept off the web")
	})
	id := f.agentCard(t, func(cfg *core.AgentConfig) { cfg.LLM = string(llm.CLIRef("goose", "")) })

	ok(t, f.api.CreateAgentRun(id))
	run := f.ran(t, id, 1).Runs[0]
	if run.Status != agent.RunFailure || run.Error != "the CLI couldn't start: Goose can't be kept off the web" {
		t.Errorf("the run = %+v", run)
	}
}

func TestACLITaskWithNoReportIsAFailedRun(t *testing.T) {
	f := newFixture(t)
	f.withCLI(t, true, func(_ uncliengine.Task, tools *CLIChat) (uncliengine.TaskResult, error) {
		tools.Tools.Call(context.Background(), llm.ToolCall{Name: "retitle", Arguments: map[string]any{"title": "Watched"}})
		return uncliengine.TaskResult{Answer: " \n"}, nil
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
