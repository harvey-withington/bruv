package llm

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// SelectRequest describes one AI turn to Select.
type SelectRequest struct {
	Task Task
	// Choice is the turn's own model choice (the chat's, the agent's);
	// empty inherits the task's.
	Choice ModelRef
	// LegacyAccountID and LegacyModel are an agent's choice from before
	// routing, honoured when Choice is empty.
	LegacyAccountID string
	LegacyModel     string

	// What a router scores.
	UserMessage   string
	ContextTokens int
	ToolsOffered  bool
}

// The settings levels a choice can come from (RouteDecision.Source).
const (
	SourceOverride = "override" // this chat, this agent
	SourceTask     = "task"
	SourceDefault  = "default"
	SourceFirst    = "first"  // the first enabled model
	SourceLegacy   = "legacy" // the single provider of an old config
)

// Why a choice was passed over (SkippedChoice.Why).
const (
	SkipMissing     = "missing"      // the model or router is gone
	SkipDisabled    = "disabled"     // the model is turned off
	SkipNoAccount   = "no_account"   // its provider is gone
	SkipNoEligible  = "no_eligible"  // nothing the router or tier could use
	SkipRouterError = "router_error" // the router couldn't decide
)

// Selection is the model chosen for a turn, ready to be called.
type Selection struct {
	// Config is how the AI behaves, for whoever builds the prompt.
	Config   LLMConfig
	Provider Provider
	// Model is the model as the provider knows it: Request.Model.
	Model string
	// Decision is how the model was chosen, to record with the turn.
	Decision core.RouteDecision
	prices   Prices
}

// Cost is what a call to the selected model cost, in US dollars.
func (s *Selection) Cost(usage Usage) float64 { return s.prices.Cost(s.Model, usage) }

// EstimateCost is what a number of tokens on the selected model costs
// when only the total is known.
func (s *Selection) EstimateCost(tokens int) float64 { return s.prices.Estimate(s.Model, tokens) }

// Select chooses the model for a turn. In order: the turn's own choice
// (or an agent's old account and model), the task's, the default, the
// first enabled model, and last the single provider of an old config. A
// choice that can't be used (deleted, turned off, a router with nothing
// to pick) is recorded in Decision.Skipped and the next level is tried.
//
// It returns nil and no error when nothing is set up: the AI isn't
// configured. An error means the setup is there but can't be read, or
// the provider can't be built.
func (s *Service) Select(req SelectRequest) (*Selection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := s.config()
	if err != nil {
		return nil, err
	}
	legacy, err := s.legacy()
	if err != nil {
		return nil, err
	}
	// The accounts first: read for the first time, they may take the
	// provider out of an old config, and routing is then built on them.
	accounts, err := s.records()
	if err != nil {
		return nil, err
	}
	routing, err := s.routing()
	if err != nil {
		return nil, err
	}
	if len(accounts) > 0 {
		legacy = legacyConfig{}
	}

	r := &resolver{legacy: legacy, routing: routing, accounts: accounts, req: req}
	picked := r.resolve()
	if picked == nil {
		return nil, nil
	}
	key, _ := s.key(picked.account)
	provider, err := NewProvider(picked.account.Provider, key, picked.account.BaseURL, s.options(config))
	if err != nil {
		return nil, fmt.Errorf("the provider %q can't be used: %w", picked.account.Label, err)
	}
	d := picked.decision
	slog.Info("llm model selected", "task", req.Task, "model", d.Model, "provider", d.Provider,
		"source", d.Source, "router", d.RouterName, "via", d.Via, "skipped", len(d.Skipped))
	return &Selection{Config: config, Provider: provider, Model: d.Model, Decision: d, prices: s.Prices()}, nil
}

// pick is a resolver's choice: the account to call and how it got there.
type pick struct {
	account  account
	decision core.RouteDecision
}

// resolver decides. It reads nothing and calls nothing: everything it
// needs is in it.
type resolver struct {
	legacy   legacyConfig
	routing  LLMRouting
	accounts []account
	req      SelectRequest
	skipped  []core.SkippedChoice
}

func (r *resolver) resolve() *pick {
	if r.req.Choice == "" && (r.req.LegacyAccountID != "" || r.req.LegacyModel != "") {
		if picked := r.legacyPair(); picked != nil {
			return picked
		}
	}
	for _, level := range []struct {
		ref    ModelRef
		source string
	}{
		{r.req.Choice, SourceOverride},
		{r.routing.Tasks[string(r.req.Task)], SourceTask},
		{r.routing.Default, SourceDefault},
	} {
		if level.ref == "" {
			continue
		}
		if picked := r.fromRef(level.ref, level.source); picked != nil {
			return picked
		}
	}
	for _, m := range r.orderedModels() {
		if !m.Enabled {
			continue
		}
		if a := r.account(m.AccountID); a != nil {
			return r.pick(*a, m.Name, &m, SourceFirst)
		}
	}
	if ValidProvider(r.legacy.Provider) {
		name := r.legacy.Model
		if name == "" {
			name = DefaultModel(r.legacy.Provider)
		}
		old := account{Label: providerLabel(r.legacy.Provider), Provider: r.legacy.Provider, APIKey: r.legacy.APIKey, BaseURL: r.legacy.BaseURL}
		return r.pick(old, name, nil, SourceLegacy)
	}
	return nil
}

