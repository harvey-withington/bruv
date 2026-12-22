package llm

import "strings"

// ModelRef names what serves an AI request, as one string a select box,
// a JSON field and Go all carry alike:
//
//	"model:<id>"   a model in the registry
//	"router:<id>"  a router, which picks a model per request
//	"tier:<tier>"  the first usable model of a tier (router targets)
//	""             inherit from the next level (task, then default)
type ModelRef string

// RefKind is the part of a ModelRef before the colon.
type RefKind string

const (
	RefNone   RefKind = ""
	RefModel  RefKind = "model"
	RefRouter RefKind = "router"
	RefTier   RefKind = "tier"
)

// Parse splits a ref into its kind and id. A ref that isn't one parses
// as RefNone, which every caller reads as "inherit".
func (r ModelRef) Parse() (RefKind, string) {
	kind, id, ok := strings.Cut(string(r), ":")
	if !ok || id == "" {
		return RefNone, ""
	}
	switch RefKind(kind) {
	case RefModel, RefRouter, RefTier:
		return RefKind(kind), id
	}
	return RefNone, ""
}

// CLIRefPrefix starts a ref to a CLI run through UNCLI (decision 0011):
// "cli:<provider>" for the CLI's own model, "cli:<provider>/<model>".
// Only an agent takes one, and Parse reads it as RefNone: routing never
// picks a CLI.
const CLIRefPrefix = "cli:"

// CLIRef is a ref to a CLI and, unless blank, one of its models.
func CLIRef(provider, model string) ModelRef {
	if model == "" {
		return ModelRef(CLIRefPrefix + provider)
	}
	return ModelRef(CLIRefPrefix + provider + "/" + model)
}

// CLI reads a ref to a CLI; false for any other.
func (r ModelRef) CLI() (provider, model string, ok bool) {
	rest, ok := strings.CutPrefix(string(r), CLIRefPrefix)
	if !ok {
		return "", "", false
	}
	provider, model, _ = strings.Cut(rest, "/")
	return provider, model, provider != ""
}

// RefTo builds a ref of the given kind.
func RefTo(kind RefKind, id string) ModelRef { return ModelRef(string(kind) + ":" + id) }

// ModelTier is a coarse class of capability and cost that routers aim at.
type ModelTier string

const (
	TierFast     ModelTier = "fast"
	TierBalanced ModelTier = "balanced"
	TierPowerful ModelTier = "powerful"
)

// Valid reports whether t is one of the three tiers.
func (t ModelTier) Valid() bool {
	return t == TierFast || t == TierBalanced || t == TierPowerful
}

// LLMModel is one model set up on a provider account.
type LLMModel struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	// Name is the model as the provider knows it: what goes on the wire.
	Name          string    `json:"name"`
	Label         string    `json:"label,omitempty"`
	Tier          ModelTier `json:"tier"`
	SupportsTools bool      `json:"supports_tools"`
	Enabled       bool      `json:"enabled"`
}

// RouterKind selects a routing engine.
type RouterKind string

// RouterRules is the one engine there is: score the request, then walk
// the user's rules.
const RouterRules RouterKind = "rules"

// LLMRouter is a router the user has set up.
type LLMRouter struct {
	ID    string        `json:"id"`
	Name  string        `json:"name"`
	Kind  RouterKind    `json:"kind"`
	Rules []RoutingRule `json:"rules,omitempty"`
	// Fallback serves a request no rule matched: a model or a tier.
	// Empty is tier:balanced.
	Fallback   ModelRef             `json:"fallback,omitempty"`
	Thresholds ComplexityThresholds `json:"thresholds"`
	// The keyword lists of the complexity score; absent, the built-in
	// ones are used.
	ReasoningKeywords []string `json:"reasoning_keywords,omitempty"`
	LightKeywords     []string `json:"light_keywords,omitempty"`
}

// ComplexityThresholds are the scores at which a request becomes medium
// and high. Zero is the default (30 and 60).
type ComplexityThresholds struct {
	Medium int `json:"medium,omitempty"`
	High   int `json:"high,omitempty"`
}

// ComplexityBand is the score's coarse verdict.
type ComplexityBand string

const (
	BandLow    ComplexityBand = "low"
	BandMedium ComplexityBand = "medium"
	BandHigh   ComplexityBand = "high"
)

// ToolsCondition limits a rule to requests that do, or don't, offer tools.
type ToolsCondition string

const (
	ToolsAny ToolsCondition = ""
	ToolsYes ToolsCondition = "yes"
	ToolsNo  ToolsCondition = "no"
)

// RoutingRule is one row of a rules router. Every condition that is set
// must hold; one that isn't matches anything.
type RoutingRule struct {
	ID    string           `json:"id"`
	Name  string           `json:"name,omitempty"`
	Tasks []Task           `json:"tasks,omitempty"`
	Bands []ComplexityBand `json:"bands,omitempty"`
	// MinTokens and MaxTokens bound the user's message, estimated.
	MinTokens int            `json:"min_tokens,omitempty"`
	MaxTokens int            `json:"max_tokens,omitempty"`
	Keywords  []string       `json:"keywords,omitempty"`
	Tools     ToolsCondition `json:"tools,omitempty"`
	// Target is a model or a tier.
	Target ModelRef `json:"target"`
}

// Task is a kind of AI work. Settings attach a model choice to each.
type Task string

const (
	TaskCardChat     Task = "card_chat"
	TaskProjectChat  Task = "project_chat"
	TaskCardPopulate Task = "card_populate" // "Create with AI" in quick capture
	TaskAgentRun     Task = "agent_run"
)

// Tasks lists every task, in the order settings show them.
var Tasks = []Task{TaskCardChat, TaskProjectChat, TaskCardPopulate, TaskAgentRun}

// LLMRouting is the model registry and who serves what
// (llm_routing.json).
type LLMRouting struct {
	Models  []LLMModel  `json:"models"`
	Routers []LLMRouter `json:"routers"`
	// Default serves a task that has no choice of its own.
	Default ModelRef `json:"default,omitempty"`
	// Tasks maps a Task to its choice.
	Tasks map[string]ModelRef `json:"tasks"`
}

// model is the registry's model with this id, or nil.
func (r *LLMRouting) model(id string) *LLMModel {
	for i := range r.Models {
		if r.Models[i].ID == id {
			return &r.Models[i]
		}
	}
	return nil
}

// router is the router with this id, or nil.
func (r *LLMRouting) router(id string) *LLMRouter {
	for i := range r.Routers {
		if r.Routers[i].ID == id {
			return &r.Routers[i]
		}
	}
	return nil
}
