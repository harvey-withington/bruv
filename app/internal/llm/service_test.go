package llm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

// setup is a service on an empty data folder, with a keychain and a
// provider that both belong to the test.
type setup struct {
	*Service
	dir     string
	secrets *MemorySecrets
	api     *fakeDoer
}

func newSetup(t *testing.T, replies ...reply) *setup {
	t.Helper()
	s := &setup{dir: t.TempDir(), secrets: NewMemorySecrets(), api: provider(t, replies...)}
	s.open(t, s.secrets)
	return s
}

// open opens the service again on the same folder: a restart.
func (s *setup) open(t *testing.T, secrets SecretStore) {
	t.Helper()
	service, err := Open(ServiceOptions{Data: datadir.At(s.dir), Secrets: secrets, HTTP: s.api})
	if err != nil {
		t.Fatal(err)
	}
	s.Service = service
}

func (s *setup) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (s *setup) read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func (s *setup) exists(name string) bool {
	_, err := os.Stat(filepath.Join(s.dir, name))
	return err == nil
}

// file is a JSON file of the data folder, decoded.
func (s *setup) file(t *testing.T, name string) any {
	t.Helper()
	return jsonOf(t, s.read(t, name))
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func ptr[T any](v T) *T { return &v }

func wantCode(t *testing.T, err error, code core.ErrorCode) {
	t.Helper()
	if err == nil || core.CodeOf(err) != code {
		t.Fatalf("error = %v, want one of kind %s", err, code)
	}
}

const secretKey = "sk-ant-api03-very-secret-key-wxyz"

func TestConfigDefaultsAndChanges(t *testing.T) {
	s := newSetup(t)
	wantEqual(t, "defaults", must(s.Config())(t), LLMConfig{
		AIMode: AIModeEdit, ChatBudgetMode: BudgetWarn, ChatBudgetTokens: 16000, PromptCache: PromptCacheShort, ChatEngine: EngineBuiltin,
	})
	if s.exists("llm_config.json") {
		t.Error("reading the config wrote it")
	}

	got := must(s.UpdateConfig(LLMConfigEdit{
		Context:            ptr("  I run a small studio. "),
		AIMode:             ptr(AIModeSuggest),
		MinConfidence:      ptr(ConfidenceMedium),
		ChatBudgetMode:     ptr(BudgetHard),
		ChatBudgetTokens:   ptr(32000),
		PromptCache:        ptr(PromptCacheLong),
		ChatEngine:         ptr(EngineUncli),
		UncliRunsOn:        ptr(UncliRunsOn{Provider: " claude ", Model: "sonnet"}),
		UncliProjectRunsOn: ptr(UncliRunsOn{Provider: "antigravity ", Model: " flash"}),
		UncliCarryOn:       ptr(true),
	}))(t)
	want := LLMConfig{
		Context: "I run a small studio.", AIMode: AIModeSuggest, MinConfidence: ConfidenceMedium,
		ChatBudgetMode: BudgetHard, ChatBudgetTokens: 32000, PromptCache: PromptCacheLong, ChatEngine: EngineUncli,
		UncliRunsOn: UncliRunsOn{Provider: "claude", Model: "sonnet"}, UncliProjectRunsOn: UncliRunsOn{Provider: "antigravity", Model: "flash"},
		UncliCarryOn: true,
	}
	wantEqual(t, "saved", got, want)
	wantEqual(t, "reread", must(s.Config())(t), want)

	// Nil fields are left alone; "" is a choice.
	got = must(s.UpdateConfig(LLMConfigEdit{MinConfidence: ptr(ConfidenceAny)}))(t)
	want.MinConfidence = ConfidenceAny
	wantEqual(t, "after a second edit", got, want)

	for name, edit := range map[string]LLMConfigEdit{
		"mode":       {AIMode: ptr(AIMode("auto"))},
		"confidence": {MinConfidence: ptr(Confidence("certain"))},
		"budget":     {ChatBudgetMode: ptr(BudgetMode("soft"))},
		"no tokens":  {ChatBudgetTokens: ptr(0)},
		"too many":   {ChatBudgetTokens: ptr(MaxChatOutputTokens + 1)},
		"cache":      {PromptCache: ptr(PromptCacheTTL("1d"))},
		"engine":     {ChatEngine: ptr(ChatEngine("api"))},
		// A device's choice, not a server's: a server's chats are on its own UNCLI.
		"server": {ChatEngine: ptr(EngineServer)},
	} {
		_, err := s.UpdateConfig(edit)
		if err == nil || core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: error = %v, want an invalid one", name, err)
		}
	}
	wantEqual(t, "after refused edits", must(s.Config())(t), want)
}

