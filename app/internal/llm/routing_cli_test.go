package llm

import "testing"

func TestACLIRefNamesTheCLIAndItsModelAndIsNoRoute(t *testing.T) {
	for ref, want := range map[ModelRef][3]string{
		CLIRef("claude", ""):              {"claude", "", "ok"},
		CLIRef("antigravity", "gemini-3"): {"antigravity", "gemini-3", "ok"},
		"cli:":                            {"", "", ""},
		"model:m1":                        {"", "", ""},
		"":                                {"", "", ""},
	} {
		provider, model, ok := ref.CLI()
		if provider != want[0] || model != want[1] || ok != (want[2] == "ok") {
			t.Errorf("%q: %q %q %v", ref, provider, model, ok)
		}
		if kind, _ := ref.Parse(); kind != RefNone && ok {
			t.Errorf("%q parses as %q", ref, kind)
		}
	}
}
