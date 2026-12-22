package uncliengine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// No CLI is run here: a real turn needs one signed in, and its plan.
// What is checked is that the engine's own calls reach UNCLI and come
// back as UNCLI answered them.

func TestTheEnginesCallsReachUNCLIInProcess(t *testing.T) {
	e, _ := started(t)
	pages := []page{{Status: "stale"}}
	if err := e.call(&pages, "Pages", "no-such-session"); err != nil || len(pages) != 0 {
		t.Errorf("an unknown session's pages: %+v, %v", pages, err)
	}
	if _, done, err := e.ended("no-such-session"); done || err != nil {
		t.Errorf("a session with no question yet ended: %v, %v", done, err)
	}
	err := e.call(nil, "SetUnattended", "no-such-session", true)
	if err == nil || strings.Contains(err.Error(), "UNCLI answered") {
		t.Errorf("an unknown session made unattended: %v, want UNCLI's own refusal", err)
	}
}

func TestATurnOnAnEngineThatIsntRunningSaysSo(t *testing.T) {
	var e *Engine
	if _, err := e.RunTurn(context.Background(), Turn{Provider: "claude", Prompt: "Hi"}); err == nil {
		t.Error("a turn ran on no engine")
	}
}

func TestAnIdleSessionWakesOnlyItsOwnTurn(t *testing.T) {
	var i idlers
	mine, other := i.add("s1"), i.add("s2")
	i.idle("s1")
	i.idle("s1") // a second word while the first is unread is not kept twice
	i.idle("s3") // no turn waits on it
	select {
	case <-mine:
	case <-time.After(time.Second):
		t.Fatal("s1's turn wasn't woken")
	}
	select {
	case <-mine:
		t.Error("s1's turn was woken twice")
	case <-other:
		t.Error("s2's turn was woken")
	default:
	}
	i.remove("s1")
	i.idle("s1")
}
