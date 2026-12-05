package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// modelProvider answers for a provider's API: each request gets the
// status and body its path is given here.
type modelProvider struct {
	answers map[string]modelAnswer
	asked   []*http.Request
}

type modelAnswer struct {
	status int
	body   string
}

func (p *modelProvider) Do(req *http.Request) (*http.Response, error) {
	p.asked = append(p.asked, req)
	answer, known := p.answers[req.URL.Path]
	if !known {
		answer = modelAnswer{status: http.StatusNotFound, body: `{"error":{"message":"no such path"}}`}
	}
	return &http.Response{StatusCode: answer.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(answer.body)), Request: req}, nil
}

// withModelProvider gives the fixture's service a provider that isn't
// the network.
func (f *fixture) withModelProvider(t *testing.T, answers map[string]modelAnswer) *modelProvider {
	t.Helper()
	fake := &modelProvider{answers: answers}
	models, err := llm.Open(llm.ServiceOptions{Data: f.svc.data, Secrets: llm.NewMemorySecrets(), HTTP: fake})
	if err != nil {
		t.Fatal(err)
	}
	f.svc.llm = models
	return fake
}

func (f *fixture) wantSettingsEvents(t *testing.T, kinds ...SettingsKind) {
	t.Helper()
	got := []SettingsKind{}
	for _, ev := range f.serverEvents() {
		changed, ok := ev.Payload.(SettingsChanged)
		if ev.Topic != ServerTopicSettingsChanged || !ok {
			t.Fatalf("an event that isn't settings.changed: %+v", ev)
		}
		got = append(got, changed.Kind)
	}
	if len(got) != len(kinds) {
		t.Fatalf("settings events = %v, want %v", got, kinds)
	}
	for i := range kinds {
		if got[i] != kinds[i] {
			t.Fatalf("settings events = %v, want %v", got, kinds)
		}
	}
}

const testAPIKey = "sk-test-0000-very-secret-wxyz"

func TestLLMConfigThroughTheAPI(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	if got := must(api.GetLLMConfig())(t); got != llm.DefaultConfig() {
		t.Fatalf("defaults = %+v", got)
	}

	got := must(api.UpdateLLMConfig(llm.LLMConfigEdit{AIMode: ptr(llm.AIModeSuggest), ChatBudgetTokens: ptr(8000)}))(t)
	if got.AIMode != llm.AIModeSuggest || got.ChatBudgetTokens != 8000 || got.ChatBudgetMode != llm.BudgetWarn {
		t.Errorf("saved = %+v", got)
	}
	f.wantSettingsEvents(t, SettingsLLMConfig)

	// A refused edit says why and tells nobody.
	_, err := api.UpdateLLMConfig(llm.LLMConfigEdit{AIMode: ptr(llm.AIMode("auto"))})
	wantCode(t, err, core.ErrInvalid)
	f.wantSettingsEvents(t)
}

func TestLLMAccountsNeverGiveTheirKeyBack(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	if status := must(api.GetLLMStatus())(t); status.Configured || status.KeyStorage != llm.KeyInKeychain {
		t.Fatalf("status = %+v", status)
	}

	first := must(api.CreateLLMAccount(llm.LLMAccountDraft{Provider: llm.Anthropic, APIKey: testAPIKey}))(t)
	second := must(api.CreateLLMAccount(llm.LLMAccountDraft{Provider: llm.Ollama, Label: "Local"}))(t)
	f.wantSettingsEvents(t, SettingsLLMAccounts, SettingsLLMAccounts)
	if !first.HasKey || first.KeyHint != "wxyz" || first.KeyStorage != llm.KeyInKeychain || second.HasKey {
		t.Errorf("created = %+v, %+v", first, second)
	}

	renamed := must(api.UpdateLLMAccount(first.ID, llm.LLMAccountEdit{Label: ptr("Claude")}))(t)
	if renamed.Label != "Claude" || !renamed.HasKey {
		t.Errorf("renamed = %+v", renamed)
	}
	ok(t, api.ReorderLLMAccounts([]string{second.ID, first.ID}))
	f.wantSettingsEvents(t, SettingsLLMAccounts, SettingsLLMAccounts)

	// Nothing that answers a client holds the key.
	listed := must(api.ListLLMAccounts())(t)
	registry := must(api.GetLLMRegistry())(t)
	for name, answer := range map[string]any{"ListLLMAccounts": listed, "GetLLMRegistry": registry, "UpdateLLMAccount": renamed, "CreateLLMAccount": first} {
		encoded, err := json.Marshal(answer)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), "very-secret") {
			t.Errorf("%s answers with the API key: %s", name, encoded)
		}
	}
	if len(listed) != 2 || listed[0].ID != second.ID || listed[1].Label != "Claude" {
		t.Errorf("listed = %+v", listed)
	}
	if len(registry.Providers) != 2 || registry.Providers[0] != (LLMProviderSummary{ID: second.ID, Label: "Local", Provider: llm.Ollama}) {
		t.Errorf("registry providers = %+v", registry.Providers)
	}

	_, err := api.CreateLLMAccount(llm.LLMAccountDraft{Provider: "gemini"})
	wantCode(t, err, core.ErrInvalid)
	_, err = api.UpdateLLMAccount("nope", llm.LLMAccountEdit{})
	wantCode(t, err, core.ErrNotFound)
	wantCode(t, api.ReorderLLMAccounts([]string{first.ID}), core.ErrInvalid)
	wantCode(t, api.DeleteLLMAccount("nope"), core.ErrNotFound)
	f.wantSettingsEvents(t)
}

