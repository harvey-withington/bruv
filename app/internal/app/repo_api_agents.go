package app

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/harvey-withington/bruv/app/internal/agent"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
)

// CardAgent is a card's agent: how it is set up, whether it is running,
// and how its last runs went. A card that never had one reads as an
// agent switched off with nothing set (Exists false).
type CardAgent struct {
	CardID string           `json:"card_id"`
	Exists bool             `json:"exists"`
	Config core.AgentConfig `json:"config"`
	// Running is true while a run is waiting its turn or under way.
	Running bool `json:"running"`
	// Runs is the agent's history, the latest first.
	Runs []core.AgentRun `json:"runs"`
}

// AgentSummary is an agent as the list of every agent shows it.
type AgentSummary struct {
	CardID    string           `json:"card_id"`
	CardTitle string           `json:"card_title"`
	Config    core.AgentConfig `json:"config"`
	Running   bool             `json:"running"`
	// LastRun is the latest run, if it has run.
	LastRun *core.AgentRun `json:"last_run,omitempty"`
}

// AgentRunEntry is a run in the history of every agent.
type AgentRunEntry struct {
	core.AgentRun
	CardTitle string `json:"card_title"`
}

// AgentStats is what the vault's agents have done and cost.
type AgentStats struct {
	Agents    int     `json:"agents"`
	Enabled   int     `json:"enabled"`
	Runs      int     `json:"runs"`
	Succeeded int     `json:"succeeded"`
	Failed    int     `json:"failed"`
	Tokens    int     `json:"tokens"`
	CostUSD   float64 `json:"cost_usd"`
	CostToday float64 `json:"cost_today"`
	CostWeek  float64 `json:"cost_week"`
	// CostByModel is the cost by the model that ran, the dearest first.
	CostByModel []ModelCost `json:"cost_by_model"`
}

// ModelCost is what the runs on one model cost.
type ModelCost struct {
	Model   string  `json:"model"`
	CostUSD float64 `json:"cost_usd"`
}

// AgentOptions is what an agent's settings may be chosen from.
type AgentOptions struct {
	// Tools is every tool an agent may be given.
	Tools          []AgentTool `json:"tools"`
	NotifyOn       []string    `json:"notify_on"`
	NotifyChannels []string    `json:"notify_channels"`
	// CLIs are the CLIs an agent may run on, through this server's UNCLI:
	// none unless the AI settings allow it (agents_on_cli).
	CLIs []AgentModelOption `json:"clis"`
}

// SchedulePreview asks when a schedule would next run.
type SchedulePreview struct {
	Schedule  string     `json:"schedule"`
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	// ActiveWindowStart and ActiveWindowEnd are "HH:MM"; both or neither.
	ActiveWindowStart string `json:"active_window_start,omitempty"`
	ActiveWindowEnd   string `json:"active_window_end,omitempty"`
	Timezone          string `json:"timezone,omitempty"`
}

// How many runs a preview lists, and the history of every agent holds.
const (
	previewRuns     = 5
	defaultRunLimit = 100
)

// agents is the vault's agent host. A vault opened without a service has
// none.
func (a *RepoAPI) agents() (*agentHost, error) {
	if a.v.agents == nil {
		return nil, core.Errorf(core.ErrUnavailable, "agents aren't running for this vault")
	}
	return a.v.agents, nil
}

// cardAgent reads a card's agent as a client sees it.
func (a *RepoAPI) cardAgent(cardID string) (CardAgent, error) {
	if !a.v.repo.CardExists(cardID) {
		return CardAgent{}, core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	}
	file, err := a.v.repo.GetAgentConfig(cardID)
	if err != nil {
		return CardAgent{}, err
	}
	out := CardAgent{CardID: cardID, Exists: a.v.repo.HasAgent(cardID), Config: file.Config, Runs: file.Runs}
	out.Config.AllowedTools = agent.CanonicalTools(out.Config.AllowedTools)
	if out.Runs == nil {
		out.Runs = []core.AgentRun{}
	}
	if a.v.agents != nil {
		out.Running = a.v.agents.sched.IsClaimed(cardID)
	}
	return out, nil
}

// GetCardAgent returns a card's agent: its settings, whether it is running, and its run history. A card with no agent reads as one switched off with nothing set.
func (a *RepoAPI) GetCardAgent(cardID string) (CardAgent, error) {
	return a.cardAgent(cardID)
}

// UpdateCardAgent saves a card's agent as the editor holds it, making the agent if the card had none. When it last ran, what it has cost and whether it is running are the server's to say and are kept as they are; sending a cost of 0 resets what it has cost. The next run is worked out from the schedule.
func (a *RepoAPI) UpdateCardAgent(cardID string, config core.AgentConfig) (CardAgent, error) {
	now := a.now()
	err := a.saveAgent(cardID, func(cfg *core.AgentConfig) error {
		merged := agent.MergeEdit(*cfg, config)
		if err := agent.Validate(merged, now); err != nil {
			return core.Errorf(core.ErrInvalid, "%v", err)
		}
		agent.Settle(&merged, now)
		*cfg = merged
		return nil
	})
	if err != nil {
		return CardAgent{}, err
	}
	return a.cardAgent(cardID)
}

