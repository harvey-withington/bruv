package llm

import "strings"

// This file is everything BRUV knows about the outside world of models
// that it can't ask a provider for: where each kind of provider lives,
// the model to start with, what models cost, and how to guess a model's
// tier from its name. It is data; it goes stale; this is the one place
// to refresh it. (Last refreshed 2026-12-05.)

// providerInfo is what is known about a kind of provider.
type providerInfo struct {
	label string
	// baseURL is where the provider's API is unless an account says
	// otherwise; empty when an account must say.
	baseURL string
	// defaultModel is the model to start with when none is chosen.
	defaultModel string
}

var providers = map[ProviderKind]providerInfo{
	Anthropic: {label: "Anthropic", baseURL: "https://api.anthropic.com", defaultModel: "claude-opus-5"},
	OpenAI:    {label: "OpenAI", baseURL: "https://api.openai.com/v1", defaultModel: "gpt-5.5"},
	// llama3.1 is the smallest Llama that calls tools, which chat and
	// agents rely on; plain llama3 ignores them without a word.
	Ollama:           {label: "Ollama", baseURL: "http://localhost:11434", defaultModel: "llama3.1"},
	OpenAICompatible: {label: "OpenAI-compatible"},
}

// ProviderKinds lists the kinds of provider, in the order offered.
var ProviderKinds = []ProviderKind{Anthropic, OpenAI, Ollama, OpenAICompatible}

// ProviderInfo is what a form needs to know about a kind of provider.
type ProviderInfo struct {
	Kind  ProviderKind `json:"kind"`
	Label string       `json:"label"`
	// DefaultBaseURL is where the provider's API is unless an account
	// says otherwise; empty when an account must give an address.
	DefaultBaseURL string `json:"default_base_url"`
	// DefaultModel is the model to start with; empty when there is no
	// telling.
	DefaultModel string `json:"default_model"`
	// UsesKey is false for a provider that takes no API key at all.
	UsesKey bool `json:"uses_key"`
}

// Providers describes every kind of provider, in the order offered.
func Providers() []ProviderInfo {
	out := make([]ProviderInfo, 0, len(ProviderKinds))
	for _, kind := range ProviderKinds {
		info := providers[kind]
		out = append(out, ProviderInfo{
			Kind: kind, Label: info.label, DefaultBaseURL: info.baseURL, DefaultModel: info.defaultModel, UsesKey: kind != Ollama,
		})
	}
	return out
}

// ValidProvider reports whether kind is one BRUV can talk to.
func ValidProvider(kind ProviderKind) bool {
	_, ok := providers[kind]
	return ok
}

// providerLabel is a kind's name as a person writes it.
func providerLabel(kind ProviderKind) string {
	if info, ok := providers[kind]; ok {
		return info.label
	}
	if kind == "" {
		return "provider"
	}
	return strings.ToUpper(string(kind[:1])) + string(kind[1:])
}

func defaultBaseURL(kind ProviderKind) string { return providers[kind].baseURL }

// DefaultModel is the model a kind of provider starts with; empty when
// there is no telling (an OpenAI-compatible endpoint).
func DefaultModel(kind ProviderKind) string { return providers[kind].defaultModel }

// ModelPricing is what a model costs, in US dollars per million tokens.
type ModelPricing struct {
	InputPerMTok  float64 `json:"input_per_mtok"`
	OutputPerMTok float64 `json:"output_per_mtok"`
}