// A config file from BRUV 1.0's deployed branch: settings this build
// doesn't have ride along untouched, and values it can't use are read as
// the defaults they stood for.
func TestConfigReadsAnOlderFileAndKeepsWhatItDoesNotKnow(t *testing.T) {
	s := newSetup(t)
	s.write(t, "llm_config.json", `{
		"context": "Keep it short.",
		"default_account_id": "acct1",
		"ai_mode": "suggest",
		"chat_budget_tokens": 900000,
		"chat_engine": "uncli",
		"uncli_chats": {"card_chat": {"provider": "claude", "model": "opus"}}
	}`)

	wantEqual(t, "read", must(s.Config())(t), LLMConfig{
		Context: "Keep it short.", AIMode: AIModeSuggest, ChatBudgetMode: BudgetWarn,
		ChatBudgetTokens: MaxChatOutputTokens, PromptCache: PromptCacheShort, ChatEngine: EngineUncli,
	})

	must(s.UpdateConfig(LLMConfigEdit{AIMode: ptr(AIModeChat)}))(t)
	wantJSON(t, "the file", s.file(t, "llm_config.json"), `{
		"context": "Keep it short.",
		"default_account_id": "acct1",
		"ai_mode": "chat",
		"min_confidence": "",
		"chat_budget_mode": "warn",
		"chat_budget_tokens": 64000,
		"prompt_cache": "5m",
		"chat_engine": "uncli",
		"uncli_runs_on": {"provider": "", "model": ""},
		"uncli_project_runs_on": {"provider": "", "model": ""},
		"uncli_carry_on": false,
		"agents_on_cli": false,
		"uncli_chats": {"card_chat": {"provider": "claude", "model": "opus"}}
	}`)

	// A file that isn't JSON is an error, never defaults to save over it.
	s.write(t, "llm_config.json", `{"context": `)
	if _, err := s.Config(); err == nil {
		t.Error("a broken config read as defaults")
	}
	if _, err := s.UpdateConfig(LLMConfigEdit{Context: ptr("x")}); err == nil {
		t.Error("a broken config was saved over")
	}
}

func TestConfidenceMeets(t *testing.T) {
	cases := []struct {
		got, minimum Confidence
		want         bool
	}{
		{ConfidenceLow, ConfidenceAny, true},
		{ConfidenceAny, ConfidenceAny, true},
		{ConfidenceLow, ConfidenceMedium, false},
		{ConfidenceMedium, ConfidenceMedium, true},
		{ConfidenceHigh, ConfidenceMedium, true},
		{ConfidenceAny, ConfidenceLow, false},
		{ConfidenceLow, "certain", true}, // a minimum that isn't one asks for nothing
	}
	for _, c := range cases {
		if got := c.got.Meets(c.minimum); got != c.want {
			t.Errorf("%q meets %q = %v, want %v", c.got, c.minimum, got, c.want)
		}
	}
}

