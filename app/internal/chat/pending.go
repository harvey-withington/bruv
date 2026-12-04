package chat

import (
	"context"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// Decide settles pending edits of one message: those in accept are
// applied, in the order the model proposed them (a later one may build on
// an earlier), and those in reject are dropped. Edits named in neither
// stay pending, and one already settled is left as it is, so deciding
// twice changes nothing more.
//
// An accepted edit the vault refuses becomes "failed" and keeps the
// reason; the rest are still applied. tools is given the message, to
// act as the model that proposed the edits.
func (e *Engine) Decide(ctx context.Context, ref ChatRef, messageID string, accept, reject []string, tools func(core.ChatMessage) Toolset) (*core.ChatFile, error) {
	id, err := ref.FileID()
	if err != nil {
		return nil, err
	}
	defer e.deciding.Lock(id)()

	file, err := e.store.Load(ref)
	if err != nil {
		return nil, err
	}
	message := findMessage(file, messageID)
	if message == nil {
		return nil, core.Errorf(core.ErrNotFound, "no message with id %q in this chat", messageID)
	}
	for _, editID := range slices.Concat(accept, reject) {
		if !slices.ContainsFunc(message.PendingEdits, func(edit core.PendingEdit) bool { return edit.ID == editID }) {
			return nil, core.Errorf(core.ErrNotFound, "no suggested change with id %q on that message", editID)
		}
	}

	// The tools run outside the store's lock: they can be slow, and every
	// writer of every chat waits on it.
	type verdict struct{ status, reason string }
	verdicts := map[string]verdict{}
	var toolset Toolset
	for _, edit := range message.PendingEdits {
		switch {
		case edit.Status != EditPending:
		case slices.Contains(accept, edit.ID):
			if toolset == nil {
				toolset = tools(*message)
			}
			result := toolset.Call(ctx, llm.ToolCall{ID: edit.ID, Name: edit.Tool, Arguments: edit.Input})
			if result.IsError {
				verdicts[edit.ID] = verdict{EditFailed, strings.TrimPrefix(result.Text, "error: ")}
			} else {
				verdicts[edit.ID] = verdict{status: EditAccepted}
			}
		case slices.Contains(reject, edit.ID):
			verdicts[edit.ID] = verdict{status: EditRejected}
		}
	}
	if len(verdicts) == 0 {
		return file, nil
	}

	file, err = e.store.Update(ref, func(file *core.ChatFile) error {
		message := findMessage(file, messageID)
		if message == nil {
			return ErrUnchanged // the chat was cleared meanwhile
		}
		for i := range message.PendingEdits {
			edit := &message.PendingEdits[i]
			if v, ok := verdicts[edit.ID]; ok && edit.Status == EditPending {
				edit.Status, edit.Error = v.status, v.reason
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	e.changed(ref, e.Turn(ref) != nil)
	return file, nil
}
