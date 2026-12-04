package llm

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// world is a setup to resolve against: two accounts, the second
// preferred, and models on each.
func world() *resolver {
	return &resolver{
		accounts: []account{
			{ID: "openai", Label: "Work OpenAI", Provider: OpenAI},
			{ID: "claude", Label: "Claude", Provider: Anthropic, IsDefault: true},
		},
		routing: LLMRouting{
			Models: []LLMModel{
				{ID: "haiku", AccountID: "claude", Name: "claude-haiku-4-5", Label: "Haiku", Tier: TierFast, SupportsTools: true, Enabled: true},
				{ID: "opus", AccountID: "claude", Name: "claude-opus-5", Tier: TierPowerful, SupportsTools: true, Enabled: true},
				{ID: "gpt", AccountID: "openai", Name: "gpt-5.5", Tier: TierBalanced, SupportsTools: true, Enabled: true},
				{ID: "off", AccountID: "openai", Name: "gpt-4o", Tier: TierBalanced, SupportsTools: true},
				{ID: "orphan", AccountID: "gone", Name: "llama3.1", Tier: TierFast, SupportsTools: true, Enabled: true},
				{ID: "plain", AccountID: "openai", Name: "o-plain", Tier: TierFast, Enabled: true},
			},
			Routers: []LLMRouter{NewRouter("By size")},
			Tasks:   map[string]ModelRef{},
		},
		req: SelectRequest{Task: TaskCardChat},
	}
}

func TestSelectPrecedence(t *testing.T) {
	t.Run("the turn's own choice wins", func(t *testing.T) {
		r := world()
		r.req.Choice = "model:opus"
		r.routing.Tasks["card_chat"] = "model:gpt"
		r.routing.Default = "model:haiku"
		got := r.resolve()
		wantEqual(t, "decision", got.decision, core.RouteDecision{
			ModelID: "opus", Model: "claude-opus-5", Provider: "anthropic", ProviderLabel: "Claude", Source: SourceOverride,
		})
		wantEqual(t, "account", got.account.ID, "claude")
	})

	t.Run("then the task's", func(t *testing.T) {
		r := world()
		r.routing.Tasks["card_chat"] = "model:gpt"
		r.routing.Tasks["agent_run"] = "model:opus"
		r.routing.Default = "model:haiku"
		got := r.resolve()
		wantEqual(t, "model", got.decision.ModelID, "gpt")
		wantEqual(t, "source", got.decision.Source, SourceTask)
		wantEqual(t, "provider label", got.decision.ProviderLabel, "Work OpenAI")
	})

	t.Run("then the default", func(t *testing.T) {
		r := world()
		r.routing.Tasks["agent_run"] = "model:opus"
		r.routing.Default = "model:haiku"
		got := r.resolve()
		wantEqual(t, "model", got.decision.ModelID, "haiku")
		wantEqual(t, "label", got.decision.ModelLabel, "Haiku")
		wantEqual(t, "source", got.decision.Source, SourceDefault)
	})

	t.Run("then the first enabled model of the first account", func(t *testing.T) {
		got := world().resolve()
		// The OpenAI account comes first, whatever the registry's order.
		wantEqual(t, "model", got.decision.ModelID, "gpt")
		wantEqual(t, "source", got.decision.Source, SourceFirst)
	})

	t.Run("then the provider of an old config", func(t *testing.T) {
		r := &resolver{legacy: legacyConfig{Provider: Ollama, BaseURL: "http://box:11434"}, req: SelectRequest{Task: TaskCardChat}}
		got := r.resolve()
		wantEqual(t, "decision", got.decision, core.RouteDecision{Model: "llama3.1", Provider: "ollama", ProviderLabel: "Ollama", Source: SourceLegacy})
		wantEqual(t, "address", got.account.BaseURL, "http://box:11434")

		r.legacy.Model = "qwen3"
		wantEqual(t, "its own model", r.resolve().decision.Model, "qwen3")
	})

	t.Run("and with nothing set up, nothing", func(t *testing.T) {
		if got := (&resolver{}).resolve(); got != nil {
			t.Errorf("a model was chosen from nothing: %+v", got)
		}
		// Models with no usable account are nothing too.
		r := world()
		r.accounts = nil
		if got := r.resolve(); got != nil {
			t.Errorf("a model on a missing account was chosen: %+v", got)
		}
	})
}

