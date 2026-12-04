package repo

import "github.com/harvey-withington/bruv-2.0/app/internal/core"

// SplitPendingEdits partitions a message's edits into two ordered
// lists: those the user opted to accept (via acceptIDs) and those that
// should be rejected. Already-accepted or already-rejected edits are
// skipped — only edits with Status == "pending" are eligible.
//
// Order is preserved from the input slice, which matters when edits
// are applied in sequence (later edits may depend on earlier ones
// having committed).
func SplitPendingEdits(edits []core.PendingEdit, acceptIDs []string) (toAccept, toReject []string) {
	acceptSet := make(map[string]struct{}, len(acceptIDs))
	for _, id := range acceptIDs {
		acceptSet[id] = struct{}{}
	}
	for _, e := range edits {
		if e.Status != "pending" {
			continue
		}
		if _, ok := acceptSet[e.ID]; ok {
			toAccept = append(toAccept, e.ID)
		} else {
			toReject = append(toReject, e.ID)
		}
	}
	return
}
