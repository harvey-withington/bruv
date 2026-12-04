package llm

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestListModelsAsksEachProviderItsOwnWay(t *testing.T) {
	t.Run("anthropic", func(t *testing.T) {
		api := provider(t, ok(`{"data":[
			{"id":"claude-sonnet-5","display_name":"Claude Sonnet 5"},
			{"id":"claude-haiku-4-5","display_name":"Claude Haiku 4.5"},
			{"id":"claude-opus-5","display_name":"Claude Opus 5"}
		],"has_more":false}`))
		models, err := ListModels(background, Anthropic, "sk-ant", "", Options{HTTP: api})
		if err != nil {
			t.Fatal(err)
		}
		got := api.only()
		wantEqual(t, "method", got.method, "GET")
		wantEqual(t, "url", got.url, "https://api.anthropic.com/v1/models?limit=1000")
		wantEqual(t, "x-api-key", got.header.Get("x-api-key"), "sk-ant")
		wantEqual(t, "anthropic-version", got.header.Get("anthropic-version"), "2023-06-01")
		wantEqual(t, "models", models, []DiscoveredModel{
			{ID: "claude-haiku-4-5", Label: "Claude Haiku 4.5", Tier: TierFast},
			{ID: "claude-opus-5", Label: "Claude Opus 5", Tier: TierPowerful},
			{ID: "claude-sonnet-5", Label: "Claude Sonnet 5", Tier: TierBalanced},
		})
	})

	t.Run("openai", func(t *testing.T) {
		api := provider(t, ok(`{"object":"list","data":[{"id":"gpt-5.5","object":"model"},{"id":"gpt-5.4-mini","object":"model"}]}`))
		models, err := ListModels(background, OpenAI, "sk-key", "", Options{HTTP: api})
		if err != nil {
			t.Fatal(err)
		}
		got := api.only()
		wantEqual(t, "url", got.url, "https://api.openai.com/v1/models")
		wantEqual(t, "authorization", got.header.Get("Authorization"), "Bearer sk-key")
		wantEqual(t, "models", models, []DiscoveredModel{{ID: "gpt-5.4-mini", Tier: TierFast}, {ID: "gpt-5.5", Tier: TierBalanced}})
	})

	t.Run("openai-compatible", func(t *testing.T) {
		// OpenRouter names its models in "name".
		api := provider(t, ok(`{"data":[{"id":"meta/llama-3.3-70b","name":"Llama 3.3 70B"}]}`))
		models, err := ListModels(background, OpenAICompatible, "", "https://openrouter.ai/api/v1/", Options{HTTP: api})
		if err != nil {
			t.Fatal(err)
		}
		got := api.only()
		wantEqual(t, "url", got.url, "https://openrouter.ai/api/v1/models")
		if _, signed := got.header["Authorization"]; signed {
			t.Error("a request with no key carries an Authorization header")
		}
		wantEqual(t, "models", models, []DiscoveredModel{{ID: "meta/llama-3.3-70b", Label: "Llama 3.3 70B", Tier: TierPowerful}})

		if _, err := ListModels(background, OpenAICompatible, "", "", Options{HTTP: provider(t)}); err == nil {
			t.Error("a compatible provider with no address was asked for its models")
		}
	})

	t.Run("ollama", func(t *testing.T) {
		api := provider(t, ok(`{"models":[{"name":"qwen3:8b","size":1},{"name":"llama3.1:latest","size":2}]}`))
		models, err := ListModels(background, Ollama, "", "", Options{HTTP: api})
		if err != nil {
			t.Fatal(err)
		}
		wantEqual(t, "url", api.only().url, "http://localhost:11434/api/tags")
		wantEqual(t, "models", models, []DiscoveredModel{{ID: "llama3.1:latest", Tier: TierBalanced}, {ID: "qwen3:8b", Tier: TierFast}})
	})

	t.Run("none is a list, and a refusal is a failure", func(t *testing.T) {
		models, err := ListModels(background, Ollama, "", "", Options{HTTP: provider(t, ok(`{"models":[]}`))})
		if err != nil || models == nil || len(models) != 0 {
			t.Errorf("models = %v, %v; want an empty list", models, err)
		}
		_, err = ListModels(background, OpenAI, "bad", "", Options{HTTP: provider(t, failure(401, `{"error":{"message":"Incorrect API key provided"}}`))})
		wantFailure(t, err, ErrAuth)
		if _, err := ListModels(background, "gemini", "", "", Options{}); err == nil {
			t.Error("an unknown provider was asked for its models")
		}
	})
}

func TestGuessModelTier(t *testing.T) {
	for name, want := range map[string]ModelTier{
		"gpt-5.5":           TierBalanced,
		"gpt-5.4-mini":      TierFast,
		"gpt-5-nano":        TierFast,
		"claude-opus-5":     TierPowerful,
		"claude-fable-5-2":  TierPowerful,
		"claude-sonnet-5":   TierBalanced,
		"Claude-Haiku-4-5":  TierFast,
		"gemini-2.5-flash":  TierFast,
		"gemini-2.5-pro":    TierPowerful,
		"llama3.3:70b":      TierPowerful,
		"llama3.2:3b":       TierFast,
		"mistral-large":     TierPowerful,
		"something-unknown": TierBalanced,
	} {
		wantEqual(t, "tier of "+name, GuessModelTier(name), want)
	}
}