// legacyPair resolves an agent's account and model from before routing:
// the registry's model with that account and name if there is one, and
// otherwise the name, called on that account as it stands. Nil when the
// account is gone.
func (r *resolver) legacyPair() *pick {
	a := r.account(r.req.LegacyAccountID)
	if r.req.LegacyAccountID == "" {
		a = r.defaultAccount()
	}
	if a == nil {
		r.skip(SourceOverride, "account:"+r.req.LegacyAccountID, SkipNoAccount)
		return nil
	}
	name := r.req.LegacyModel
	for i, m := range r.routing.Models {
		if m.AccountID == a.ID && (name == "" || m.Name == name) {
			return r.pick(*a, m.Name, &r.routing.Models[i], SourceOverride)
		}
	}
	if name == "" {
		name = DefaultModel(a.Provider)
	}
	if name == "" {
		r.skip(SourceOverride, "account:"+a.ID, SkipMissing)
		return nil
	}
	return r.pick(*a, name, nil, SourceOverride)
}

func (r *resolver) fromRef(ref ModelRef, source string) *pick {
	kind, id := ref.Parse()
	switch kind {
	case RefModel:
		m := r.routing.model(id)
		switch {
		case m == nil:
			r.skip(source, string(ref), SkipMissing)
		case !m.Enabled:
			r.skip(source, string(ref), SkipDisabled)
		case r.account(m.AccountID) == nil:
			r.skip(source, string(ref), SkipNoAccount)
		default:
			return r.pick(*r.account(m.AccountID), m.Name, m, source)
		}
		return nil

	case RefTier:
		m := r.routing.model(resolveTarget(ref, r.candidates()))
		if m == nil {
			r.skip(source, string(ref), SkipNoEligible)
			return nil
		}
		return r.pick(*r.account(m.AccountID), m.Name, m, source)

	case RefRouter:
		router := r.routing.router(id)
		if router == nil {
			r.skip(source, string(ref), SkipMissing)
			return nil
		}
		candidates := r.candidates()
		if len(candidates) == 0 {
			r.skip(source, string(ref), SkipNoEligible)
			return nil
		}
		result, err := route(*router, r.routeRequest(), candidates)
		m := r.routing.model(result.modelID)
		if err != nil || m == nil {
			slog.Warn("llm router failed", "router", router.Name, "err", err)
			r.skip(source, string(ref), SkipRouterError)
			return nil
		}
		picked := r.pick(*r.account(m.AccountID), m.Name, m, source)
		d := &picked.decision
		d.RouterID, d.RouterName = router.ID, router.Name
		d.Via, d.RuleIndex, d.RuleName = string(result.via), result.ruleIndex, result.ruleName
		score := result.assessment.Score
		d.Score, d.Band = &score, string(result.assessment.Band)
		return picked
	}
	r.skip(source, string(ref), SkipMissing)
	return nil
}

func (r *resolver) routeRequest() RouteRequest {
	return RouteRequest{Task: r.req.Task, UserMessage: r.req.UserMessage, ContextTokens: r.req.ContextTokens, ToolsOffered: r.req.ToolsOffered}
}

func (r *resolver) account(id string) *account {
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			return &r.accounts[i]
		}
	}
	return nil
}

// defaultAccount is the account marked default, or the first.
func (r *resolver) defaultAccount() *account {
	for i := range r.accounts {
		if r.accounts[i].IsDefault {
			return &r.accounts[i]
		}
	}
	if len(r.accounts) > 0 {
		return &r.accounts[0]
	}
	return nil
}

// orderedModels is the registry in order of preference: by account, in
// the order the user put the accounts, and within an account in the
// registry's own order. Models of an account that is gone come last.
func (r *resolver) orderedModels() []LLMModel {
	rank := func(m LLMModel) int {
		if i := slices.IndexFunc(r.accounts, func(a account) bool { return a.ID == m.AccountID }); i >= 0 {
			return i
		}
		return len(r.accounts)
	}
	models := slices.Clone(r.routing.Models)
	slices.SortStableFunc(models, func(a, b LLMModel) int { return rank(a) - rank(b) })
	return models
}

// candidates are the models a router or a tier may pick for this turn:
// enabled, on an account that exists, and able to call tools when the
// turn offers them.
func (r *resolver) candidates() []LLMModel {
	out := []LLMModel{}
	for _, m := range r.orderedModels() {
		if m.Enabled && r.account(m.AccountID) != nil && (m.SupportsTools || !r.req.ToolsOffered) {
			out = append(out, m)
		}
	}
	return out
}

func (r *resolver) skip(source, ref, why string) {
	r.skipped = append(r.skipped, core.SkippedChoice{Source: source, Ref: ref, Why: why})
}

func (r *resolver) pick(a account, name string, m *LLMModel, source string) *pick {
	d := core.RouteDecision{
		Model:         name,
		Provider:      string(a.Provider),
		ProviderLabel: a.Label,
		Source:        source,
		Skipped:       r.skipped,
	}
	if m != nil {
		d.ModelID, d.ModelLabel = m.ID, m.Label
	}
	return &pick{account: a, decision: d}
}