// defaultPricing is the built-in price list: standard tier, uncached.
// Older models stay listed so past runs still cost out; pricing.json in
// the data folder overrides or adds entries.
var defaultPricing = map[string]ModelPricing{
	// OpenAI
	"gpt-5.5":      {InputPerMTok: 5.00, OutputPerMTok: 30.00},
	"gpt-5.4":      {InputPerMTok: 2.50, OutputPerMTok: 15.00},
	"gpt-5.4-mini": {InputPerMTok: 0.75, OutputPerMTok: 4.50},
	"gpt-5.4-nano": {InputPerMTok: 0.20, OutputPerMTok: 1.25},
	"gpt-5.2":      {InputPerMTok: 1.75, OutputPerMTok: 14.00},
	"gpt-5.1":      {InputPerMTok: 1.25, OutputPerMTok: 10.00},
	"gpt-5":        {InputPerMTok: 1.25, OutputPerMTok: 10.00},
	"gpt-5-mini":   {InputPerMTok: 0.25, OutputPerMTok: 2.00},
	"gpt-5-nano":   {InputPerMTok: 0.05, OutputPerMTok: 0.40},
	"gpt-4.1":      {InputPerMTok: 2.00, OutputPerMTok: 8.00},
	"gpt-4.1-mini": {InputPerMTok: 0.40, OutputPerMTok: 1.60},
	"gpt-4.1-nano": {InputPerMTok: 0.10, OutputPerMTok: 0.40},
	"gpt-4o":       {InputPerMTok: 2.50, OutputPerMTok: 10.00},
	"gpt-4o-mini":  {InputPerMTok: 0.15, OutputPerMTok: 0.60},
	// Anthropic: what 1.0 listed
	"claude-fable-5-1":          {InputPerMTok: 10.00, OutputPerMTok: 50.00},
	"claude-opus-5":             {InputPerMTok: 5.00, OutputPerMTok: 25.00},
	"claude-opus-4-8":           {InputPerMTok: 5.00, OutputPerMTok: 25.00},
	"claude-sonnet-5":           {InputPerMTok: 2.00, OutputPerMTok: 10.00},
	"claude-sonnet-4-6":         {InputPerMTok: 3.00, OutputPerMTok: 15.00},
	"claude-haiku-4-5":          {InputPerMTok: 1.00, OutputPerMTok: 5.00},
	"claude-sonnet-4-20250514":  {InputPerMTok: 3.00, OutputPerMTok: 15.00},
	"claude-opus-4-20250514":    {InputPerMTok: 15.00, OutputPerMTok: 75.00},
	"claude-3-5-haiku-20241022": {InputPerMTok: 0.80, OutputPerMTok: 4.00},
	// Anthropic: released since
	"claude-fable-5-2":  {InputPerMTok: 8.00, OutputPerMTok: 40.00},
	"claude-fable-5":    {InputPerMTok: 10.00, OutputPerMTok: 50.00},
	"claude-opus-5-5":   {InputPerMTok: 4.00, OutputPerMTok: 20.00},
	"claude-opus-4-7":   {InputPerMTok: 5.00, OutputPerMTok: 25.00},
	"claude-opus-4-6":   {InputPerMTok: 5.00, OutputPerMTok: 25.00},
	"claude-sonnet-5-5": {InputPerMTok: 2.00, OutputPerMTok: 10.00},
	"claude-haiku-5-5":  {InputPerMTok: 0.10, OutputPerMTok: 0.50},
	// Local
	"llama3.1": {InputPerMTok: 0.00, OutputPerMTok: 0.00},
	"llama3":   {InputPerMTok: 0.00, OutputPerMTok: 0.00},
}

// fallbackPricing prices a model the list doesn't know.
var fallbackPricing = ModelPricing{InputPerMTok: 1.00, OutputPerMTok: 3.00}

// The parts of a model's name that give its tier away. Fast is looked
// for first: "gpt-5.4-mini" is fast, whatever else its name holds.
var (
	fastNameParts     = []string{"mini", "nano", "haiku", "flash", "lite", "small", "tiny", ":1b", ":3b", "-1b", "-3b", "8b"}
	powerfulNameParts = []string{"opus", "fable", "-pro", "ultra", "large", "70b", "405b"}
)

// GuessModelTier classes a model by its name. Only a starting point: the
// tier is the user's to set.
func GuessModelTier(name string) ModelTier {
	lower := strings.ToLower(name)
	if hasNamePart(lower, fastNameParts) {
		return TierFast
	}
	if hasNamePart(lower, powerfulNameParts) {
		return TierPowerful
	}
	return TierBalanced
}

// hasNamePart reports whether a model's name holds one of the parts. A
// part that is a word must start one: the "mini" in "gemini" is not a
// size.
func hasNamePart(name string, parts []string) bool {
	for _, part := range parts {
		for from := 0; ; {
			at := strings.Index(name[from:], part)
			if at < 0 {
				break
			}
			at += from
			if !isLetter(part[0]) || at == 0 || !isLetter(name[at-1]) {
				return true
			}
			from = at + 1
		}
	}
	return false
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' }