func TestAnAccountsKeyGoesToTheKeychainAndNeverComesBack(t *testing.T) {
	s := newSetup(t)
	wantEqual(t, "no accounts", must(s.Accounts())(t), []LLMAccount{})
	if s.exists("llm_accounts.json") {
		t.Error("listing no accounts wrote the file")
	}

	created := must(s.CreateAccount(LLMAccountDraft{Provider: Anthropic, APIKey: "  " + secretKey + " "}))(t)
	wantEqual(t, "created", created, LLMAccount{
		ID: created.ID, Label: "Anthropic", Provider: Anthropic, HasKey: true, KeyHint: "wxyz", KeyStorage: KeyInKeychain,
	})
	if len(created.ID) != 8 {
		t.Errorf("id = %q", created.ID)
	}

	// The key is in the keychain under the name 1.0 used, and nowhere in
	// the file or in anything a client is given.
	wantEqual(t, "the secret", must(s.secrets.Get("llm-account-"+created.ID))(t), secretKey)
	if file := s.read(t, "llm_accounts.json"); strings.Contains(file, "secret") || strings.Contains(file, "api_key") {
		t.Errorf("the accounts file holds the key:\n%s", file)
	}
	listed := must(s.Accounts())(t)
	wantEqual(t, "listed", listed, []LLMAccount{created})
	if encoded, _ := json.Marshal(listed); strings.Contains(string(encoded), "very-secret") {
		t.Errorf("a listed account carries its key: %s", encoded)
	}
	wantJSON(t, "the file", s.file(t, "llm_accounts.json"), `[{"id": "`+created.ID+`", "label": "Anthropic", "provider": "anthropic", "is_default": true}]`)

	// It survives a restart.
	s.open(t, s.secrets)
	wantEqual(t, "after a restart", must(s.Accounts())(t), []LLMAccount{created})
}

func TestAMachineWithNoKeychainKeepsKeysInTheFile(t *testing.T) {
	s := newSetup(t)
	s.open(t, nil)
	wantEqual(t, "where a key would go", s.KeyStorage(), KeyInFile)

	created := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAI, Label: "Work", APIKey: secretKey}))(t)
	wantEqual(t, "created", created, LLMAccount{
		ID: created.ID, Label: "Work", Provider: OpenAI, HasKey: true, KeyHint: "wxyz", KeyStorage: KeyInFile,
	})
	wantJSON(t, "the file", s.file(t, "llm_accounts.json"),
		`[{"id": "`+created.ID+`", "label": "Work", "provider": "openai", "api_key": "`+secretKey+`", "is_default": true}]`)

	// A keychain that refuses the key is the same: the account must work.
	locked := NewMemorySecrets()
	locked.Broken = true
	s.open(t, locked)
	other := must(s.CreateAccount(LLMAccountDraft{Provider: Anthropic, APIKey: secretKey}))(t)
	wantEqual(t, "storage", other.KeyStorage, KeyInFile)

	// Once there is a keychain, the keys move into it and out of the file.
	s.open(t, s.secrets)
	wantEqual(t, "where a key would go now", s.KeyStorage(), KeyInKeychain)
	for _, account := range must(s.Accounts())(t) {
		if !account.HasKey || account.KeyStorage != KeyInKeychain {
			t.Errorf("after the move: %+v", account)
		}
	}
	if file := s.read(t, "llm_accounts.json"); strings.Contains(file, "api_key") {
		t.Errorf("the keys are still in the file:\n%s", file)
	}
	wantEqual(t, "secrets", len(s.secrets.Names()), 2)
}

