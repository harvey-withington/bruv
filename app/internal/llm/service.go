package llm

import (
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// Service is the AI setup of one BRUV: how the AI behaves, the provider
// accounts and their keys, the models and routers, and from those, which
// model serves a turn. It keeps the files BRUV 1.0 kept, in the same
// shape, so an older data folder carries over as it is:
//
//	llm_config.json    how the AI behaves (LLMConfig)
//	llm_accounts.json  the provider accounts; keys only without a keychain
//	llm_routing.json   models, routers and who serves what (LLMRouting)
//	pricing.json       hand-written prices over the built-in ones
type Service struct {
	mu           sync.Mutex // guards the files
	configPath   string
	accountsPath string
	routingPath  string
	pricingPath  string
	secrets      SecretStore
	http         Doer
	// keysMoved is set once the keys an older build left in the accounts
	// file have been offered to the keychain.
	keysMoved bool
}

// ServiceOptions are what a Service is opened with.
type ServiceOptions struct {
	// Data is the data folder the files live in.
	Data datadir.Dir
	// Secrets keeps the API keys; nil keeps them in the accounts file.
	Secrets SecretStore
	// HTTP reaches the providers; nil is http.DefaultClient.
	HTTP Doer
}

// Open is the AI setup kept in a data folder. Nothing is read or written
// until it is asked for.
func Open(opts ServiceOptions) (*Service, error) {
	s := &Service{secrets: opts.Secrets, http: opts.HTTP}
	if s.secrets == nil {
		s.secrets = NoSecrets()
	}
	for name, path := range map[string]*string{
		"llm_config.json":   &s.configPath,
		"llm_accounts.json": &s.accountsPath,
		"llm_routing.json":  &s.routingPath,
		"pricing.json":      &s.pricingPath,
	} {
		found, err := opts.Data.Server(name)
		if err != nil {
			return nil, err
		}
		*path = found
	}
	return s, nil
}

// Config is how the AI behaves.
func (s *Service) Config() (LLMConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config()
}

func (s *Service) config() (LLMConfig, error) {
	config := DefaultConfig()
	if _, err := readJSON(s.configPath, &config); err != nil {
		return DefaultConfig(), err
	}
	config.tidy()
	return config, nil
}

// UpdateConfig changes how the AI behaves and returns the result.
func (s *Service) UpdateConfig(edit LLMConfigEdit) (LLMConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := s.config()
	if err != nil {
		return config, err
	}
	next := config
	if err := next.apply(edit); err != nil {
		return config, err
	}
	if err := writeKeys(s.configPath, next); err != nil {
		return config, err
	}
	return next, nil
}

// legacy is the single provider an old llm_config.json may still name.
func (s *Service) legacy() (legacyConfig, error) {
	var legacy legacyConfig
	_, err := readJSON(s.configPath, &legacy)
	return legacy, err
}

// Prices is the price list: the built-in one with pricing.json over it.
func (s *Service) Prices() Prices { return LoadPrices(s.pricingPath) }

// options are what a provider built for one of this service's accounts
// is given.
func (s *Service) options(config LLMConfig) Options {
	return Options{HTTP: s.http, PromptCacheTTL: config.PromptCache}
}