// now is the time by the service's clock.
func (a *RepoAPI) now() time.Time {
	if a.v.agents != nil {
		return a.v.agents.svc.now()
	}
	return time.Now()
}

// saveAgent changes a card's agent on a fresh read of it, so what a run
// wrote meanwhile is kept, making the agent if the card had none; then
// the index and every client are told.
func (a *RepoAPI) saveAgent(cardID string, change func(cfg *core.AgentConfig) error) error {
	r := a.v.repo
	if !r.CardExists(cardID) {
		return core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	}
	saved, err := r.UpdateAgentConfig(cardID, change)
	if errors.Is(err, repo.ErrAgentNotFound) {
		fresh := core.AgentConfig{Status: core.AgentStatusDisabled, AllowedTools: []string{}}
		if err := change(&fresh); err != nil {
			return err
		}
		saved, err = &fresh, r.SaveAgentConfig(cardID, fresh)
	}
	if err != nil {
		return err
	}
	if host := a.v.agents; host != nil {
		host.indexed(cardID, saved)
		host.changed(cardID)
	}
	return nil
}

// DeleteCardAgent removes a card's agent and its run history, stopping a run under way. The card is left a plain card.
func (a *RepoAPI) DeleteCardAgent(cardID string) error {
	a.forgetAgent(cardID)
	if host := a.v.agents; host != nil {
		host.indexed(cardID, &core.AgentConfig{})
		host.changed(cardID)
	}
	return nil
}

// forgetAgent stops a card's run and deletes its agent and history.
func (a *RepoAPI) forgetAgent(cardID string) {
	if host := a.v.agents; host != nil {
		host.sched.Cancel(cardID)
	}
	_ = a.v.repo.DeleteAgent(cardID)
}

// CreateAgentRun runs a card's agent now, whatever its schedule says. The run is not waited for: agent.changed says when it starts and ends. The agent must be switched on and have a goal, and can have only one run at a time.
func (a *RepoAPI) CreateAgentRun(cardID string) error {
	host, err := a.agents()
	if err != nil {
		return err
	}
	return host.trigger(cardID)
}

// DeleteAgentRun stops the run of a card's agent, waiting or under way, and reports whether there was one to stop. A stopped run is recorded as cancelled, not failed.
func (a *RepoAPI) DeleteAgentRun(cardID string) (bool, error) {
	host, err := a.agents()
	if err != nil {
		return false, err
	}
	return host.stop(cardID), nil
}

// DeleteAgentHistory clears the run history of a card's agent. Its settings stay.
func (a *RepoAPI) DeleteAgentHistory(cardID string) error {
	if err := a.v.repo.ClearAgentRuns(cardID); err != nil {
		return err
	}
	if host := a.v.agents; host != nil {
		host.changed(cardID)
	}
	return nil
}

// eachAgent calls fn with every agent worth showing: one that is set up,
// or has run. An agent whose file can't be read is passed over.
func (a *RepoAPI) eachAgent(fn func(cardID string, file *core.AgentFile)) error {
	ids, err := a.v.repo.ListAgentCardIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		file, err := a.v.repo.GetAgentConfig(id)
		if err != nil || (agent.IsBlank(file.Config) && len(file.Runs) == 0) {
			continue
		}
		fn(id, file)
	}
	return nil
}

// ListAgents returns every agent in the vault, by its card's title.
func (a *RepoAPI) ListAgents() ([]AgentSummary, error) {
	out := []AgentSummary{}
	err := a.eachAgent(func(cardID string, file *core.AgentFile) {
		summary := AgentSummary{CardID: cardID, CardTitle: cmp.Or(a.cardTitle(cardID), cardID), Config: file.Config}
		if a.v.agents != nil {
			summary.Running = a.v.agents.sched.IsClaimed(cardID)
		}
		if len(file.Runs) > 0 {
			summary.LastRun = &file.Runs[0]
		}
		out = append(out, summary)
	})
	slices.SortFunc(out, func(x, y AgentSummary) int {
		return cmp.Or(cmp.Compare(x.CardTitle, y.CardTitle), cmp.Compare(x.CardID, y.CardID))
	})
	return out, err
}