func TestEveryProviderIsDescribed(t *testing.T) {
	described := Providers()
	wantEqual(t, "how many", len(described), len(ProviderKinds))
	for _, info := range described {
		if !ValidProvider(info.Kind) || info.Label == "" {
			t.Errorf("%+v is not a provider with a name", info)
		}
		// Only an endpoint BRUV can't know has no address of its own.
		if (info.DefaultBaseURL == "") != (info.Kind == OpenAICompatible) {
			t.Errorf("%s: default address %q", info.Kind, info.DefaultBaseURL)
		}
		if model := info.DefaultModel; model != "" {
			if _, known := DefaultPrices().For(model); !known {
				t.Errorf("%s starts on %s, which the price list doesn't know", info.Kind, model)
			}
		}
	}
	wantEqual(t, "ollama takes no key", described[2], ProviderInfo{
		Kind: Ollama, Label: "Ollama", DefaultBaseURL: "http://localhost:11434", DefaultModel: "llama3.1", UsesKey: false,
	})
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestPrices(t *testing.T) {
	prices := DefaultPrices()

	for model, want := range map[string]ModelPricing{
		"claude-opus-5":             {InputPerMTok: 5, OutputPerMTok: 25},
		"gpt-5.4-mini":              {InputPerMTok: 0.75, OutputPerMTok: 4.5},
		"claude-haiku-4-5-20251001": {InputPerMTok: 1, OutputPerMTok: 5},    // a dated snapshot
		"anthropic/claude-sonnet-5": {InputPerMTok: 2, OutputPerMTok: 10},   // a vendor prefix
		"gpt-5-mini-2025-08-07":     {InputPerMTok: 0.25, OutputPerMTok: 2}, // the longest entry it starts with
		"llama3.1:8b":               {},                                     // a local tag is free
	} {
		got, known := prices.For(model)
		if !known || got != want {
			t.Errorf("price of %s = %+v (known: %v), want %+v", model, got, known, want)
		}
	}
	if got, known := prices.For("mystery-model"); known || got != fallbackPricing {
		t.Errorf("an unknown model is priced %+v (known: %v), want the fallback", got, known)
	}
	// "gpt-5" must not swallow a model that merely starts with its letters.
	if _, known := prices.For("gpt-50"); known {
		t.Error("gpt-50 was priced as gpt-5")
	}

	usage := Usage{PromptTokens: 1_000_000, CompletionTokens: 200_000, TotalTokens: 1_200_000}
	if got := prices.Cost("claude-opus-5", usage); !near(got, 5+5) {
		t.Errorf("cost = %v, want 10", got)
	}
	// 60% at the input price, 40% at the output price.
	if got := prices.Estimate("claude-opus-5", 1_000_000); !near(got, 0.6*5+0.4*25) {
		t.Errorf("estimate = %v, want 13", got)
	}
	if got := prices.Estimate("mystery-model", 500_000); !near(got, (0.6*1+0.4*3)/2) {
		t.Errorf("estimate for an unknown model = %v, want 0.9", got)
	}
	if got := prices.Cost("llama3.1", usage); got != 0 {
		t.Errorf("a local model cost %v", got)
	}
}

func TestLoadPricesPutsTheFileOverTheBuiltInList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pricing.json")

	if got := LoadPrices(path); len(got) != len(defaultPricing) {
		t.Errorf("with no file there are %d prices, want the %d built in", len(got), len(defaultPricing))
	}

	custom := `{"gpt-5.5": {"input_per_mtok": 1, "output_per_mtok": 2}, "house-model": {"input_per_mtok": 0.5, "output_per_mtok": 0.5}}`
	if err := os.WriteFile(path, []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	prices := LoadPrices(path)
	wantEqual(t, "an overridden price", prices["gpt-5.5"], ModelPricing{InputPerMTok: 1, OutputPerMTok: 2})
	wantEqual(t, "an added price", prices["house-model"], ModelPricing{InputPerMTok: 0.5, OutputPerMTok: 0.5})
	wantEqual(t, "an untouched price", prices["gpt-5.4"], defaultPricing["gpt-5.4"])
	wantEqual(t, "the built-in list is left alone", defaultPricing["gpt-5.5"], ModelPricing{InputPerMTok: 5, OutputPerMTok: 30})

	// A typo in a hand-edited file must not stop anything.
	if err := os.WriteFile(path, []byte(`{"gpt-5.5": `), 0o600); err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "with a broken file", LoadPrices(path)["gpt-5.5"], defaultPricing["gpt-5.5"])
}

func TestUsageAdds(t *testing.T) {
	a := Usage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12, CacheReadTokens: 4}
	b := Usage{PromptTokens: 20, CompletionTokens: 3, TotalTokens: 23, CacheWriteTokens: 5}
	wantEqual(t, "sum", a.Add(b), Usage{PromptTokens: 30, CompletionTokens: 5, TotalTokens: 35, CacheReadTokens: 4, CacheWriteTokens: 5})
}
