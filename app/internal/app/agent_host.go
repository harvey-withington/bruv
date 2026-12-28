package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/notify"
	"github.com/harvey-withington/bruv/app/internal/repo"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
	"github.com/harvey-withington/bruv/app/internal/webtool"
)

// AgentToolsRequest describes the run a set of tools is wanted for.
type AgentToolsRequest struct {
	// Vault is the vault the tools work on, the whole of it: an agent is
	// not held to a project. What they change is logged as the model's
	// doing.
	Vault *Tools
	// CardID is the card whose agent is running.
	CardID string
	// Allowed is the tools the agent was given; it is offered no other.
	Allowed []string
	// Web runs the web tools; nil offers none.
	Web *webtool.Client
	// Notify sends the user a notification from the agent.
	Notify func(title, body string)
	// Guard watches the run's calls: a call it has seen is not run again.
	Guard *agent.Guard
	// External is the tools of the vault's MCP servers; nil offers none.
	External ExternalTools
}

// AgentTool is a tool an agent may be given.
type AgentTool struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	// Group says where the tool comes from: "agent" (about its own run),
	// "web", "board", or "mcp:<server>" for one of an MCP server's.
	Group string `json:"group"`
	// Writes is true when the tool changes something.
	Writes bool `json:"writes"`
}

// AgentToolkit is where agents' tools come from.
type AgentToolkit struct {
	// Toolset builds the tools for a run.
	Toolset func(AgentToolsRequest) chat.Toolset
	// Options is every tool an agent of the vault may be given.
	Options func(vault *Tools) []AgentTool
}

var (
	agentToolsMu sync.RWMutex
	agentTools   *AgentToolkit
)

// RegisterAgentTools says where agents' tools come from, as
// RegisterChatTools does for chats. A build without it still runs
// agents, which can then only write a report.
func RegisterAgentTools(kit AgentToolkit) {
	agentToolsMu.Lock()
	defer agentToolsMu.Unlock()
	agentTools = &kit
}

func registeredAgentTools() *AgentToolkit {
	agentToolsMu.RLock()
	defer agentToolsMu.RUnlock()
	return agentTools
}

const (
	// TopicAgentChanged: a card's agent was set up, changed or removed,
	// or a run of it started or ended. Reload that agent.
	TopicAgentChanged = "agent.changed"
	// TopicAgentSchedulerChanged: scheduled runs were paused or let go.
	TopicAgentSchedulerChanged = "agentscheduler.changed"

	sourceAgent  = "agent"
	sourceBudget = "budget"

	// agentRunTimeout is the longest a run may take. A run is many calls
	// to a model, and a model on the user's own machine is slow.
	agentRunTimeout = 15 * time.Minute

	agentWrapUp = "You have used all of this run's turns and cannot call any more tools. " +
		"Report now: what you completed, what you did not get to, and anything the user should check."
	agentFallback = "The run stopped at its turn limit before the agent wrote a report."
)

// AgentChanged is TopicAgentChanged's payload.
type AgentChanged struct {
	CardID string `json:"card_id"`
	// Running is true while a run is waiting its turn or under way.
	Running bool `json:"running"`
}

// AgentScheduler is whether a vault's scheduled runs are held back, and
// how many runs are waiting or under way.
type AgentScheduler struct {
	Paused  bool `json:"paused"`
	Running int  `json:"running"`
}

// AgentSchedulerChanged is TopicAgentSchedulerChanged's payload: the
// scheduler as it is now.
type AgentSchedulerChanged AgentScheduler

// agentHost is one vault's agents: the scheduler that runs them and what
// a run is given to work with.
type agentHost struct {
	svc   *Service
	v     *vault
	sched *agent.Scheduler

	// What a run runs on. Tests replace them: no test calls a provider
	// or the web.
	selectModel func(llm.SelectRequest) (*llm.Selection, error)
	kit         *AgentToolkit // nil is whatever is registered
	web         *webtool.Client
	// price is what a call cost, in US dollars.
	price func(selected *llm.Selection, usage llm.Usage) float64
	// cliRuns are the runs under way on a CLI (agent_cli.go), and cliTask
	// has one's CLI do it: nil is this server's UNCLI.
	cliRuns agentCLIRuns
	cliTask func(context.Context, uncliengine.Task) (uncliengine.TaskResult, error)
}

