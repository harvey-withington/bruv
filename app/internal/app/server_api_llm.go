package app

import (
	"context"

	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// newSecretStore is where a service keeps API keys: the keychain of the
// machine it runs on. Tests set one that isn't.
var newSecretStore = llm.OSKeychain

// The groups of AI settings a settings.changed event can name.
const (
	SettingsLLMConfig   SettingsKind = "llm_config"
	SettingsLLMAccounts SettingsKind = "llm_accounts"
	SettingsLLMRouting  SettingsKind = "llm_routing"
)

// LLMStatus says whether the AI has anything to run on.
type LLMStatus struct {
	// Configured is true when a turn would find a model: an enabled
	// model on a provider that exists.
	Configured bool `json:"configured"`
	// KeyStorage is where an API key saved now would be kept: the OS
	// keychain, or the data folder when the machine has no usable one.
	KeyStorage llm.KeyStorage `json:"key_storage"`
}

// LLMProviderSummary is a provider account as a model picker needs it.
type LLMProviderSummary struct {
	ID       string           `json:"id"`
	Label    string           `json:"label"`
	Provider llm.ProviderKind `json:"provider"`
}

// LLMRegistry is everything a model picker needs in one answer: the
// models, routers and assignments, and the providers the models are on,
// in order of preference.
type LLMRegistry struct {
	Routing   llm.LLMRouting       `json:"routing"`
	Providers []LLMProviderSummary `json:"providers"`
}

// GetLLMConfig returns how the AI behaves: its mode, the user's context
// for it, the chat budget and the prompt cache time.
func (a *ServerAPI) GetLLMConfig() (llm.LLMConfig, error) {
	return a.svc.llm.Config()
}

// UpdateLLMConfig changes how the AI behaves and returns the settings as
// saved.
func (a *ServerAPI) UpdateLLMConfig(edit llm.LLMConfigEdit) (llm.LLMConfig, error) {
	config, err := a.svc.llm.UpdateConfig(edit)
	return config, a.settingsChanged(SettingsLLMConfig, err)
}

// GetLLMStatus reports whether the AI is set up, and where API keys are
// kept on this server.
func (a *ServerAPI) GetLLMStatus() (LLMStatus, error) {
	configured, err := a.svc.llm.Configured()
	return LLMStatus{Configured: configured, KeyStorage: a.svc.llm.KeyStorage()}, err
}

// ListLLMProviderKinds lists the kinds of provider an account can be,
// with what a form needs to offer each.
func (a *ServerAPI) ListLLMProviderKinds() []llm.ProviderInfo {
	return llm.Providers()
}

// ListLLMAccounts lists the provider accounts, in order of preference.
// An account's API key is never returned: has_key says there is one.
func (a *ServerAPI) ListLLMAccounts() ([]llm.LLMAccount, error) {
	return a.svc.llm.Accounts()
}

// CreateLLMAccount adds a provider account, last in the order. Its API
// key goes to the OS keychain when there is one.
func (a *ServerAPI) CreateLLMAccount(draft llm.LLMAccountDraft) (llm.LLMAccount, error) {
	account, err := a.svc.llm.CreateAccount(draft)
	return account, a.settingsChanged(SettingsLLMAccounts, err)
}

// UpdateLLMAccount changes a provider account. An api_key of "" forgets
// the key; so does changing the address without sending a key.
func (a *ServerAPI) UpdateLLMAccount(id string, edit llm.LLMAccountEdit) (llm.LLMAccount, error) {
	account, err := a.svc.llm.UpdateAccount(id, edit)
	return account, a.settingsChanged(SettingsLLMAccounts, err)
}

// DeleteLLMAccount removes a provider account, its API key and the
// models set up on it.
func (a *ServerAPI) DeleteLLMAccount(id string) error {
	if err := a.svc.llm.DeleteAccount(id); err != nil {
		return err
	}
	a.svc.broadcast(ServerTopicSettingsChanged, SettingsChanged{Kind: SettingsLLMAccounts})
	a.svc.broadcast(ServerTopicSettingsChanged, SettingsChanged{Kind: SettingsLLMRouting})
	return nil
}

// ReorderLLMAccounts sets the providers' order of preference: when
// nothing else chooses a model, the first provider's are tried first.
func (a *ServerAPI) ReorderLLMAccounts(ids []string) error {
	return a.settingsChanged(SettingsLLMAccounts, a.svc.llm.ReorderAccounts(ids))
}

// GetLLMRouting returns the models set up on the providers, the routers
// that pick between them, and which model or router serves each task.
func (a *ServerAPI) GetLLMRouting() (llm.LLMRouting, error) {
	return a.svc.llm.Routing()
}

// UpdateLLMRouting replaces the models, routers and assignments, and
// returns them as saved: whatever came without an id has one.
func (a *ServerAPI) UpdateLLMRouting(routing llm.LLMRouting) (llm.LLMRouting, error) {
	saved, err := a.svc.llm.SaveRouting(routing)
	return saved, a.settingsChanged(SettingsLLMRouting, err)
}

// GetLLMRegistry returns what a model picker needs: the routing, and the
// providers its models are on.
func (a *ServerAPI) GetLLMRegistry() (LLMRegistry, error) {
	accounts, err := a.svc.llm.Accounts()
	if err != nil {
		return LLMRegistry{}, err
	}
	routing, err := a.svc.llm.Routing()
	if err != nil {
		return LLMRegistry{}, err
	}
	registry := LLMRegistry{Routing: routing, Providers: make([]LLMProviderSummary, 0, len(accounts))}
	for _, account := range accounts {
		registry.Providers = append(registry.Providers, LLMProviderSummary{ID: account.ID, Label: account.Label, Provider: account.Provider})
	}
	return registry, nil
}

// ListLLMProviderModels asks a provider account which models it offers,
// each with a tier guessed from its name. It is also how to find out
// whether an account's address and key work.
func (a *ServerAPI) ListLLMProviderModels(ctx context.Context, accountID string) ([]llm.DiscoveredModel, error) {
	models, err := a.svc.llm.DiscoverModels(ctx, accountID)
	return models, llm.UserError(err)
}

// GetLLMModelTest sends one of the saved models a small prompt and
// returns its answer: proof that the provider, the key and the model's
// name all work. It costs a few tokens.
func (a *ServerAPI) GetLLMModelTest(ctx context.Context, modelID string) (llm.LLMModelTest, error) {
	result, err := a.svc.llm.TestModel(ctx, modelID)
	return result, llm.UserError(err)
}

// GetLLMRouterDraft returns a router to start from, not yet saved: one
// rule for each complexity band, aimed at the tier to match. Add it to
// the routing and save that.
func (a *ServerAPI) GetLLMRouterDraft(name string) llm.LLMRouter {
	return llm.NewRouter(name)
}

// GetLLMRoutePreview says how a router would treat a message: its
// complexity score and the model the router would pick. It takes the
// routing being edited, saved or not, and calls no model.
func (a *ServerAPI) GetLLMRoutePreview(request llm.RoutePreviewRequest) (llm.RoutePreview, error) {
	return llm.PreviewRoute(request)
}
