package llm

import (
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestModelRefParse(t *testing.T) {
	cases := map[ModelRef]struct {
		kind RefKind
		id   string
	}{
		"model:abc":          {RefModel, "abc"},
		"router:r1":          {RefRouter, "r1"},
		"tier:fast":          {RefTier, "fast"},
		"model:a:b":          {RefModel, "a:b"},
		"":                   {RefNone, ""},
		"model:":             {RefNone, ""},
		"abc":                {RefNone, ""},
		"provider:abc":       {RefNone, ""},
		"MODEL:abc":          {RefNone, ""},
		RefTo(RefModel, "x"): {RefModel, "x"},
	}
	for ref, want := range cases {
		kind, id := ref.Parse()
		if kind != want.kind || id != want.id {
			t.Errorf("%q parses as (%q, %q), want (%q, %q)", ref, kind, id, want.kind, want.id)
		}
	}
}

func signalKeys(a RouteAssessment) []string {
	keys := []string{}
	for _, signal := range a.Signals {
		keys = append(keys, signal.Key)
	}
	return keys
}

func TestAssess(t *testing.T) {
	router := LLMRouter{Kind: RouterRules}

	t.Run("a small ask scores nothing", func(t *testing.T) {
		got := Assess(RouteRequest{Task: TaskCardChat, UserMessage: "Hello there"}, router)
		wantEqual(t, "score", got.Score, 0)
		wantEqual(t, "band", got.Band, BandLow)
		if got.Signals == nil || len(got.Signals) != 0 {
			t.Errorf("signals = %v, want an empty list", got.Signals)
		}
		wantEqual(t, "tokens", got.MessageTokens, 3)
	})

	t.Run("every signal", func(t *testing.T) {
		message := strings.Repeat("word ", 1600) + "\nPlan the design. Why? And how?\n1. first\n2. second"
		got := Assess(RouteRequest{Task: TaskAgentRun, UserMessage: message, ContextTokens: 40000, ToolsOffered: true}, router)
		wantEqual(t, "signals", signalKeys(got), []string{"message_long", "context_large", "task_agent", "tools", "reasoning_keyword", "several_asks"})
		// 30 + 20 + 20 + 10 + 30 + 10 is 120: capped.
		wantEqual(t, "score", got.Score, 100)
		wantEqual(t, "band", got.Band, BandHigh)
		// Two reasoning words count, and no more.
		wantEqual(t, "reasoning", got.Signals[4], RouteSignal{Key: "reasoning_keyword", Points: 30, Detail: "plan, design"})
	})

	t.Run("the middle of each scale", func(t *testing.T) {
		message := strings.Repeat("word ", 200)
		got := Assess(RouteRequest{Task: TaskProjectChat, UserMessage: message, ContextTokens: 9000}, router)
		wantEqual(t, "signals", signalKeys(got), []string{"message_medium", "context_medium", "task_project"})
		wantEqual(t, "score", got.Score, 35)
		wantEqual(t, "band", got.Band, BandMedium)
	})

	t.Run("a light word takes points off, and never below nothing", func(t *testing.T) {
		got := Assess(RouteRequest{Task: TaskCardChat, UserMessage: "Fix the typo in the title"}, router)
		wantEqual(t, "signals", got.Signals, []RouteSignal{{Key: "light_keyword", Points: -10, Detail: "typo"}})
		wantEqual(t, "score", got.Score, 0)

		got = Assess(RouteRequest{Task: TaskCardChat, UserMessage: "Rename it, and say why", ToolsOffered: true}, router)
		wantEqual(t, "score", got.Score, 10+15-10)
	})

	t.Run("words, not letters", func(t *testing.T) {
		for message, want := range map[string]int{
			"What stage is this at":         0,  // "tag" is not in "stage"
			"We are planning the release":   15, // "plan" is in "planning"
			"Explain the trade-offs":        15,
			"The debugger is open":          0, // "debug" + "ger" is another word
			"Debugged it, then refactored.": 30,
			"Whyever not":                   0,
		} {
			if got := Assess(RouteRequest{UserMessage: message}, router).Score; got != want {
				t.Errorf("%q scores %d, want %d", message, got, want)
			}
		}
	})

	t.Run("a router's own words and thresholds", func(t *testing.T) {
		own := LLMRouter{
			Kind:              RouterRules,
			Thresholds:        ComplexityThresholds{Medium: 10, High: 20},
			ReasoningKeywords: []string{"Budget"},
			LightKeywords:     []string{},
		}
		got := Assess(RouteRequest{UserMessage: "Plan the budget and fix the typo"}, own)
		// "plan" and "typo" are the built-in lists', not this router's.
		wantEqual(t, "signals", got.Signals, []RouteSignal{{Key: "reasoning_keyword", Points: 15, Detail: "Budget"}})
		wantEqual(t, "band", got.Band, BandMedium)
		wantEqual(t, "band at the high threshold", bandFor(20, own.Thresholds), BandHigh)
	})

	t.Run("the same request always scores the same", func(t *testing.T) {
		req := RouteRequest{Task: TaskAgentRun, UserMessage: "Compare the two strategies. Which? Why?", ToolsOffered: true}
		wantEqual(t, "again", Assess(req, router), Assess(req, router))
	})
}

// Three models, one in each tier, in order of preference.
var tiered = []LLMModel{
	{ID: "f", AccountID: "a1", Name: "small", Tier: TierFast, SupportsTools: true, Enabled: true},
	{ID: "b", AccountID: "a1", Name: "medium", Tier: TierBalanced, SupportsTools: true, Enabled: true},
	{ID: "p", AccountID: "a1", Name: "big", Tier: TierPowerful, SupportsTools: true, Enabled: true},
}

func TestANewRouterSendsEachBandToItsTier(t *testing.T) {
	router := NewRouter("  By size ")
	wantEqual(t, "name", router.Name, "By size")
	wantEqual(t, "kind", router.Kind, RouterRules)
	wantEqual(t, "fallback", router.Fallback, ModelRef("tier:balanced"))
	wantEqual(t, "thresholds", router.Thresholds, ComplexityThresholds{Medium: 30, High: 60})
	if len(router.Rules) != 3 || router.ID == "" || router.Rules[0].ID == router.Rules[1].ID {
		t.Fatalf("router = %+v", router)
	}

	low, err := route(router, RouteRequest{Task: TaskCardChat, UserMessage: "Fix the typo"}, tiered)
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "low pick", low.modelID, "f")
	wantEqual(t, "low via", low.via, ViaRule)
	wantEqual(t, "low rule", low.ruleIndex, 1)

	medium, _ := route(router, RouteRequest{Task: TaskProjectChat, UserMessage: "Plan the sprint", ToolsOffered: true}, tiered)
	wantEqual(t, "medium pick", medium.modelID, "b")
	wantEqual(t, "medium rule", medium.ruleIndex, 2)

	high, _ := route(router, RouteRequest{Task: TaskAgentRun, UserMessage: "Plan and design it. Why? How?", ToolsOffered: true}, tiered)
	wantEqual(t, "high pick", high.modelID, "p")
	wantEqual(t, "high score", high.assessment.Score, 70)
}

