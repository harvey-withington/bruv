package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/blockvalue"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Each run's outcome is stamped on the agent's card, in the fields that
// track it, so the card says what happened even when the model never
// reports (it ran out of turns, say).
//
//   - Fields are found by key on whatever card carries the agent; no card
//     type is assumed, and a field that isn't there is passed over.
//   - A value a field won't take (a choice that isn't one of its options)
//     is passed over, never forced, and never fails the run.
//   - At the end of a run, a field the model changed during it is left
//     alone: what the model wrote wins.
const (
	fieldStatus    = "status"
	fieldLastRun   = "last_run"
	fieldLastRunAt = "last_run_at"
	fieldError     = "error"
)

var stamped = []string{fieldStatus, fieldLastRun, fieldLastRunAt, fieldError}

// lastRunLimit keeps the Last Run field to something readable; the whole
// report is in the run's record.
const lastRunLimit = 600

// Snapshot is the stamped fields' values at one moment, by key. A field
// the card doesn't have has no entry.
type Snapshot map[string]string

// SnapshotOf reads the stamped fields off a card.
func SnapshotOf(card *core.Card) Snapshot {
	snap := Snapshot{}
	for _, key := range stamped {
		for _, block := range card.Blocks {
			if block.Key == key {
				snap[key] = fmt.Sprint(block.Value)
				break
			}
		}
	}
	return snap
}

// changedSince is the fields whose value is not what it was before.
func (s Snapshot) changedSince(before Snapshot) map[string]bool {
	changed := map[string]bool{}
	for key, value := range s {
		if was, ok := before[key]; ok && was != value {
			changed[key] = true
		}
	}
	return changed
}

// Stamp writes values (by field key) onto the card's matching fields and
// reports whether anything changed. A field that differs from since (a
// snapshot from earlier in the run; nil for none) was changed by the
// model, and is left alone.
func Stamp(card *core.Card, values map[string]any, since Snapshot) bool {
	keep := SnapshotOf(card).changedSince(since)
	changed := false
	for key, value := range values {
		if keep[key] {
			continue
		}
		for i := range card.Blocks {
			if card.Blocks[i].Key != key {
				continue
			}
			coerced, err := blockvalue.CoerceForBlock(&card.Blocks[i], value)
			if err == nil && coerced != nil && fmt.Sprint(card.Blocks[i].Value) != fmt.Sprint(coerced) {
				card.Blocks[i].Value = coerced
				changed = true
			}
			break
		}
	}
	return changed
}

// StartValues is what is stamped as a run begins.
func StartValues() map[string]any {
	return map[string]any{fieldStatus: "running"}
}

// FinalValues is what is stamped as a run ends.
func FinalValues(run core.AgentRun, finishedAt time.Time) map[string]any {
	values := map[string]any{fieldLastRunAt: finishedAt.Format(time.RFC3339)}
	switch run.Status {
	case RunSuccess:
		values[fieldStatus], values[fieldError] = "success", ""
		if run.Summary != "" {
			values[fieldLastRun] = brief(run.Summary)
		}
	case RunCancelled:
		values[fieldStatus], values[fieldLastRun] = "idle", "Cancelled."
	default:
		values[fieldStatus], values[fieldError] = "failed", run.Error
		summary := "Failed: " + run.Error
		if run.Summary != "" {
			summary += "\n\n" + run.Summary
		}
		values[fieldLastRun] = brief(summary)
	}
	return values
}

func brief(text string) string {
	text = strings.TrimSpace(text)
	if r := []rune(text); len(r) > lastRunLimit {
		return strings.TrimSpace(string(r[:lastRunLimit])) + "…"
	}
	return text
}