func TestUpdateAccount(t *testing.T) {
	s := newSetup(t)
	created := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAICompatible, BaseURL: "http://localhost:1234/v1/", APIKey: secretKey}))(t)
	wantEqual(t, "address", created.BaseURL, "http://localhost:1234/v1")
	wantEqual(t, "label", created.Label, "OpenAI-compatible")

	// A label alone: the key is left where it is.
	got := must(s.UpdateAccount(created.ID, LLMAccountEdit{Label: ptr("  LM   Studio ")}))(t)
	wantEqual(t, "renamed", got, LLMAccount{
		ID: created.ID, Label: "LM Studio", Provider: OpenAICompatible, BaseURL: "http://localhost:1234/v1",
		HasKey: true, KeyHint: "wxyz", KeyStorage: KeyInKeychain,
	})

	// A new key replaces the old.
	got = must(s.UpdateAccount(created.ID, LLMAccountEdit{APIKey: ptr("sk-another-key-0000-abcd")}))(t)
	wantEqual(t, "hint", got.KeyHint, "abcd")
	wantEqual(t, "the secret", must(s.secrets.Get(secretName(created.ID)))(t), "sk-another-key-0000-abcd")

	// The same address, written differently, changes nothing.
	got = must(s.UpdateAccount(created.ID, LLMAccountEdit{BaseURL: ptr("http://localhost:1234/v1/")}))(t)
	if !got.HasKey {
		t.Error("saving the same address forgot the key")
	}

	// A new address with the key sent again keeps the key...
	got = must(s.UpdateAccount(created.ID, LLMAccountEdit{BaseURL: ptr("http://box:1234/v1"), APIKey: ptr(secretKey)}))(t)
	if !got.HasKey || got.BaseURL != "http://box:1234/v1" {
		t.Errorf("after moving with the key: %+v", got)
	}
	// ...and without it, forgets the key: nobody can point a saved key
	// at an address of their own.
	got = must(s.UpdateAccount(created.ID, LLMAccountEdit{BaseURL: ptr("http://elsewhere.example/v1")}))(t)
	wantEqual(t, "after moving without the key", got, LLMAccount{
		ID: created.ID, Label: "LM Studio", Provider: OpenAICompatible, BaseURL: "http://elsewhere.example/v1",
	})
	wantEqual(t, "secrets", len(s.secrets.Names()), 0)

	// An empty key forgets it.
	must(s.UpdateAccount(created.ID, LLMAccountEdit{APIKey: ptr(secretKey)}))(t)
	got = must(s.UpdateAccount(created.ID, LLMAccountEdit{APIKey: ptr(" ")}))(t)
	if got.HasKey || got.KeyStorage != KeyNone || len(s.secrets.Names()) != 0 {
		t.Errorf("after clearing the key: %+v, secrets %v", got, s.secrets.Names())
	}

	_, err := s.UpdateAccount("nope", LLMAccountEdit{})
	wantCode(t, err, core.ErrNotFound)
	_, err = s.UpdateAccount(created.ID, LLMAccountEdit{Label: ptr("  ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = s.UpdateAccount(created.ID, LLMAccountEdit{BaseURL: ptr("")})
	wantCode(t, err, core.ErrInvalid) // a compatible provider has no address of its own
	_, err = s.UpdateAccount(created.ID, LLMAccountEdit{BaseURL: ptr("localhost:1234")})
	wantCode(t, err, core.ErrInvalid)
}

func TestCreateAccountRefusesWhatItCannotUse(t *testing.T) {
	s := newSetup(t)
	for name, draft := range map[string]LLMAccountDraft{
		"an unknown provider":              {Provider: "gemini"},
		"no provider":                      {},
		"a compatible one with no address": {Provider: OpenAICompatible},
		"an address that isn't http":       {Provider: Ollama, BaseURL: "ftp://box"},
		"an address that isn't an address": {Provider: OpenAI, BaseURL: "not a url"},
	} {
		_, err := s.CreateAccount(draft)
		if err == nil || core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: error = %v, want an invalid one", name, err)
		}
	}
	if s.exists("llm_accounts.json") {
		t.Error("a refused account wrote the file")
	}
	// A short key gives no hint: its end would be too much of it.
	short := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAI, APIKey: "lm-studio"}))(t)
	if !short.HasKey || short.KeyHint != "" {
		t.Errorf("a short key: %+v", short)
	}
}

func ids(accounts []LLMAccount) []string {
	out := []string{}
	for _, a := range accounts {
		out = append(out, a.ID)
	}
	return out
}

func TestReorderAndDeleteAccounts(t *testing.T) {
	s := newSetup(t)
	a := must(s.CreateAccount(LLMAccountDraft{Provider: Anthropic, APIKey: secretKey}))(t)
	b := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAI, APIKey: secretKey}))(t)
	c := must(s.CreateAccount(LLMAccountDraft{Provider: Ollama}))(t)

	if err := s.ReorderAccounts([]string{c.ID, a.ID, b.ID}); err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "order", ids(must(s.Accounts())(t)), []string{c.ID, a.ID, b.ID})
	wantCode(t, s.ReorderAccounts([]string{a.ID, b.ID}), core.ErrInvalid)
	wantCode(t, s.ReorderAccounts([]string{a.ID, a.ID, b.ID}), core.ErrInvalid)
	wantCode(t, s.ReorderAccounts([]string{a.ID, b.ID, "nope"}), core.ErrInvalid)

	must(s.SaveRouting(LLMRouting{
		Models: []LLMModel{
			{ID: "opus", AccountID: a.ID, Name: "claude-opus-5", Enabled: true},
			{ID: "gpt", AccountID: b.ID, Name: "gpt-5.5", Enabled: true},
		},
		Default: "model:opus",
	}))(t)

	if err := s.DeleteAccount(a.ID); err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "accounts", ids(must(s.Accounts())(t)), []string{c.ID, b.ID})
	wantEqual(t, "secrets", s.secrets.Names(), []string{secretName(b.ID)})
	routing := must(s.Routing())(t)
	// Its models go with it; what named them still does, and is skipped
	// when a turn is routed.
	wantEqual(t, "models", routing.Models, []LLMModel{{ID: "gpt", AccountID: b.ID, Name: "gpt-5.5", Tier: TierBalanced, Enabled: true}})
	wantEqual(t, "default", routing.Default, ModelRef("model:opus"))
	wantCode(t, s.DeleteAccount(a.ID), core.ErrNotFound)

	// Exactly one account is marked default in the file, as 1.0 expects.
	var records []account
	if err := json.Unmarshal([]byte(s.read(t, "llm_accounts.json")), &records); err != nil {
		t.Fatal(err)
	}
	marked := 0
	for _, record := range records {
		if record.IsDefault {
			marked++
		}
	}
	wantEqual(t, "accounts marked default", marked, 1)
}

