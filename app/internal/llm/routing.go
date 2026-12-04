package llm

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// newID is a short id for an account, model, router or rule.
func newID() string { return uuid.NewString()[:8] }

// normalize gives routing the shape the contract promises, whatever the
// file held: lists and the task map are never null, and every model has
// a tier.
func (r *LLMRouting) normalize() {
	if r.Models == nil {
		r.Models = []LLMModel{}
	}
	if r.Routers == nil {
		r.Routers = []LLMRouter{}
	}
	if r.Tasks == nil {
		r.Tasks = map[string]ModelRef{}
	}
	for i := range r.Models {
		if !r.Models[i].Tier.Valid() {
			r.Models[i].Tier = GuessModelTier(r.Models[i].Name)
		}
	}
	for i := range r.Routers {
		if r.Routers[i].Kind == "" {
			r.Routers[i].Kind = RouterRules
		}
	}
}

// clean readies routing to be saved: ids are given to what has none,
// names are trimmed, and anything that can't mean what was intended is
// refused. A ref to a model or router that isn't there is not refused:
// it is skipped when a turn is routed, and the turn says so.
func (r *LLMRouting) clean() error {
	r.normalize()
	seen := map[string]bool{}
	claim := func(id *string, what string) error {
		if *id = strings.TrimSpace(*id); *id == "" {
			*id = newID()
		}
		if seen[*id] {
			return core.Errorf(core.ErrInvalid, "two %ss share the id %q", what, *id)
		}
		seen[*id] = true
		return nil
	}

	for i := range r.Models {
		m := &r.Models[i]
		if err := claim(&m.ID, "model"); err != nil {
			return err
		}
		m.Name, m.Label = strings.TrimSpace(m.Name), strings.TrimSpace(m.Label)
		if m.Name == "" {
			return core.Errorf(core.ErrInvalid, "a model needs the name its provider knows it by")
		}
		if m.AccountID == "" {
			return core.Errorf(core.ErrInvalid, "the model %q needs a provider", m.Name)
		}
	}
	for i := range r.Routers {
		if err := r.Routers[i].clean(claim); err != nil {
			return err
		}
	}

	if !servable(r.Default) {
		return core.Errorf(core.ErrInvalid, "%q is not a model or a router", r.Default)
	}
	for task, ref := range r.Tasks {
		if ref == "" {
			delete(r.Tasks, task)
			continue
		}
		if !slices.Contains(Tasks, Task(task)) {
			return core.Errorf(core.ErrInvalid, "%q is not a task", task)
		}
		if !servable(ref) {
			return core.Errorf(core.ErrInvalid, "%q is not a model or a router", ref)
		}
	}
	return nil
}

func (router *LLMRouter) clean(claim func(id *string, what string) error) error {
	if err := claim(&router.ID, "router"); err != nil {
		return err
	}
	if router.Name = strings.TrimSpace(router.Name); router.Name == "" {
		return core.Errorf(core.ErrInvalid, "a router needs a name")
	}
	if router.Kind != RouterRules {
		return core.Errorf(core.ErrInvalid, "%q is not a kind of router", router.Kind)
	}
	if router.Fallback != "" && !targetable(router.Fallback) {
		return core.Errorf(core.ErrInvalid, "the router %q falls back to %q, which is not a model or a tier", router.Name, router.Fallback)
	}
	if t := router.Thresholds; t.Medium < 0 || t.High < 0 || t.Medium > 100 || t.High > 100 {
		return core.Errorf(core.ErrInvalid, "the router %q needs thresholds between 0 and 100", router.Name)
	}
	for i := range router.Rules {
		rule := &router.Rules[i]
		if err := claim(&rule.ID, "rule"); err != nil {
			return err
		}
		rule.Name = strings.TrimSpace(rule.Name)
		if !targetable(rule.Target) {
			return core.Errorf(core.ErrInvalid, "rule %d of the router %q needs a model or a tier to send to", i+1, router.Name)
		}
		for _, band := range rule.Bands {
			if band != BandLow && band != BandMedium && band != BandHigh {
				return core.Errorf(core.ErrInvalid, "%q is not a complexity band", band)
			}
		}
		for _, task := range rule.Tasks {
			if !slices.Contains(Tasks, task) {
				return core.Errorf(core.ErrInvalid, "%q is not a task", task)
			}
		}
		if rule.Tools != ToolsAny && rule.Tools != ToolsYes && rule.Tools != ToolsNo {
			return core.Errorf(core.ErrInvalid, "%q is not a tools condition: use yes, no or nothing", rule.Tools)
		}
		if rule.MinTokens < 0 || rule.MaxTokens < 0 {
			return core.Errorf(core.ErrInvalid, "rule %d of the router %q has a negative size", i+1, router.Name)
		}
	}
	return nil
}

// servable reports whether ref may serve a task: nothing (inherit), a
// model, a router or a tier.
func servable(ref ModelRef) bool {
	kind, _ := ref.Parse()
	return ref == "" || kind != RefNone
}

// targetable reports whether ref may be a router's target: a model, or a
// tier there is.
func targetable(ref ModelRef) bool {
	kind, id := ref.Parse()
	return kind == RefModel || (kind == RefTier && ModelTier(id).Valid())
}

// routingFromAccounts is the registry of a data folder from before there
// was one: each account's model (or its kind's usual one) becomes a
// model, and the default account's is the default.
func routingFromAccounts(accounts []account, defaultID string) LLMRouting {
	routing := LLMRouting{}
	for _, a := range accounts {
		name := a.Model
		if name == "" {
			name = DefaultModel(a.Provider)
		}
		if name == "" {
			continue
		}
		model := LLMModel{
			ID:            newID(),
			AccountID:     a.ID,
			Name:          name,
			Tier:          GuessModelTier(name),
			SupportsTools: true,
			Enabled:       true,
		}
		routing.Models = append(routing.Models, model)
		if a.ID == defaultID {
			routing.Default = RefTo(RefModel, model.ID)
		}
	}
	routing.normalize()
	return routing
}