// watchAgents starts the vault's agents: those due run now, and the rest
// as they come due, until the vault closes.
func (s *Service) watchAgents(v *vault) {
	h := &agentHost{svc: s, v: v, selectModel: s.llm.Select, web: webtool.New(nil)}
	h.price = func(selected *llm.Selection, usage llm.Usage) float64 { return selected.Cost(usage) }
	// Run history is personal and never in the vault, which may be
	// shared: it is kept beside the chats, under the vault's id.
	probe, err := s.data.Server("runs", v.repo.Manifest.ID, "probe.json")
	if err == nil {
		err = v.repo.SetRunsDir(filepath.Dir(probe))
	}
	if err != nil {
		slog.Warn("agents: run history stays in the vault", "err", err)
	}
	h.sched = agent.NewScheduler(h.due, h.execute)
	h.sched.Done = h.changed
	v.agents = h
	h.sched.Start(agentPollInterval)
}

// external is the tools of the vault's MCP servers, when it has any.
func (h *agentHost) external() ExternalTools {
	if h.v.mcp == nil {
		return nil
	}
	return h.v.mcp
}

// agentPollInterval is how often a vault's agents are checked. The
// package's tests make it an hour, so that only the checks they ask for
// happen.
var agentPollInterval = agent.PollInterval

// close ends every run and waits for each to be recorded. It runs before
// the vault's feed and index close.
func (h *agentHost) close() {
	if h != nil {
		h.sched.Stop()
	}
}

func (h *agentHost) toolkit() *AgentToolkit {
	if h.kit != nil {
		return h.kit
	}
	return registeredAgentTools()
}

// api is the vault as an agent host reads and writes it.
func (h *agentHost) api() *RepoAPI {
	return &RepoAPI{v: h.v, repos: h.svc.registry, urls: h.svc.urls}
}

// changed tells every client an agent is not as it was.
func (h *agentHost) changed(cardID string) {
	h.v.hub.Publish(TopicAgentChanged, AgentChanged{CardID: cardID, Running: h.sched.IsClaimed(cardID)})
}

// indexed brings the index's copy of an agent's state up to date.
func (h *agentHost) indexed(cardID string, cfg *core.AgentConfig) {
	next := ""
	if cfg.NextRunAt != nil {
		next = cfg.NextRunAt.Format(time.RFC3339)
	}
	if err := h.v.index.UpdateAgentIndex(cardID, cfg.Enabled, string(cfg.Status), next); err != nil {
		slog.Warn("agents: couldn't index the agent", "card", cardID, "err", err)
	}
}

// due is the agents to run now. Looking is also when an agent past its
// end date is switched off, and one left "running" by a crash is put
// right.
func (h *agentHost) due() []string {
	ids, err := h.v.repo.ListAgentCardIDs()
	if err != nil {
		slog.Warn("agents: couldn't list the agents", "err", err)
		return nil
	}
	now := h.svc.now()
	var due []string
	for _, id := range ids {
		file, err := h.v.repo.GetAgentConfig(id)
		if err != nil {
			continue
		}
		switch agent.Check(file.Config, now, h.sched.IsClaimed(id)) {
		case agent.Run:
			// An agent whose card is missing (deleted, or not synced
			// yet) never runs; its file is left for the card to arrive.
			if h.v.repo.CardExists(id) {
				due = append(due, id)
			}
		case agent.Expire:
			h.patch(id, func(cfg *core.AgentConfig) {
				if cfg.EndDate != nil && now.After(*cfg.EndDate) {
					cfg.Enabled, cfg.Status, cfg.NextRunAt = false, core.AgentStatusDisabled, nil
				}
			})
		case agent.Unstick:
			slog.Warn("agents: a run was left unfinished; the agent is idle again", "card", id)
			h.patch(id, unstick)
		}
	}
	return due
}

// unstick puts an agent that says it is running, and isn't, back to idle.
func unstick(cfg *core.AgentConfig) {
	if cfg.Status == core.AgentStatusRunning {
		cfg.Status, cfg.RunStartedAt = core.AgentStatusIdle, nil
	}
}