func TestRouteFallsBackWhenNoRuleCanBeServed(t *testing.T) {
	router := NewRouter("By size")
	hard := RouteRequest{Task: TaskAgentRun, UserMessage: "Plan and design it. Why? How?", ToolsOffered: true}

	// No powerful model: the high rule matches but has nobody to send to.
	got, err := route(router, hard, tiered[:2])
	if err != nil {
		t.Fatal(err)
	}
	wantEqual(t, "pick", got.modelID, "b")
	wantEqual(t, "via", got.via, ViaFallback)
	wantEqual(t, "rule", got.ruleIndex, 0)

	// Nor a balanced one: the first model there is.
	got, _ = route(router, hard, tiered[:1])
	wantEqual(t, "pick", got.modelID, "f")
	wantEqual(t, "via", got.via, ViaFirst)

	// A fallback that names a model.
	router.Fallback = "model:f"
	got, _ = route(router, hard, tiered[:2])
	wantEqual(t, "pick", got.modelID, "f")
	wantEqual(t, "via", got.via, ViaFallback)

	if _, err := route(router, hard, nil); err == nil {
		t.Error("a router with no models to choose from made a choice")
	}
	if _, err := route(LLMRouter{Kind: "llm"}, hard, tiered); err == nil {
		t.Error("a router of an unknown kind made a choice")
	}
}

