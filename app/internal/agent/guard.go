package agent

import (
	"encoding/json"
	"fmt"
)

// A run that is going nowhere is stopped before it spends its budget. An
// agent whose source refused it once kept looking for another way in: 56
// tool calls, 19 of them failing, until a million tokens were gone. Two
// cheap checks cut that short:
//
//   - The same call (same tool, same arguments) is not run twice in one
//     run; the model is told to use the answer it already has.
//   - Too many failing calls, in a row or in all, end the run as a
//     failure that says why.
const (
	maxFailuresInARow = 6
	maxFailures       = 12
)

// Guard watches one run's tool calls.
type Guard struct {
	seen  map[string]bool
	inRow int
	total int
}

// NewGuard is the guard for a run about to start.
func NewGuard() *Guard { return &Guard{seen: map[string]bool{}} }

// Repeat reports whether a call was already made in this run, with what
// to tell the model in place of running it again.
func (g *Guard) Repeat(tool string, arguments map[string]any) (note string, repeated bool) {
	encoded, _ := json.Marshal(arguments) // a map's keys are written in order
	key := tool + " " + string(encoded)
	if g.seen[key] {
		return "Skipped: you already made this exact " + tool + " call in this run. Use that earlier result, or try something different — don't repeat it.", true
	}
	g.seen[key] = true
	return "", false
}

// Record notes how a call went.
func (g *Guard) Record(failed bool) {
	if !failed {
		g.inRow = 0
		return
	}
	g.inRow++
	g.total++
}

// StopReason is why the run should end now; empty while it may go on.
func (g *Guard) StopReason() string {
	switch {
	case g.inRow >= maxFailuresInARow:
		return fmt.Sprintf("stopped after %d tool calls in a row failed — the source may be blocked or down", g.inRow)
	case g.total >= maxFailures:
		return fmt.Sprintf("stopped after %d tool calls failed — the source may be blocked or down", g.total)
	}
	return ""
}