// patch makes a change of the host's own to an agent's settings, on a
// fresh read. An agent that is gone is passed over.
func (h *agentHost) patch(cardID string, change func(cfg *core.AgentConfig)) {
	cfg, err := h.v.repo.UpdateAgentConfig(cardID, func(cfg *core.AgentConfig) error {
		change(cfg)
		return nil
	})
	if err != nil {
		if !errors.Is(err, repo.ErrAgentNotFound) {
			slog.Error("agents: couldn't save the agent", "card", cardID, "err", err)
		}
		return
	}
	h.indexed(cardID, cfg)
	h.changed(cardID)
}

// trigger runs an agent now, whatever its schedule says. It must be one
// that could run: switched on, with a goal.
func (h *agentHost) trigger(cardID string) error {
	file, err := h.v.repo.GetAgentConfig(cardID)
	if err != nil {
		return err
	}
	switch {
	case !h.v.repo.CardExists(cardID):
		return core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	case strings.TrimSpace(file.Config.Goal) == "":
		return core.Errorf(core.ErrInvalid, "this card's agent has no goal yet")
	case !file.Config.Enabled:
		return core.Errorf(core.ErrInvalid, "this card's agent is switched off")
	}
	if err := h.sched.Trigger(cardID); err != nil {
		return err
	}
	h.changed(cardID)
	return nil
}

// stop ends an agent's run, waiting or under way, and reports whether
// there was anything to end. With none, an agent left "running" by a
// crash is put back to idle.
func (h *agentHost) stop(cardID string) bool {
	if found, _ := h.sched.Cancel(cardID); found {
		return true
	}
	file, err := h.v.repo.GetAgentConfig(cardID)
	if err != nil || file.Config.Status != core.AgentStatusRunning {
		return false
	}
	h.patch(cardID, unstick)
	return true
}

var (
	errAgentOff      = errors.New("the agent is switched off")
	errAgentCardGone = errors.New("the agent's card is gone")
)

// agentGone reports whether a save failed because the agent or its card
// is no longer there.
func agentGone(err error) bool {
	return errors.Is(err, repo.ErrAgentNotFound) || errors.Is(err, errAgentCardGone)
}

// execute is one run of an agent, from marking it running to recording
// how it went. The scheduler calls it, one at a time for each agent.
func (h *agentHost) execute(ctx context.Context, cardID string) {
	r := h.v.repo
	startedAt := h.svc.now().UTC()
	cfg, err := r.UpdateAgentConfig(cardID, func(cfg *core.AgentConfig) error {
		switch {
		case !cfg.Enabled:
			return errAgentOff
		case !r.CardExists(cardID):
			return errAgentCardGone
		}
		cfg.Status, cfg.RunStartedAt = core.AgentStatusRunning, &startedAt
		return nil
	})
	if err != nil {
		// Not marked running, so not run: a crash part-way would
		// otherwise leave nothing on disk to say a run had begun.
		if !errors.Is(err, errAgentOff) && !agentGone(err) {
			slog.Error("agents: run skipped, the agent couldn't be marked running", "card", cardID, "err", err)
		}
		return
	}
	h.indexed(cardID, cfg)
	h.changed(cardID)
	afterStart := h.stamp(cardID, agent.StartValues(), nil)

	// A run is a failure until it is known to have finished: one that
	// panics is still recorded, and must not be recorded as a success.
	run := core.AgentRun{
		ID: uuid.NewString()[:8], CardID: cardID, StartedAt: startedAt,
		Status: agent.RunFailure, Error: "the run stopped unexpectedly (internal error)",
	}
	var failure agent.Failure
	defer func() {
		finishedAt := h.svc.now().UTC()
		run.FinishedAt = &finishedAt
		h.finish(cardID, run, failure, afterStart)
	}()
	if provider, model, ok := llm.ModelRef(cfg.LLM).CLI(); ok {
		failure = h.runCLI(ctx, *cfg, &run, provider, model)
		return
	}
	failure = h.run(ctx, *cfg, &run)
}