func TestRoutingIsSavedCleanAndReadBack(t *testing.T) {
	s := newSetup(t)
	wantEqual(t, "with nothing set up", must(s.Routing())(t), LLMRouting{Models: []LLMModel{}, Routers: []LLMRouter{}, Tasks: map[string]ModelRef{}})

	saved := must(s.SaveRouting(LLMRouting{
		Models:  []LLMModel{{AccountID: "a1", Name: "claude-haiku-4-5", Enabled: true}},
		Routers: []LLMRouter{NewRouter("By size")},
		Tasks:   map[string]ModelRef{"card_chat": "tier:fast"},
	}))(t)
	if saved.Models[0].ID == "" || saved.Models[0].Tier != TierFast {
		t.Errorf("saved model = %+v", saved.Models[0])
	}
	wantEqual(t, "reread", must(s.Routing())(t), saved)

	_, err := s.SaveRouting(LLMRouting{Models: []LLMModel{{AccountID: "a1"}}})
	wantCode(t, err, core.ErrInvalid)
	wantEqual(t, "after a refused save", must(s.Routing())(t), saved)
}

// A data folder from before accounts: one provider, written into the
// config. The first read makes it an account, moves the key to the
// keychain, and builds the registry on it.
func TestAFolderFromBeforeAccountsCarriesOver(t *testing.T) {
	s := newSetup(t)
	s.write(t, "llm_config.json", `{
		"context": "Be brief.",
		"provider": "openai",
		"model": "gpt-4.1",
		"api_key": "`+secretKey+`",
		"base_url": "https://proxy.example/v1/"
	}`)

	configured := must(s.Configured())(t)
	accounts := must(s.Accounts())(t)
	if !configured || len(accounts) != 1 {
		t.Fatalf("configured = %v, accounts = %+v", configured, accounts)
	}
	wantEqual(t, "the account", accounts[0], LLMAccount{
		ID: accounts[0].ID, Label: "OpenAI", Provider: OpenAI, BaseURL: "https://proxy.example/v1",
		HasKey: true, KeyHint: "wxyz", KeyStorage: KeyInKeychain,
	})
	// The provider and its key are out of the config; the rest stays.
	wantJSON(t, "the config", s.file(t, "llm_config.json"), `{"context": "Be brief."}`)

	routing := must(s.Routing())(t)
	if len(routing.Models) != 1 {
		t.Fatalf("routing = %+v", routing)
	}
	model := routing.Models[0]
	wantEqual(t, "the model", model, LLMModel{ID: model.ID, AccountID: accounts[0].ID, Name: "gpt-4.1", Tier: TierBalanced, SupportsTools: true, Enabled: true})
	wantEqual(t, "the default", routing.Default, RefTo(RefModel, model.ID))
}