func TestLLMRoutingThroughTheAPI(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	account := must(api.CreateLLMAccount(llm.LLMAccountDraft{Provider: llm.Anthropic, APIKey: testAPIKey}))(t)
	f.serverEvents()

	// A router to start from has an id and rules, and isn't saved yet.
	router := api.GetLLMRouterDraft("By size")
	if router.ID == "" || len(router.Rules) != 3 || len(must(api.GetLLMRouting())(t).Routers) != 0 {
		t.Fatalf("draft = %+v", router)
	}

	saved := must(api.UpdateLLMRouting(llm.LLMRouting{
		Models: []llm.LLMModel{
			{ID: "haiku", AccountID: account.ID, Name: "claude-haiku-4-5", SupportsTools: true, Enabled: true},
			{AccountID: account.ID, Name: "claude-opus-5", SupportsTools: true, Enabled: true},
		},
		Routers: []llm.LLMRouter{router},
		Tasks:   map[string]llm.ModelRef{"agent_run": llm.RefTo(llm.RefRouter, router.ID)},
	}))(t)
	f.wantSettingsEvents(t, SettingsLLMRouting)
	if saved.Models[0].Tier != llm.TierFast || saved.Models[1].ID == "" || saved.Models[1].Tier != llm.TierPowerful {
		t.Errorf("saved models = %+v", saved.Models)
	}
	if status := must(api.GetLLMStatus())(t); !status.Configured {
		t.Error("with an enabled model on an account, the AI isn't configured")
	}

	// The preview runs on what it is sent, saved or not.
	saved.Models[0].Enabled = false
	preview := must(api.GetLLMRoutePreview(llm.RoutePreviewRequest{
		Routing: saved, AccountIDs: []string{account.ID}, RouterID: router.ID, Task: llm.TaskCardChat, Message: "Fix the typo",
	}))(t)
	// The fast model is off in the edit, so the low rule has nobody; the
	// fallback tier has nobody either; the first usable model it is.
	if preview.ModelID != saved.Models[1].ID || preview.Via != llm.ViaFirst || preview.Assessment.Band != llm.BandLow {
		t.Errorf("preview = %+v", preview)
	}
	if must(api.GetLLMRouting())(t).Models[0].Enabled != true {
		t.Error("a preview changed what is saved")
	}

	_, err := api.UpdateLLMRouting(llm.LLMRouting{Default: "the big one"})
	wantCode(t, err, core.ErrInvalid)
	_, err = api.GetLLMRoutePreview(llm.RoutePreviewRequest{Routing: saved, RouterID: "nope"})
	wantCode(t, err, core.ErrNotFound)
	f.wantSettingsEvents(t)

	// Deleting the account takes its models with it, and says both changed.
	ok(t, api.DeleteLLMAccount(account.ID))
	f.wantSettingsEvents(t, SettingsLLMAccounts, SettingsLLMRouting)
	if after := must(api.GetLLMRouting())(t); len(after.Models) != 0 || len(after.Routers) != 1 {
		t.Errorf("after deleting the account: %+v", after)
	}
	if status := must(api.GetLLMStatus())(t); status.Configured {
		t.Error("with no account left, the AI is still configured")
	}
}

