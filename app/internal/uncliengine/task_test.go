package uncliengine

import (
	"context"
	"strings"
	"testing"

	"github.com/harvey-withington/uncli/app/uncli"
)

// No CLI is run here: a real task needs one signed in, and its plan. What
// is checked is what BRUV makes of UNCLI's word.

func TestATaskOnAnEngineThatIsntRunningSaysSo(t *testing.T) {
	var e *Engine
	if _, err := e.RunTask(context.Background(), Task{Provider: "claude", Prompt: "Hi"}); err == nil {
		t.Error("a task ran on no engine")
	}
	if e.Busy() {
		t.Error("no engine is busy")
	}
	e.ResumeCutOff()
}

func TestATaskOnACLIThatIsntSetUpNeverStarts(t *testing.T) {
	e, _ := started(t)
	r, err := e.RunTask(context.Background(), Task{Provider: "claude", Prompt: "Hi", CostUSD: 1, NoWeb: true})
	if err == nil || r != (TaskResult{}) {
		t.Errorf("it ran: %+v, %v", r, err)
	}
	if e.Busy() {
		t.Error("a task that never started keeps the engine busy")
	}
}

func TestATasksResultSaysWhyItIsntDone(t *testing.T) {
	usage := uncli.Usage{InputTokens: 20, OutputTokens: 5, CacheRead: 900, CostUSD: 0.5}
	done := taskResult(uncli.TaskResult{Answer: "Hi", Status: uncli.TaskDone, Reason: "", Model: "claude-haiku-5-5", Usage: usage})
	if done != (TaskResult{Answer: "Hi", Model: "claude-haiku-5-5", InputTokens: 20, OutputTokens: 5, CostUSD: 0.5}) {
		t.Errorf("done = %+v", done)
	}
	limited := taskResult(uncli.TaskResult{Answer: "Half", Status: uncli.TaskLimited, Reason: "It ran out of time."})
	if limited.Failed != "It ran out of time." || limited.Answer != "Half" {
		t.Errorf("limited = %+v", limited)
	}
	if stopped := taskResult(uncli.TaskResult{Status: uncli.TaskStopped}); !strings.Contains(stopped.Failed, "stopped") {
		t.Errorf("stopped, with no reason = %+v", stopped)
	}
}