// A data folder as BRUV 1.0 left it, before its keys reached a keychain:
// accounts with keys in the file and no registry yet.
func TestAFolderFromBeforeRoutingCarriesOver(t *testing.T) {
	s := newSetup(t)
	s.write(t, "llm_config.json", `{"context": "", "default_account_id": "bbbb2222"}`)
	s.write(t, "llm_accounts.json", `[
		{"id": "aaaa1111", "label": "Anthropic", "provider": "anthropic", "model": "claude-sonnet-4-6", "api_key": "`+secretKey+`", "is_default": true},
		{"id": "bbbb2222", "label": "Local", "provider": "ollama", "base_url": "http://box:11434", "is_default": false},
		{"id": "cccc3333", "label": "Router", "provider": "openai_compatible", "base_url": "https://openrouter.ai/api/v1", "is_default": false}
	]`)

	routing := must(s.Routing())(t)
	// One model for each account that has, or implies, one. The
	// compatible account names none and BRUV can't guess.
	if len(routing.Models) != 2 {
		t.Fatalf("models = %+v", routing.Models)
	}
	wantEqual(t, "first", routing.Models[0].Name, "claude-sonnet-4-6")
	wantEqual(t, "second", routing.Models[1].Name, "llama3.1")
	// The config's default account decides, over the flag in the file.
	wantEqual(t, "default", routing.Default, RefTo(RefModel, routing.Models[1].ID))
	if !s.exists("llm_routing.json") {
		t.Error("the registry wasn't saved")
	}
	wantEqual(t, "read again", must(s.Routing())(t), routing)

	// The key moved to the keychain; the account's own model stays in the
	// file for an older build.
	wantEqual(t, "the secret", must(s.secrets.Get("llm-account-aaaa1111"))(t), secretKey)
	wantJSON(t, "the accounts file", s.file(t, "llm_accounts.json"), `[
		{"id": "aaaa1111", "label": "Anthropic", "provider": "anthropic", "model": "claude-sonnet-4-6", "is_default": true},
		{"id": "bbbb2222", "label": "Local", "provider": "ollama", "base_url": "http://box:11434", "is_default": false},
		{"id": "cccc3333", "label": "Router", "provider": "openai_compatible", "base_url": "https://openrouter.ai/api/v1", "is_default": false}
	]`)
}

// A registry written by 1.0 reads as it is.
func TestARegistryFromOneReadsAsItIs(t *testing.T) {
	s := newSetup(t)
	s.write(t, "llm_accounts.json", `[{"id": "aaaa1111", "label": "Anthropic", "provider": "anthropic", "is_default": true}]`)
	s.write(t, "llm_routing.json", `{
		"models": [{"id": "m1", "account_id": "aaaa1111", "name": "claude-opus-5", "label": "Opus", "tier": "powerful", "supports_tools": true, "enabled": true}],
		"routers": [{
			"id": "r1", "name": "Smart", "kind": "rules",
			"rules": [{"id": "x1", "tasks": ["agent_run"], "bands": ["high"], "min_tokens": 10, "keywords": ["plan"], "tools": "yes", "target": "model:m1"}],
			"fallback": "tier:balanced",
			"thresholds": {"medium": 25},
			"light_keywords": ["rename"]
		}],
		"default": "router:r1",
		"tasks": {"card_chat": "model:m1"}
	}`)

	routing := must(s.Routing())(t)
	wantEqual(t, "routing", routing, LLMRouting{
		Models: []LLMModel{{ID: "m1", AccountID: "aaaa1111", Name: "claude-opus-5", Label: "Opus", Tier: TierPowerful, SupportsTools: true, Enabled: true}},
		Routers: []LLMRouter{{
			ID: "r1", Name: "Smart", Kind: RouterRules,
			Rules: []RoutingRule{{
				ID: "x1", Tasks: []Task{TaskAgentRun}, Bands: []ComplexityBand{BandHigh}, MinTokens: 10,
				Keywords: []string{"plan"}, Tools: ToolsYes, Target: "model:m1",
			}},
			Fallback:      "tier:balanced",
			Thresholds:    ComplexityThresholds{Medium: 25},
			LightKeywords: []string{"rename"},
		}},
		Default: "router:r1",
		Tasks:   map[string]ModelRef{"card_chat": "model:m1"},
	})
	// And saves back to the same thing.
	wantEqual(t, "saved", must(s.SaveRouting(routing))(t), routing)
}

