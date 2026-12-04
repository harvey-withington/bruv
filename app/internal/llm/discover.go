package llm

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// discoverTimeout bounds asking a provider for its models.
const discoverTimeout = 20 * time.Second

// DiscoveredModel is a model a provider says it offers.
type DiscoveredModel struct {
	ID string `json:"id"`
	// Label is the provider's own name for it, when it has one.
	Label string `json:"label,omitempty"`
	// Tier is a guess from the name, for a form to start from.
	Tier ModelTier `json:"tier"`
}

// ListModels asks a provider which models it offers, sorted by id. It is
// also the cheapest way to find out whether an account works at all.
func ListModels(ctx context.Context, kind ProviderKind, apiKey, baseURL string, opts Options) ([]DiscoveredModel, error) {
	ctx, cancel := context.WithTimeout(ctx, discoverTimeout)
	defer cancel()
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	models := []DiscoveredModel{}
	switch kind {
	case Ollama:
		var listed struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := ollamaTransport(baseURL, opts).sendJSON(ctx, http.MethodGet, "/api/tags", nil, &listed); err != nil {
			return nil, err
		}
		for _, m := range listed.Models {
			models = append(models, DiscoveredModel{ID: m.Name})
		}
	case Anthropic, OpenAI, OpenAICompatible:
		// All three answer {data: [{id}]}; Anthropic adds display_name
		// and OpenRouter name.
		var listed struct {
			Data []struct {
				ID          string `json:"id"`
				DisplayName string `json:"display_name"`
				Name        string `json:"name"`
			} `json:"data"`
		}
		via, path := openAITransport(kind, apiKey, baseURL, opts), "/models"
		if kind == Anthropic {
			via, path = anthropicTransport(apiKey, baseURL, opts), "/v1/models?limit=1000"
		} else if kind == OpenAICompatible && baseURL == "" {
			return nil, fmt.Errorf("an OpenAI-compatible provider needs an address")
		}
		if err := via.sendJSON(ctx, http.MethodGet, path, nil, &listed); err != nil {
			return nil, err
		}
		for _, m := range listed.Data {
			label := m.DisplayName
			if label == "" {
				label = m.Name
			}
			models = append(models, DiscoveredModel{ID: m.ID, Label: label})
		}
	default:
		return nil, fmt.Errorf("unknown provider %q", kind)
	}

	for i := range models {
		models[i].Tier = GuessModelTier(models[i].ID)
	}
	slices.SortFunc(models, func(a, b DiscoveredModel) int { return strings.Compare(a.ID, b.ID) })
	return models, nil
}
