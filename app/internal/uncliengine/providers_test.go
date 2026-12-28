package uncliengine

import (
	"testing"

	"github.com/harvey-withington/uncli/app/uncli"
)

func TestAReasonDoesNotSayThisUNCLI(t *testing.T) {
	for reason, want := range map[string]string{
		"Claude Code isn't installed in this UNCLI yet": "Claude Code isn't installed",
		"Claude Code isn't signed in":                   "Claude Code isn't signed in",
		"":                                              "",
	} {
		if got := plainReason(reason); got != want {
			t.Errorf("%q = %q, want %q", reason, got, want)
		}
	}
}

func TestACLIIsKeptOffTheWebOnlyWithoutItsShellToo(t *testing.T) {
	if canLimit([]uncli.ToolKind{uncli.ToolWeb}, noWeb) || canLimit(nil, noWeb) {
		t.Error("a CLI that keeps its shell is kept off the web")
	}
	if !canLimit([]uncli.ToolKind{uncli.ToolWrite, uncli.ToolShell, uncli.ToolWeb}, noWeb) {
		t.Error("a CLI that can do without both isn't")
	}
}