func TestSelectBuildsAProviderThatCallsWithTheAccountsKey(t *testing.T) {
	s := newSetup(t, stream(fixture(t, "anthropic_text.sse")))
	if got, err := s.Select(SelectRequest{Task: TaskCardChat}); got != nil || err != nil {
		t.Fatalf("with nothing set up: %+v, %v; want nothing and no error", got, err)
	}
	wantEqual(t, "configured", must(s.Configured())(t), false)

	account := must(s.CreateAccount(LLMAccountDraft{Provider: Anthropic, Label: "Claude", APIKey: secretKey}))(t)
	// An account with no model on it is not yet something to run on.
	wantEqual(t, "configured with no model", must(s.Configured())(t), false)
	must(s.SaveRouting(LLMRouting{Models: []LLMModel{{ID: "opus", AccountID: account.ID, Name: "claude-opus-5", Enabled: true}}}))(t)
	must(s.UpdateConfig(LLMConfigEdit{PromptCache: ptr(PromptCacheLong), AIMode: ptr(AIModeSuggest)}))(t)
	wantEqual(t, "configured", must(s.Configured())(t), true)

	selected := must(s.Select(SelectRequest{Task: TaskCardChat}))(t)
	wantEqual(t, "model", selected.Model, "claude-opus-5")
	wantEqual(t, "decision", selected.Decision, core.RouteDecision{
		ModelID: "opus", Model: "claude-opus-5", Provider: "anthropic", ProviderLabel: "Claude", Source: SourceFirst,
	})
	wantEqual(t, "mode", selected.Config.AIMode, AIModeSuggest)

	resp, err := selected.Provider.Complete(background, Request{Model: selected.Model, Messages: []Message{{Role: RoleUser, Content: "Hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	sent := s.api.only()
	wantEqual(t, "the key sent", sent.header.Get("x-api-key"), secretKey)
	wantJSON(t, "the cache time sent", sent.body["cache_control"], `{"type": "ephemeral", "ttl": "1h"}`)
	// 2312 prompt tokens at $5 and 42 output tokens at $25, per million.
	if cost := selected.Cost(*resp.Usage); !near(cost, (2312*5.0+42*25.0)/1e6) {
		t.Errorf("cost = %v", cost)
	}
	if estimate := selected.EstimateCost(1_000_000); !near(estimate, 13) {
		t.Errorf("estimate = %v", estimate)
	}

	// The price list of the data folder is the one costs come from.
	s.write(t, "pricing.json", `{"claude-opus-5": {"input_per_mtok": 1, "output_per_mtok": 1}}`)
	selected = must(s.Select(SelectRequest{Task: TaskCardChat}))(t)
	if cost := selected.Cost(Usage{PromptTokens: 1_000_000}); !near(cost, 1) {
		t.Errorf("cost with the folder's prices = %v", cost)
	}
}

// With accounts, the single provider an old config still names serves
// nothing: turning every model off turns the AI off.
func TestAnOldProviderCountsOnlyWithoutAccounts(t *testing.T) {
	s := newSetup(t)
	s.write(t, "llm_accounts.json", `[]`)
	s.write(t, "llm_config.json", `{"provider": "ollama", "model": "qwen3"}`)

	selected := must(s.Select(SelectRequest{Task: TaskCardChat}))(t)
	wantEqual(t, "source", selected.Decision.Source, SourceLegacy)
	wantEqual(t, "model", selected.Model, "qwen3")
	wantEqual(t, "configured", must(s.Configured())(t), true)

	account := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAI, APIKey: secretKey}))(t)
	must(s.SaveRouting(LLMRouting{Models: []LLMModel{{ID: "gpt", AccountID: account.ID, Name: "gpt-5.5"}}}))(t)
	if got := must(s.Select(SelectRequest{Task: TaskCardChat}))(t); got != nil {
		t.Errorf("with its only model turned off, a turn ran on %+v", got.Decision)
	}
	wantEqual(t, "configured", must(s.Configured())(t), false)
}

func TestDiscoverAndTestAModel(t *testing.T) {
	s := newSetup(t,
		ok(`{"data":[{"id":"gpt-5.5"},{"id":"gpt-5.4-mini"}]}`),
		ok(fixture(t, "openai_text.json")),
		failure(401, `{"error":{"message":"Incorrect API key provided"}}`),
	)
	account := must(s.CreateAccount(LLMAccountDraft{Provider: OpenAI, APIKey: secretKey}))(t)
	must(s.SaveRouting(LLMRouting{Models: []LLMModel{{ID: "gpt", AccountID: account.ID, Name: "gpt-5.5", Enabled: true}}}))(t)

	models := must(s.DiscoverModels(background, account.ID))(t)
	wantEqual(t, "models", models, []DiscoveredModel{{ID: "gpt-5.4-mini", Tier: TierFast}, {ID: "gpt-5.5", Tier: TierBalanced}})
	wantEqual(t, "the key sent", s.api.sent[0].header.Get("Authorization"), "Bearer "+secretKey)

	result := must(s.TestModel(background, "gpt"))(t)
	wantEqual(t, "result", result, LLMModelTest{
		Model: "gpt-5.5-2026-04-01", Reply: "Hello, board keeper.", Usage: &Usage{PromptTokens: 31, CompletionTokens: 6, TotalTokens: 37},
	})
	wantEqual(t, "the model asked for", s.api.sent[1].body["model"], any("gpt-5.5"))

	// A refused key is a provider failure, worded for the user by
	// UserError.
	_, err := s.TestModel(background, "gpt")
	wantFailure(t, err, ErrAuth)
	shown := UserError(err)
	wantCode(t, shown, core.ErrInvalid)
	wantEqual(t, "shown", shown.Error(), "OpenAI refused the API key: Incorrect API key provided")

	_, err = s.TestModel(background, "nope")
	wantCode(t, err, core.ErrNotFound)
	_, err = s.DiscoverModels(background, "nope")
	wantCode(t, err, core.ErrNotFound)
}

func TestUserError(t *testing.T) {
	cases := []struct {
		err  error
		code core.ErrorCode
		part string
	}{
		{&Error{Provider: Anthropic, Kind: ErrRateLimit, Status: 429, Message: "slow down"}, core.ErrUnavailable, "Anthropic is limiting requests"},
		{&Error{Provider: Anthropic, Kind: ErrOverloaded, Status: 529, Message: "Overloaded"}, core.ErrUnavailable, "having trouble"},
		{&Error{Provider: Ollama, Kind: ErrNetwork, Message: "the request failed", Err: os.ErrDeadlineExceeded}, core.ErrUnavailable, "Ollama couldn't be reached"},
		{&Error{Provider: OpenAI, Kind: ErrNotFound, Status: 404, Message: "no such model"}, core.ErrInvalid, "doesn't have that model"},
		{&Error{Provider: OpenAI, Kind: ErrBadRequest, Status: 400, Message: "bad"}, core.ErrInvalid, "refused the request: bad"},
		{&Error{Provider: OpenAICompatible, Kind: ErrMalformed, Message: "the answer has no choices"}, core.ErrUnavailable, "OpenAI-compatible answered with something"},
		{core.Errorf(core.ErrNotFound, "no model with id %q", "x"), core.ErrNotFound, "no model with id"},
	}
	for _, c := range cases {
		shown := UserError(c.err)
		if core.CodeOf(shown) != c.code || !strings.Contains(shown.Error(), c.part) {
			t.Errorf("UserError(%v) = %v (%s), want %s mentioning %q", c.err, shown, core.CodeOf(shown), c.code, c.part)
		}
	}
	if UserError(nil) != nil {
		t.Error("no error became one")
	}
}

func TestSecretNamesAreTheOnesOneUsed(t *testing.T) {
	wantEqual(t, "service", keychainService, "BRUV")
	wantEqual(t, "name", secretName("ab12cd34"), "llm-account-ab12cd34")

	none := NoSecrets()
	if none.Available() || none.Set("a", "b") == nil {
		t.Error("a machine with no keychain kept a secret")
	}
	if got, err := none.Get("a"); got != "" || err != nil {
		t.Errorf("Get = %q, %v", got, err)
	}

	memory := NewMemorySecrets()
	must("", memory.Set("b", "2"))(t)
	must("", memory.Set("a", "1"))(t)
	names := memory.Names()
	slices.Sort(names)
	wantEqual(t, "names", names, []string{"a", "b"})
	must("", memory.Delete("a"))(t)
	must("", memory.Delete("never there"))(t)
	wantEqual(t, "after a delete", memory.Names(), []string{"b"})
}
