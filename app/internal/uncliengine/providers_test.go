package uncliengine

import "testing"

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