func TestLLMProviderCallsThroughTheAPI(t *testing.T) {
	f := newFixture(t)
	fake := f.withModelProvider(t, map[string]modelAnswer{
		"/v1/models":           {http.StatusOK, `{"data":[{"id":"gpt-5.5"},{"id":"gpt-5.4-mini"}]}`},
		"/v1/chat/completions": {http.StatusOK, `{"model":"gpt-5.5-2026-04-01","choices":[{"message":{"content":"OK"},"finish_reason":"stop"}],"usage":{"prompt_tokens":20,"completion_tokens":1,"total_tokens":21}}`},
	})
	api := f.svc.Server()
	account := must(api.CreateLLMAccount(llm.LLMAccountDraft{Provider: llm.OpenAI, APIKey: testAPIKey}))(t)
	must(api.UpdateLLMRouting(llm.LLMRouting{Models: []llm.LLMModel{{ID: "gpt", AccountID: account.ID, Name: "gpt-5.5", Enabled: true}}}))(t)

	models := must(api.ListLLMProviderModels(context.Background(), account.ID))(t)
	if len(models) != 2 || models[0] != (llm.DiscoveredModel{ID: "gpt-5.4-mini", Tier: llm.TierFast}) {
		t.Errorf("models = %+v", models)
	}
	result := must(api.GetLLMModelTest(context.Background(), "gpt"))(t)
	if result.Model != "gpt-5.5-2026-04-01" || result.Reply != "OK" || result.Usage == nil || result.Usage.TotalTokens != 21 {
		t.Errorf("test = %+v", result)
	}
	for _, asked := range fake.asked {
		if asked.Header.Get("Authorization") != "Bearer "+testAPIKey {
			t.Errorf("%s was asked without the account's key", asked.URL.Path)
		}
	}

	// A provider's refusal reaches the user as a sentence, of a kind the
	// UI can tell from "this device is no longer paired".
	fake.answers["/v1/chat/completions"] = modelAnswer{http.StatusUnauthorized, `{"error":{"message":"Incorrect API key provided"}}`}
	_, err := api.GetLLMModelTest(context.Background(), "gpt")
	wantCode(t, err, core.ErrInvalid)
	if err.Error() != "OpenAI refused the API key: Incorrect API key provided" {
		t.Errorf("error = %q", err)
	}
	fake.answers["/v1/models"] = modelAnswer{http.StatusTooManyRequests, `{"error":{"message":"Rate limit reached"}}`}
	_, err = api.ListLLMProviderModels(context.Background(), account.ID)
	wantCode(t, err, core.ErrUnavailable)

	_, err = api.GetLLMModelTest(context.Background(), "nope")
	wantCode(t, err, core.ErrNotFound)
	_, err = api.ListLLMProviderModels(context.Background(), "nope")
	wantCode(t, err, core.ErrNotFound)
}

// Before anything is set up, and after, every list is a list.
func TestLLMAnswersHaveNoNullLists(t *testing.T) {
	f := newFixture(t)
	f.withModelProvider(t, map[string]modelAnswer{"/api/tags": {http.StatusOK, `{"models":null}`}})
	api := f.svc.Server()

	wantNoNullLists(t, "GetLLMConfig", must(api.GetLLMConfig())(t))
	wantNoNullLists(t, "GetLLMStatus", must(api.GetLLMStatus())(t))
	wantNoNullLists(t, "ListLLMProviderKinds", api.ListLLMProviderKinds())
	wantNoNullLists(t, "ListLLMAccounts", must(api.ListLLMAccounts())(t))
	wantNoNullLists(t, "GetLLMRouting", must(api.GetLLMRouting())(t))
	wantNoNullLists(t, "GetLLMRegistry", must(api.GetLLMRegistry())(t))
	for name, list := range map[string]int{"accounts": len(must(api.ListLLMAccounts())(t)), "providers": len(must(api.GetLLMRegistry())(t).Providers)} {
		if list != 0 {
			t.Errorf("%d %s in an empty setup", list, name)
		}
	}
	if must(api.ListLLMAccounts())(t) == nil || must(api.GetLLMRegistry())(t).Providers == nil {
		t.Error("an empty setup answers with null where the contract says a list")
	}

	account := must(api.CreateLLMAccount(llm.LLMAccountDraft{Provider: llm.Ollama}))(t)
	wantNoNullLists(t, "CreateLLMAccount", account)
	discovered := must(api.ListLLMProviderModels(context.Background(), account.ID))(t)
	if discovered == nil {
		t.Error("a provider with no models answers with null")
	}
	router := api.GetLLMRouterDraft("R")
	wantNoNullLists(t, "GetLLMRouterDraft", router)
	saved := must(api.UpdateLLMRouting(llm.LLMRouting{Routers: []llm.LLMRouter{router}}))(t)
	wantNoNullLists(t, "UpdateLLMRouting", saved)
	preview := must(api.GetLLMRoutePreview(llm.RoutePreviewRequest{Routing: saved, RouterID: router.ID, Message: "Hello"}))(t)
	wantNoNullLists(t, "GetLLMRoutePreview", preview)
	if preview.Assessment.Signals == nil {
		t.Error("a preview with no signals answers with null")
	}
}
