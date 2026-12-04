package llm

import "github.com/harvey-withington/bruv-2.0/app/internal/core"

// RoutePreviewRequest asks how a router would treat a message. It
// carries the settings being edited rather than naming what is saved, so
// the answer reflects changes not yet saved.
type RoutePreviewRequest struct {
	Routing LLMRouting `json:"routing"`
	// AccountIDs are the provider accounts, in order of preference.
	AccountIDs   []string `json:"account_ids"`
	RouterID     string   `json:"router_id"`
	Task         Task     `json:"task"`
	Message      string   `json:"message"`
	ToolsOffered bool     `json:"tools_offered"`
	// ContextTokens stands in for the conversation so far.
	ContextTokens int `json:"context_tokens,omitempty"`
}

// RoutePreview is how a router would treat a message: how it scores, and
// the model the router would pick. No model is called.
type RoutePreview struct {
	Assessment RouteAssessment `json:"assessment"`
	// ModelID is the pick; empty when no model is usable, and Via,
	// RuleIndex and RuleName are then empty too.
	ModelID   string   `json:"model_id"`
	Via       RouteVia `json:"via,omitempty"`
	RuleIndex int      `json:"rule_index,omitempty"` // 1-based
	RuleName  string   `json:"rule_name,omitempty"`
}

// PreviewRoute runs a router against a sample message.
func PreviewRoute(req RoutePreviewRequest) (RoutePreview, error) {
	router := req.Routing.router(req.RouterID)
	if router == nil {
		return RoutePreview{}, core.Errorf(core.ErrNotFound, "no router with id %q", req.RouterID)
	}
	if router.Kind == "" {
		router.Kind = RouterRules
	}
	accounts := make([]account, 0, len(req.AccountIDs))
	for _, id := range req.AccountIDs {
		accounts = append(accounts, account{ID: id})
	}
	r := &resolver{routing: req.Routing, accounts: accounts, req: SelectRequest{
		Task: req.Task, UserMessage: req.Message, ContextTokens: req.ContextTokens, ToolsOffered: req.ToolsOffered,
	}}
	candidates := r.candidates()
	if len(candidates) == 0 {
		return RoutePreview{Assessment: Assess(r.routeRequest(), *router)}, nil
	}
	result, err := route(*router, r.routeRequest(), candidates)
	if err != nil {
		return RoutePreview{}, core.Errorf(core.ErrInvalid, "the router %q can't decide: %v", router.Name, err)
	}
	return RoutePreview{
		Assessment: result.assessment,
		ModelID:    result.modelID,
		Via:        result.via,
		RuleIndex:  result.ruleIndex,
		RuleName:   result.ruleName,
	}, nil
}