// ListAgentRuns returns the latest runs of every agent in the vault, the latest first. A limit of 0 is 100.
func (a *RepoAPI) ListAgentRuns(limit int) ([]AgentRunEntry, error) {
	if limit <= 0 {
		limit = defaultRunLimit
	}
	out := []AgentRunEntry{}
	err := a.eachAgent(func(cardID string, file *core.AgentFile) {
		title := cmp.Or(a.cardTitle(cardID), cardID)
		for _, run := range file.Runs {
			run.CardID = cardID
			run.CostUSD = a.runCost(run)
			out = append(out, AgentRunEntry{AgentRun: run, CardTitle: title})
		}
	})
	slices.SortStableFunc(out, func(x, y AgentRunEntry) int { return y.StartedAt.Compare(x.StartedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, err
}

// runCost is what a run cost: as recorded, or, for a run from before
// costs were kept, estimated from its tokens at today's prices.
func (a *RepoAPI) runCost(run core.AgentRun) float64 {
	if run.CostUSD > 0 || run.TokensUsed == 0 || a.v.agents == nil {
		return run.CostUSD
	}
	return a.v.agents.svc.llm.Prices().Estimate(run.ModelUsed, run.TokensUsed)
}

// GetAgentStats returns what the vault's agents have done and cost, over the run history each still holds.
func (a *RepoAPI) GetAgentStats() (AgentStats, error) {
	stats := AgentStats{CostByModel: []ModelCost{}}
	now := a.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	week := now.AddDate(0, 0, -7)
	byModel := map[string]float64{}
	err := a.eachAgent(func(_ string, file *core.AgentFile) {
		stats.Agents++
		if file.Config.Enabled {
			stats.Enabled++
		}
		for _, run := range file.Runs {
			stats.Runs++
			stats.Tokens += run.TokensUsed
			switch run.Status {
			case agent.RunSuccess:
				stats.Succeeded++
			case agent.RunFailure:
				stats.Failed++
			}
			cost := a.runCost(run)
			stats.CostUSD += cost
			if run.ModelUsed != "" {
				byModel[run.ModelUsed] += cost
			}
			if !run.StartedAt.Before(today) {
				stats.CostToday += cost
			}
			if run.StartedAt.After(week) {
				stats.CostWeek += cost
			}
		}
	})
	for model, cost := range byModel {
		stats.CostByModel = append(stats.CostByModel, ModelCost{Model: model, CostUSD: cost})
	}
	slices.SortFunc(stats.CostByModel, func(x, y ModelCost) int {
		return cmp.Or(cmp.Compare(y.CostUSD, x.CostUSD), cmp.Compare(x.Model, y.Model))
	})
	return stats, err
}

// ListAgentScheduleRuns returns the next few times a schedule would run, fewer when its end date comes sooner. A schedule that can't be read is refused with why.
func (a *RepoAPI) ListAgentScheduleRuns(preview SchedulePreview) ([]time.Time, error) {
	timing := agent.Timing{
		Start: preview.StartDate, End: preview.EndDate, Zone: preview.Timezone,
		WindowStart: preview.ActiveWindowStart, WindowEnd: preview.ActiveWindowEnd,
	}
	runs, err := agent.Preview(preview.Schedule, a.now(), timing, previewRuns)
	if err != nil {
		return nil, core.Errorf(core.ErrInvalid, "%v", err)
	}
	return runs, nil
}

// GetAgentOptions returns what an agent's settings may be chosen from: the tools it may be given, when and where it may notify, and the CLIs it may run on.
func (a *RepoAPI) GetAgentOptions() (AgentOptions, error) {
	options := AgentOptions{Tools: []AgentTool{}, NotifyOn: agent.NotifyTriggers, NotifyChannels: agent.NotifyChannels, CLIs: []AgentModelOption{}}
	if host := a.v.agents; host != nil {
		options.CLIs = append(options.CLIs, host.svc.agentCLIOptions()...)
		if kit := host.toolkit(); kit != nil {
			options.Tools = kit.Options(&Tools{RepoAPI: a})
		}
		// What the vault's MCP servers offer, while they are running.
		if external := host.external(); external != nil {
			for _, tool := range external.Tools() {
				options.Tools = append(options.Tools, AgentTool{ID: tool.ID, Description: tool.Description, Group: ExternalToolGroup + tool.Server, Writes: true})
			}
		}
	}
	return options, nil
}

// GetAgentScheduler returns whether the vault's scheduled runs are paused, and how many runs are waiting or under way.
func (a *RepoAPI) GetAgentScheduler() (AgentScheduler, error) {
	host, err := a.agents()
	if err != nil {
		return AgentScheduler{}, err
	}
	return host.scheduler(), nil
}

// UpdateAgentScheduler pauses the vault's scheduled runs, or lets them go again. Runs under way carry on, and a run asked for by hand still starts. A restart lets them go.
func (a *RepoAPI) UpdateAgentScheduler(paused bool) (AgentScheduler, error) {
	host, err := a.agents()
	if err != nil {
		return AgentScheduler{}, err
	}
	host.sched.SetPaused(paused)
	state := host.scheduler()
	a.v.hub.Publish(TopicAgentSchedulerChanged, AgentSchedulerChanged(state))
	if !paused {
		go host.sched.Tick() // what came due meanwhile runs now, not at the next look
	}
	return state, nil
}

func (h *agentHost) scheduler() AgentScheduler {
	return AgentScheduler{Paused: h.sched.Paused(), Running: h.sched.Claimed()}
}