func TestSelectRecordsWhatItPassedOver(t *testing.T) {
	r := world()
	r.req.Choice = "model:deleted"
	r.routing.Tasks["card_chat"] = "model:off"
	r.routing.Default = "model:orphan"
	got := r.resolve()
	wantEqual(t, "model", got.decision.ModelID, "gpt")
	wantEqual(t, "source", got.decision.Source, SourceFirst)
	wantEqual(t, "skipped", got.decision.Skipped, []core.SkippedChoice{
		{Source: SourceOverride, Ref: "model:deleted", Why: SkipMissing},
		{Source: SourceTask, Ref: "model:off", Why: SkipDisabled},
		{Source: SourceDefault, Ref: "model:orphan", Why: SkipNoAccount},
	})

	r = world()
	r.req.Choice = "router:deleted"
	r.routing.Default = "the big one"
	got = r.resolve()
	wantEqual(t, "skipped", got.decision.Skipped, []core.SkippedChoice{
		{Source: SourceOverride, Ref: "router:deleted", Why: SkipMissing},
		{Source: SourceDefault, Ref: "the big one", Why: SkipMissing},
	})

	// A router of a kind this build doesn't have.
	r = world()
	r.routing.Routers[0].Kind = "llm"
	r.routing.Default = RefTo(RefRouter, r.routing.Routers[0].ID)
	got = r.resolve()
	wantEqual(t, "why", got.decision.Skipped[0].Why, SkipRouterError)
	wantEqual(t, "source", got.decision.Source, SourceFirst)
}

func TestSelectThroughARouter(t *testing.T) {
	r := world()
	router := r.routing.Routers[0]
	r.routing.Tasks["agent_run"] = RefTo(RefRouter, router.ID)
	r.req = SelectRequest{Task: TaskAgentRun, UserMessage: "Plan and design it. Why? How?", ToolsOffered: true}

	got := r.resolve()
	score := 70
	wantEqual(t, "decision", got.decision, core.RouteDecision{
		ModelID: "opus", Model: "claude-opus-5", Provider: "anthropic", ProviderLabel: "Claude", Source: SourceTask,
		RouterID: router.ID, RouterName: "By size", Via: "rule", RuleIndex: 3, Band: "high", Score: &score,
	})

	// A light ask goes to the fast tier: the first fast model in order of
	// preference that can call tools, since tools are offered.
	r.req = SelectRequest{Task: TaskAgentRun, UserMessage: "Fix the typo", ToolsOffered: true}
	got = r.resolve()
	wantEqual(t, "low pick", got.decision.ModelID, "haiku")
	wantEqual(t, "low band", got.decision.Band, "low")

	// With no tools offered, the model that can't call them is usable,
	// and its account comes first.
	r.req = SelectRequest{Task: TaskAgentRun, UserMessage: "Fix the typo"}
	r.routing.Tasks["agent_run"] = RefTo(RefRouter, router.ID)
	// agent_run alone scores 20: still low.
	wantEqual(t, "without tools", r.resolve().decision.ModelID, "plain")
}

func TestSelectATier(t *testing.T) {
	r := world()
	r.routing.Default = "tier:powerful"
	got := r.resolve()
	wantEqual(t, "model", got.decision.ModelID, "opus")
	wantEqual(t, "source", got.decision.Source, SourceDefault)
	if got.decision.RouterID != "" || got.decision.Score != nil {
		t.Errorf("a tier is not a router: %+v", got.decision)
	}

	// A tier with nobody usable in it is passed over.
	for i := range r.routing.Models {
		if r.routing.Models[i].Tier == TierPowerful {
			r.routing.Models[i].Enabled = false
		}
	}
	got = r.resolve()
	wantEqual(t, "skipped", got.decision.Skipped, []core.SkippedChoice{{Source: SourceDefault, Ref: "tier:powerful", Why: SkipNoEligible}})
}

func TestARouterWithNothingToChooseFromIsPassedOver(t *testing.T) {
	r := world()
	for i := range r.routing.Models {
		r.routing.Models[i].SupportsTools = false
	}
	r.req = SelectRequest{Task: TaskCardChat, Choice: RefTo(RefRouter, r.routing.Routers[0].ID), ToolsOffered: true}
	got := r.resolve()
	// Nothing can call tools, so the router has no candidates; the first
	// enabled model serves the turn all the same.
	wantEqual(t, "skipped", got.decision.Skipped, []core.SkippedChoice{{Source: SourceOverride, Ref: string(r.req.Choice), Why: SkipNoEligible}})
	wantEqual(t, "source", got.decision.Source, SourceFirst)
}

