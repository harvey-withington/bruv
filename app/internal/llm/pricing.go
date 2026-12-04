package llm

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"strings"
)

// Prices is a price list: the built-in one with a data folder's own
// entries over it.
type Prices map[string]ModelPricing

// DefaultPrices is the built-in price list.
func DefaultPrices() Prices { return maps.Clone(Prices(defaultPricing)) }

// LoadPrices is the built-in list with the entries of the file at path
// over it. The file is hand-edited, so one that can't be read or parsed
// is reported and otherwise ignored: a typo there must not stop a chat.
func LoadPrices(path string) Prices {
	prices := DefaultPrices()
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return prices
	}
	var custom map[string]ModelPricing
	if err == nil {
		err = json.Unmarshal(raw, &custom)
	}
	if err != nil {
		slog.Warn("couldn't read the custom prices; using the built-in ones", "path", path, "err", err)
		return prices
	}
	maps.Copy(prices, custom)
	return prices
}

// For is the price of a model, and whether the list knows it. A name the
// list doesn't hold is matched without its vendor prefix
// ("anthropic/claude-opus-5") and then by the longest entry it starts
// with ("claude-haiku-4-5-20251001", "llama3.1:8b"); failing both it gets the fallback.
func (p Prices) For(model string) (ModelPricing, bool) {
	if price, ok := p[model]; ok {
		return price, true
	}
	name := model[strings.LastIndex(model, "/")+1:]
	if price, ok := p[name]; ok {
		return price, true
	}
	best := ""
	for known := range p {
		if len(known) > len(best) && (strings.HasPrefix(name, known+"-") || strings.HasPrefix(name, known+":")) {
			best = known
		}
	}
	if best != "" {
		return p[best], true
	}
	return fallbackPricing, false
}

// Cost is what a call cost, in US dollars: the prompt at the input price
// and the reply at the output price. Cached prompt tokens are priced as
// ordinary input, so a cached conversation costs less than this says.
func (p Prices) Cost(model string, usage Usage) float64 {
	price, _ := p.For(model)
	return (price.InputPerMTok*float64(usage.PromptTokens) + price.OutputPerMTok*float64(usage.CompletionTokens)) / 1_000_000
}

// Estimate is what a number of tokens costs when all that is known is
// the total: a blend of 60% input and 40% output. It is what budgets
// kept as a single token count are costed with.
func (p Prices) Estimate(model string, tokens int) float64 {
	price, _ := p.For(model)
	blended := price.InputPerMTok*0.6 + price.OutputPerMTok*0.4
	return blended * float64(tokens) / 1_000_000
}
