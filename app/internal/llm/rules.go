package llm

import (
	"fmt"
	"slices"
	"strings"
)

// RouteVia says how a router arrived at its pick, for the UI to word.
type RouteVia string

const (
	ViaRule     RouteVia = "rule"     // a rule matched
	ViaFallback RouteVia = "fallback" // no rule did; the router's fallback
	ViaFirst    RouteVia = "first"    // nothing named was usable; the first model that was
)

// routed is a router's pick.
type routed struct {
	modelID    string
	via        RouteVia
	ruleIndex  int // 1-based
	ruleName   string
	assessment RouteAssessment
}

// route picks a model for a request from the candidates, which come in
// order of preference. The request is scored, then the rules are walked
// top to bottom: the first whose conditions all hold and whose target
// names a candidate wins. A router never calls a model to decide.
func route(router LLMRouter, req RouteRequest, candidates []LLMModel) (routed, error) {
	if router.Kind != RouterRules {
		return routed{}, fmt.Errorf("unknown router kind %q", router.Kind)
	}
	if len(candidates) == 0 {
		return routed{}, fmt.Errorf("no model is usable")
	}
	assessment := Assess(req, router)
	lower := strings.ToLower(req.UserMessage)

	for i, rule := range router.Rules {
		if !ruleMatches(rule, req, assessment, lower) {
			continue
		}
		if id := resolveTarget(rule.Target, candidates); id != "" {
			return routed{modelID: id, via: ViaRule, ruleIndex: i + 1, ruleName: rule.Name, assessment: assessment}, nil
		}
	}

	fallback := router.Fallback
	if fallback == "" {
		fallback = RefTo(RefTier, string(TierBalanced))
	}
	if id := resolveTarget(fallback, candidates); id != "" {
		return routed{modelID: id, via: ViaFallback, assessment: assessment}, nil
	}
	return routed{modelID: candidates[0].ID, via: ViaFirst, assessment: assessment}, nil
}

func ruleMatches(rule RoutingRule, req RouteRequest, assessment RouteAssessment, lowerMessage string) bool {
	if len(rule.Tasks) > 0 && !slices.Contains(rule.Tasks, req.Task) {
		return false
	}
	if len(rule.Bands) > 0 && !slices.Contains(rule.Bands, assessment.Band) {
		return false
	}
	if rule.MinTokens > 0 && assessment.MessageTokens < rule.MinTokens {
		return false
	}
	if rule.MaxTokens > 0 && assessment.MessageTokens > rule.MaxTokens {
		return false
	}
	if len(rule.Keywords) > 0 && len(matchedKeywords(lowerMessage, rule.Keywords, 1)) == 0 {
		return false
	}
	switch rule.Tools {
	case ToolsYes:
		return req.ToolsOffered
	case ToolsNo:
		return !req.ToolsOffered
	}
	return true
}

// resolveTarget is the candidate a model or tier ref names; "" when it
// names none: a model that isn't a candidate, or a tier with nobody in
// it.
func resolveTarget(target ModelRef, candidates []LLMModel) string {
	kind, id := target.Parse()
	for _, candidate := range candidates {
		if (kind == RefModel && candidate.ID == id) || (kind == RefTier && string(candidate.Tier) == id) {
			return candidate.ID
		}
	}
	return ""
}

// NewRouter is a router to start from, not yet saved: a rule for each
// band, aimed at the tier to match.
func NewRouter(name string) LLMRouter {
	rule := func(band ComplexityBand, tier ModelTier) RoutingRule {
		return RoutingRule{ID: newID(), Bands: []ComplexityBand{band}, Target: RefTo(RefTier, string(tier))}
	}
	return LLMRouter{
		ID:   newID(),
		Name: strings.TrimSpace(name),
		Kind: RouterRules,
		Rules: []RoutingRule{
			rule(BandLow, TierFast),
			rule(BandMedium, TierBalanced),
			rule(BandHigh, TierPowerful),
		},
		Fallback:   RefTo(RefTier, string(TierBalanced)),
		Thresholds: ComplexityThresholds{Medium: DefaultMediumThreshold, High: DefaultHighThreshold},
	}
}