func TestRuleConditions(t *testing.T) {
	request := RouteRequest{Task: TaskCardChat, UserMessage: "Please translate this card", ToolsOffered: true}
	assessment := Assess(request, LLMRouter{})
	lower := strings.ToLower(request.UserMessage)

	cases := []struct {
		name string
		rule RoutingRule
		want bool
	}{
		{"a rule with no conditions matches anything", RoutingRule{}, true},
		{"its task", RoutingRule{Tasks: []Task{TaskAgentRun, TaskCardChat}}, true},
		{"another task", RoutingRule{Tasks: []Task{TaskAgentRun}}, false},
		{"its band", RoutingRule{Bands: []ComplexityBand{BandLow}}, true},
		{"another band", RoutingRule{Bands: []ComplexityBand{BandHigh}}, false},
		{"long enough", RoutingRule{MinTokens: 5}, true},
		{"too short", RoutingRule{MinTokens: 50}, false},
		{"short enough", RoutingRule{MaxTokens: 50}, true},
		{"too long", RoutingRule{MaxTokens: 5}, false},
		{"a keyword in it", RoutingRule{Keywords: []string{"summarise", "Translate"}}, true},
		{"no keyword in it", RoutingRule{Keywords: []string{"summarise"}}, false},
		{"tools wanted and offered", RoutingRule{Tools: ToolsYes}, true},
		{"tools not wanted but offered", RoutingRule{Tools: ToolsNo}, false},
		{"every condition must hold", RoutingRule{Tasks: []Task{TaskCardChat}, Keywords: []string{"summarise"}}, false},
	}
	for _, c := range cases {
		if got := ruleMatches(c.rule, request, assessment, lower); got != c.want {
			t.Errorf("%s: matches = %v, want %v", c.name, got, c.want)
		}
	}
}

func wantInvalid(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || core.CodeOf(err) != core.ErrInvalid || !strings.Contains(err.Error(), part) {
		t.Errorf("error = %v, want an invalid one mentioning %q", err, part)
	}
}

func TestCleanGivesIdsAndTidies(t *testing.T) {
	routing := LLMRouting{
		Models: []LLMModel{
			{AccountID: "a1", Name: "  gpt-5.4-mini ", Label: " Mini ", Enabled: true},
			{ID: "kept", AccountID: "a1", Name: "gpt-5.5", Tier: TierPowerful},
		},
		Routers: []LLMRouter{{Name: " Mine ", Rules: []RoutingRule{{Target: "tier:fast"}, {Target: "model:kept"}}}},
		Default: "model:kept",
		Tasks:   map[string]ModelRef{"card_chat": "router:whatever", "agent_run": ""},
	}
	if err := routing.clean(); err != nil {
		t.Fatal(err)
	}
	first := routing.Models[0]
	if first.ID == "" || first.Name != "gpt-5.4-mini" || first.Label != "Mini" || first.Tier != TierFast {
		t.Errorf("the first model = %+v", first)
	}
	wantEqual(t, "a model that had an id and a tier", routing.Models[1], LLMModel{ID: "kept", AccountID: "a1", Name: "gpt-5.5", Tier: TierPowerful})
	router := routing.Routers[0]
	if router.ID == "" || router.Name != "Mine" || router.Kind != RouterRules || router.Rules[0].ID == "" || router.Rules[0].ID == router.Rules[1].ID {
		t.Errorf("the router = %+v", router)
	}
	// A task set to nothing inherits: it isn't kept. A ref to something
	// that isn't there is kept: the turn it would serve says so.
	wantEqual(t, "tasks", routing.Tasks, map[string]ModelRef{"card_chat": "router:whatever"})
}