func TestAnAgentsOldAccountAndModel(t *testing.T) {
	t.Run("a pair the registry knows", func(t *testing.T) {
		r := world()
		r.req = SelectRequest{Task: TaskAgentRun, LegacyAccountID: "claude", LegacyModel: "claude-opus-5"}
		got := r.resolve()
		wantEqual(t, "model", got.decision.ModelID, "opus")
		wantEqual(t, "source", got.decision.Source, SourceOverride)
	})

	t.Run("a model the registry doesn't know runs as named", func(t *testing.T) {
		r := world()
		r.req = SelectRequest{Task: TaskAgentRun, LegacyAccountID: "openai", LegacyModel: "gpt-4.1"}
		got := r.resolve()
		wantEqual(t, "decision", got.decision, core.RouteDecision{Model: "gpt-4.1", Provider: "openai", ProviderLabel: "Work OpenAI", Source: SourceOverride})
	})

	t.Run("an account alone means its first model", func(t *testing.T) {
		r := world()
		r.req = SelectRequest{Task: TaskAgentRun, LegacyAccountID: "claude"}
		wantEqual(t, "model", r.resolve().decision.ModelID, "haiku")
	})

	t.Run("a model alone means the default account", func(t *testing.T) {
		r := world()
		r.req = SelectRequest{Task: TaskAgentRun, LegacyModel: "claude-sonnet-5"}
		got := r.resolve()
		wantEqual(t, "model", got.decision.Model, "claude-sonnet-5")
		wantEqual(t, "account", got.account.ID, "claude")
	})

	t.Run("an account that is gone falls through, and says so", func(t *testing.T) {
		r := world()
		r.routing.Default = "model:opus"
		r.req = SelectRequest{Task: TaskAgentRun, LegacyAccountID: "deleted", LegacyModel: "gpt-4.1"}
		got := r.resolve()
		wantEqual(t, "model", got.decision.ModelID, "opus")
		wantEqual(t, "skipped", got.decision.Skipped, []core.SkippedChoice{{Source: SourceOverride, Ref: "account:deleted", Why: SkipNoAccount}})
	})

	t.Run("a new choice beats the old pair", func(t *testing.T) {
		r := world()
		r.req = SelectRequest{Task: TaskAgentRun, Choice: "model:gpt", LegacyAccountID: "claude", LegacyModel: "claude-opus-5"}
		wantEqual(t, "model", r.resolve().decision.ModelID, "gpt")
	})
}

func TestPreviewRoute(t *testing.T) {
	w := world()
	router := w.routing.Routers[0]
	request := RoutePreviewRequest{
		Routing:      w.routing,
		AccountIDs:   []string{"claude", "openai"},
		RouterID:     router.ID,
		Task:         TaskProjectChat,
		Message:      "Compare these and plan the next step",
		ToolsOffered: true,
	}

	got, err := PreviewRoute(request)
	if err != nil {
		t.Fatal(err)
	}
	// project chat 10, tools 10, two reasoning words 30: medium.
	wantEqual(t, "score", got.Assessment.Score, 50)
	wantEqual(t, "band", got.Assessment.Band, BandMedium)
	wantEqual(t, "pick", got.ModelID, "gpt")
	wantEqual(t, "via", got.Via, ViaRule)
	wantEqual(t, "rule", got.RuleIndex, 2)

	// The order of the accounts being edited decides between equals.
	request.Message = "Fix the typo"
	request.ToolsOffered = false
	got, _ = PreviewRoute(request)
	wantEqual(t, "claude first", got.ModelID, "haiku")
	request.AccountIDs = []string{"openai", "claude"}
	got, _ = PreviewRoute(request)
	wantEqual(t, "openai first", got.ModelID, "plain")

	// With no account at all there is a score and no pick.
	request.AccountIDs = nil
	got, err = PreviewRoute(request)
	if err != nil || got.ModelID != "" || got.Via != "" || got.Assessment.Signals == nil {
		t.Errorf("preview = %+v, %v; want a score and no pick", got, err)
	}

	request.RouterID = "nope"
	if _, err := PreviewRoute(request); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("error = %v, want not found", err)
	}
}
