package llm

import (
	"context"
	"slices"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Routing is the model registry and who serves what.
func (s *Service) Routing() (LLMRouting, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.routing()
}

// routing reads the registry. A data folder from before there was one
// has it built from its accounts, and saved, the first time it is read.
// The caller holds mu.
func (s *Service) routing() (LLMRouting, error) {
	var routing LLMRouting
	exists, err := readJSON(s.routingPath, &routing)
	if err != nil {
		return LLMRouting{}, err
	}
	if exists {
		routing.normalize()
		return routing, nil
	}
	accounts, err := s.records()
	if err != nil {
		return LLMRouting{}, err
	}
	legacy, err := s.legacy()
	if err != nil {
		return LLMRouting{}, err
	}
	r := &resolver{accounts: accounts}
	defaultID := ""
	if r.account(legacy.DefaultAccountID) != nil {
		defaultID = legacy.DefaultAccountID
	} else if a := r.defaultAccount(); a != nil {
		defaultID = a.ID
	}
	routing = routingFromAccounts(accounts, defaultID)
	return routing, writeJSON(s.routingPath, routing)
}

// SaveRouting replaces the registry and returns it as saved: with ids
// given to whatever had none.
func (s *Service) SaveRouting(routing LLMRouting) (LLMRouting, error) {
	if err := routing.clean(); err != nil {
		return LLMRouting{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return routing, writeJSON(s.routingPath, routing)
}

// Configured reports whether a turn has anything to run on: an enabled
// model on an account that exists or, with no accounts at all, the
// single provider of an old config.
func (s *Service) Configured() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	accounts, err := s.records()
	if err != nil {
		return false, err
	}
	routing, err := s.routing()
	if err != nil {
		return false, err
	}
	if len(accounts) == 0 {
		legacy, err := s.legacy()
		return ValidProvider(legacy.Provider), err
	}
	return slices.ContainsFunc(routing.Models, func(m LLMModel) bool {
		return m.Enabled && slices.ContainsFunc(accounts, func(a account) bool { return a.ID == m.AccountID })
	}), nil
}

// KeyStorage is where a key saved now would be kept.
func (s *Service) KeyStorage() KeyStorage {
	if s.secrets.Available() {
		return KeyInKeychain
	}
	return KeyInFile
}

// DiscoverModels asks an account's provider which models it offers.
func (s *Service) DiscoverModels(ctx context.Context, accountID string) ([]DiscoveredModel, error) {
	record, key, config, err := s.callable(accountID)
	if err != nil {
		return nil, err
	}
	return ListModels(ctx, record.Provider, key, record.BaseURL, s.options(config))
}

// testTimeout bounds the one small call a model test makes.
const testTimeout = 30 * time.Second

// LLMModelTest is the result of trying a model.
type LLMModelTest struct {
	// Model is the model as the provider named it in its answer.
	Model string `json:"model"`
	// Reply is what it said.
	Reply string `json:"reply"`
	// Usage is what the test consumed; nil when the provider didn't say.
	Usage *Usage `json:"usage,omitempty"`
}

// TestModel sends a registry model one small prompt, to find out whether
// the account, the key and the model's name all work.
func (s *Service) TestModel(ctx context.Context, modelID string) (LLMModelTest, error) {
	routing, err := s.Routing()
	if err != nil {
		return LLMModelTest{}, err
	}
	model := routing.model(modelID)
	if model == nil {
		return LLMModelTest{}, core.Errorf(core.ErrNotFound, "no model with id %q", modelID)
	}
	record, key, config, err := s.callable(model.AccountID)
	if err != nil {
		return LLMModelTest{}, err
	}
	provider, err := NewProvider(record.Provider, key, record.BaseURL, s.options(config))
	if err != nil {
		return LLMModelTest{}, core.Errorf(core.ErrInvalid, "%v", err)
	}
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	resp, err := provider.Complete(ctx, Request{
		System:   "You are a connection test. Reply with exactly: OK",
		Messages: []Message{{Role: RoleUser, Content: "Hello"}},
		Model:    model.Name,
	})
	if err != nil {
		return LLMModelTest{}, err
	}
	return LLMModelTest{Model: resp.Model, Reply: resp.Content, Usage: resp.Usage}, nil
}

// callable is an account with its key, and the config its provider is
// built with.
func (s *Service) callable(accountID string) (account, string, LLMConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := s.config()
	if err != nil {
		return account{}, "", config, err
	}
	records, err := s.records()
	if err != nil {
		return account{}, "", config, err
	}
	i := slices.IndexFunc(records, func(a account) bool { return a.ID == accountID })
	if i < 0 {
		return account{}, "", config, noAccount(accountID)
	}
	key, _ := s.key(records[i])
	return records[i], key, config, nil
}