// run asks the model to pursue the agent's goal and settles the run's
// record from how that went.
func (h *agentHost) run(ctx context.Context, cfg core.AgentConfig, run *core.AgentRun) agent.Failure {
	fail := func(format string, a ...any) agent.Failure {
		run.Error = fmt.Sprintf(format, a...)
		return agent.Failure{}
	}
	card, err := h.v.repo.GetCard(run.CardID)
	if err != nil {
		return fail("the card couldn't be read: %v", err)
	}
	config, err := h.svc.llm.Config()
	if err != nil {
		return fail("the AI's settings can't be read: %v", err)
	}
	now := h.svc.now()
	system := agent.Prompt(agent.PromptContext{
		Now: now, Card: *card, Config: cfg, UserContext: config.Context,
		VaultName: h.v.repo.Manifest.Name, VaultDescription: h.v.repo.Manifest.Description,
	})

	acting := &Tools{RepoAPI: h.api()}
	guard := agent.NewGuard()
	var tools chat.Toolset
	if kit := h.toolkit(); kit != nil && len(cfg.AllowedTools) > 0 {
		tools = kit.Toolset(AgentToolsRequest{
			Vault: acting, CardID: run.CardID, Allowed: agent.CanonicalTools(cfg.AllowedTools), Web: h.web, Guard: guard, External: h.external(),
			Notify: func(title, body string) { h.notify(run.CardID, card.Title, cfg, title, body) },
		})
	}

	selected, err := h.selectModel(llm.SelectRequest{
		Task: llm.TaskAgentRun, Choice: llm.ModelRef(cfg.LLM), LegacyAccountID: cfg.LLMAccountID, LegacyModel: cfg.LLMModel,
		UserMessage: cfg.Goal, ContextTokens: llm.EstimateTokens(system),
		ToolsOffered: tools != nil && len(tools.Definitions()) > 0,
	})
	switch {
	case err != nil:
		return fail("the AI's setup can't be used: %v", err)
	case selected == nil:
		return fail("the AI isn't set up yet: add a provider and a model in Settings")
	}
	acting.llmActor = selected.Model
	run.ModelUsed, run.ProviderUsed, run.Route = selected.Model, selected.Decision.Provider, &selected.Decision

	maxTurns := cfg.MaxTurns
	if maxTurns <= 0 {
		maxTurns = core.DefaultAgentMaxTurns
	}
	budget := cfg.MaxTokensBudget
	if budget <= 0 {
		budget = agent.DefaultTokenBudget
	}
	runCtx, cancel := context.WithTimeout(ctx, agentRunTimeout)
	defer cancel()
	spent := 0
	out := chat.Run(runCtx, chat.Turn{
		System:  system,
		History: []core.ChatMessage{{ID: uuid.NewString(), Role: core.RoleUser, Content: cfg.Goal, Timestamp: now.UTC()}},
		Tools:   tools, MaxIter: maxTurns, Fallback: agentFallback, WrapUp: agentWrapUp,
		Provider: selected.Provider, Model: selected.Model, Route: &selected.Decision, Now: h.svc.now,
		Cost: func(usage llm.Usage) float64 {
			spent += usage.TotalTokens
			return h.price(selected, usage)
		},
		// A run that keeps failing, or has spent what it may, ends there.
		Halt: func() string {
			if reason := guard.StopReason(); reason != "" {
				return reason
			}
			if spent >= budget {
				return fmt.Sprintf("used its token budget (%d) before finishing; raise the budget or narrow the goal", budget)
			}
			return ""
		},
	})

	message := out.Message
	run.ToolCalls = message.ToolActions
	if message.Usage != nil {
		run.TokensUsed, run.CostUSD = message.Usage.TotalTokens, message.Usage.CostUSD
	}
	if message.Role == core.RoleAssistant {
		run.Summary = message.Content
	}
	switch {
	case ctx.Err() != nil:
		// Stopped by the user, or the vault is closing: not a failure, so
		// no retry and nobody told it failed.
		run.Status, run.Error = agent.RunCancelled, "cancelled"
	case runCtx.Err() != nil:
		run.Error = fmt.Sprintf("took longer than %s and was stopped", agentRunTimeout)
	case out.Err != nil:
		run.Error = llm.UserError(out.Err).Error()
		if llm.IsRateLimit(out.Err) {
			return agent.Failure{RateLimited: true, RetryAfter: llm.AsError(out.Err).RetryAfter}
		}
	case out.Halted != "":
		run.Error = out.Halted
	case message.Role != core.RoleAssistant:
		run.Error = message.Content // a turn with nothing to show says why
	case message.Notice != nil && message.Notice.Code != core.ChatNoticeOverBudget:
		// Cut off or refused: not a finished run, whatever came with it.
		run.Error = message.Notice.Text()
	case out.Exhausted:
		run.Error = fmt.Sprintf("ran out of turns (%d) before finishing; raise the agent's max turns or narrow its goal", maxTurns)
	default:
		run.Status, run.Error = agent.RunSuccess, ""
	}
	return agent.Failure{}
}

