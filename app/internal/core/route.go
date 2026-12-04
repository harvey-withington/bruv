package core

// RouteDecision records how one AI turn chose its model: the model that
// served it, the settings level the choice came from, and — when a
// router picked — how. Structured so each surface localizes the
// explanation.
type RouteDecision struct {
	ModelID       string `json:"model_id,omitempty"` // registry id; "" for legacy / ad-hoc
	Model         string `json:"model"`              // provider model id sent on the wire
	ModelLabel    string `json:"model_label,omitempty"`
	Provider      string `json:"provider"` // provider kind
	ProviderLabel string `json:"provider_label,omitempty"`
	// Source is the settings level the choice came from: "override"
	// (this chat / this agent), "task", "default", "first" (first
	// enabled model) or "legacy" (pre-routing config).
	Source string `json:"source"`
	// Router fields, set when a router picked the model.
	RouterID   string `json:"router_id,omitempty"`
	RouterName string `json:"router_name,omitempty"`
	Via        string `json:"via,omitempty"`        // "rule" | "fallback" | "first"
	RuleIndex  int    `json:"rule_index,omitempty"` // 1-based
	RuleName   string `json:"rule_name,omitempty"`
	Band       string `json:"band,omitempty"`
	Score      *int   `json:"score,omitempty"`
	// Skipped lists higher-precedence choices that could not be used,
	// so "why isn't my chat using X" has an answer.
	Skipped []SkippedChoice `json:"skipped,omitempty"`
}

// SkippedChoice is a model choice passed over during resolution.
type SkippedChoice struct {
	Source string `json:"source"`
	Ref    string `json:"ref"`
	// Why: "missing" (deleted model/router), "disabled", "no_account",
	// "no_eligible" (router had no usable model), "router_error".
	Why string `json:"why"`
}