func TestCleanRefusesWhatCannotMeanAnything(t *testing.T) {
	model := LLMModel{ID: "m", AccountID: "a1", Name: "gpt-5.5"}
	router := func(change func(*LLMRouter)) LLMRouting {
		r := LLMRouter{ID: "r", Name: "Mine", Kind: RouterRules, Rules: []RoutingRule{{ID: "rule", Target: "tier:fast"}}}
		change(&r)
		return LLMRouting{Routers: []LLMRouter{r}}
	}
	cases := []struct {
		name    string
		routing LLMRouting
		part    string
	}{
		{"a model with no name", LLMRouting{Models: []LLMModel{{AccountID: "a1", Name: " "}}}, "needs the name"},
		{"a model on no provider", LLMRouting{Models: []LLMModel{{Name: "gpt-5.5"}}}, "needs a provider"},
		{"two models with one id", LLMRouting{Models: []LLMModel{model, model}}, "share the id"},
		{"a model and a router with one id", LLMRouting{Models: []LLMModel{model}, Routers: []LLMRouter{{ID: "m", Name: "R"}}}, "share the id"},
		{"a router with no name", router(func(r *LLMRouter) { r.Name = "" }), "needs a name"},
		{"a router of an unknown kind", router(func(r *LLMRouter) { r.Kind = "llm" }), "kind of router"},
		{"a rule with no target", router(func(r *LLMRouter) { r.Rules[0].Target = "" }), "rule 1"},
		{"a rule aimed at a router", router(func(r *LLMRouter) { r.Rules[0].Target = "router:r" }), "rule 1"},
		{"a rule aimed at a tier there isn't", router(func(r *LLMRouter) { r.Rules[0].Target = "tier:huge" }), "rule 1"},
		{"a band there isn't", router(func(r *LLMRouter) { r.Rules[0].Bands = []ComplexityBand{"extreme"} }), "complexity band"},
		{"a task there isn't", router(func(r *LLMRouter) { r.Rules[0].Tasks = []Task{"email"} }), "not a task"},
		{"a tools condition there isn't", router(func(r *LLMRouter) { r.Rules[0].Tools = "maybe" }), "tools condition"},
		{"a fallback that is a router", router(func(r *LLMRouter) { r.Fallback = "router:r" }), "falls back"},
		{"a threshold off the scale", router(func(r *LLMRouter) { r.Thresholds.High = 140 }), "thresholds"},
		{"a default that isn't a ref", LLMRouting{Default: "gpt-5.5"}, "not a model or a router"},
		{"a task that isn't one", LLMRouting{Tasks: map[string]ModelRef{"email": "model:m"}}, "not a task"},
		{"a task served by nonsense", LLMRouting{Tasks: map[string]ModelRef{"card_chat": "the big one"}}, "not a model or a router"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantInvalid(t, c.routing.clean(), c.part)
		})
	}
}

func TestNormalizeNeverLeavesNull(t *testing.T) {
	var routing LLMRouting
	routing.normalize()
	if routing.Models == nil || routing.Routers == nil || routing.Tasks == nil {
		t.Errorf("routing = %+v, want empty lists and an empty map", routing)
	}
	old := LLMRouting{Models: []LLMModel{{ID: "m", Name: "claude-haiku-4-5", Tier: "cheap"}}, Routers: []LLMRouter{{ID: "r", Name: "R"}}}
	old.normalize()
	wantEqual(t, "a tier that isn't one is guessed", old.Models[0].Tier, TierFast)
	wantEqual(t, "a router with no kind", old.Routers[0].Kind, RouterRules)
}