// finish records a finished run: on the agent's settings, in its
// history, on its card, and to whoever asked to be told. An agent or
// card removed during the run gets no record: writing one would bring it
// back.
func (h *agentHost) finish(cardID string, run core.AgentRun, failure agent.Failure, afterStart agent.Snapshot) {
	r := h.v.repo
	finishedAt := *run.FinishedAt
	budgetSpent := false
	cfg, err := r.UpdateAgentConfig(cardID, func(cfg *core.AgentConfig) error {
		if !r.CardExists(cardID) {
			return errAgentCardGone
		}
		budgetSpent = agent.Finish(cfg, run, finishedAt, failure, run.CostUSD)
		return nil
	})
	if agentGone(err) {
		return
	}
	if err != nil {
		slog.Error("agents: couldn't save the agent after its run", "card", cardID, "err", err)
		return
	}
	h.indexed(cardID, cfg)
	if err := r.AppendAgentRun(cardID, run); err != nil {
		slog.Error("agents: couldn't save the run", "card", cardID, "err", err)
	}
	h.stamp(cardID, agent.FinalValues(run, finishedAt), afterStart)

	told := agent.ShouldNotify(run.Status, cfg.NotifyOn) && cfg.NotifyChannel != ""
	if !budgetSpent && !told {
		return
	}
	title := ""
	if card, err := r.GetCard(cardID); err == nil {
		title = card.Title
	}
	request := notify.Request{RepoID: r.Manifest.ID, CardID: cardID, CardTitle: title}
	if budgetSpent {
		request.Source, request.Title = sourceBudget, "Budget exceeded: "+title
		request.Body = fmt.Sprintf("Agent disabled — cost $%.4f exceeded budget $%.2f", cfg.CostSpentUSD, cfg.CostBudgetUSD)
		request.Channels = notify.ParseChannels("in-app,system")
		h.svc.notifier.Send(request)
	}
	if told {
		request.Source, request.Title, request.Body = sourceAgent, fmt.Sprintf("Agent %s: %s", run.Status, title), firstNonBlank(run.Summary, run.Error)
		request.Channels = notify.ParseChannels(cfg.NotifyChannel)
		h.svc.notifier.Send(request)
	}
}

// notify sends what an agent's notify tool asked for: in the app always,
// and wherever else the agent's settings say.
func (h *agentHost) notify(cardID, cardTitle string, cfg core.AgentConfig, title, body string) {
	channels := "in-app"
	if cfg.NotifyChannel != "" {
		channels += "," + cfg.NotifyChannel
	}
	h.svc.notifier.Send(notify.Request{
		Title: title, Body: body, Source: sourceAgent, RepoID: h.v.repo.Manifest.ID,
		CardID: cardID, CardTitle: cardTitle, Channels: notify.ParseChannels(channels),
	})
}

// stamp writes a run's state onto the fields of its card that track it,
// and returns those fields as they then stand. It never fails a run.
func (h *agentHost) stamp(cardID string, values map[string]any, since agent.Snapshot) agent.Snapshot {
	changed := false
	card, err := h.v.repo.MutateCard(cardID, func(card *core.Card) error {
		if changed = agent.Stamp(card, values, since); !changed {
			return repo.ErrNoChange
		}
		return nil
	})
	if err != nil {
		slog.Warn("agents: couldn't show the run on its card", "card", cardID, "err", err)
		return nil
	}
	if changed {
		if err := h.api().cardWritten(card); err != nil {
			slog.Warn("agents: couldn't index the card", "card", cardID, "err", err)
		}
	}
	return agent.SnapshotOf(card)
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
