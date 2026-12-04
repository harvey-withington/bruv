package repo

// Text attachments as editable documents.
//
// An attachment is a file the card owns in the vault; a workspace file is
// a file the user owns in a folder BRUV was pointed at. The document
// editor opens both the same way (open: content and stamp; stat: stamp;
// save: guarded by the stamp), so they share core's stamp types. These
// are the attachment half.

import (
	"errors"
	"io/fs"
	"os"
	"unicode/utf8"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// MaxTextAttachmentBytes caps what the editor will open or save: the same
// limit as workspace files. Bigger attachments stay download-only.
const MaxTextAttachmentBytes = 10 << 20

// GetAttachmentText returns a text attachment's content and the stamp the
// editor hands back to UpdateAttachmentText. Binary or oversize
// attachments are refused, so the caller falls back to download/preview.
func (r *Repository) GetAttachmentText(cardID, attachmentID string) (*core.WorkspaceFileContent, error) {
	att, err := r.GetCardAttachment(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	raw, stamp, err := r.readAttachmentText(cardID, att)
	if err != nil {
		return nil, err
	}
	if stamp == nil {
		return nil, core.Errorf(core.ErrNotFound, "%s is missing from the vault", att.Name)
	}
	return &core.WorkspaceFileContent{Content: string(raw), Stamp: *stamp}, nil
}

// UpdateAttachmentText is the guarded write: when expectedHash is set and
// the file no longer carries it, nothing is written and the result reports
// Diverged with the current stamp. An empty expectedHash overwrites. The
// hash check, the write and the attachment record's new size all happen
// under the card's file lock, so two guarded saves can't both pass the
// check. The card is returned only when something was written.
func (r *Repository) UpdateAttachmentText(cardID, attachmentID, content, expectedHash string) (*core.WorkspaceSaveResult, *core.Card, error) {
	if len(content) > MaxTextAttachmentBytes {
		return nil, nil, core.Errorf(core.ErrInvalid, "that is too large to save in BRUV")
	}
	var result core.WorkspaceSaveResult
	card, err := r.MutateCard(cardID, func(card *core.Card) error {
		i := attachmentIndex(card, attachmentID)
		if i < 0 {
			return noAttachment(cardID, attachmentID)
		}
		att := &card.FileAttachments[i]
		// Read even for an overwrite: whatever is there must be text, or
		// a stray save would turn a photo into a text file.
		_, current, err := r.readAttachmentText(cardID, att)
		if err != nil {
			return err
		}
		// A file that has gone missing has nothing to diverge from; the
		// save puts it back.
		if expectedHash != "" && current != nil && current.Hash != expectedHash {
			result = core.WorkspaceSaveResult{Diverged: true, Stamp: *current}
			return ErrNoChange
		}
		path := r.AttachmentPath(cardID, attachmentID)
		if err := fsutil.WriteFileAtomic(path, []byte(content), 0o644); err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		att.Size = info.Size()
		result = core.WorkspaceSaveResult{Stamp: core.NewFileStamp([]byte(content), info.ModTime())}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if result.Diverged {
		return &result, nil, nil
	}
	return &result, card, nil
}

// readAttachmentText reads an attachment the editor may open: its bytes
// and their stamp. A file that is not on disk is a nil stamp, not an
// error; one that is too large or not text is refused.
func (r *Repository) readAttachmentText(cardID string, att *core.FileAttachment) ([]byte, *core.WorkspaceFileStamp, error) {
	path := r.AttachmentPath(cardID, att.ID)
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if info.Size() > MaxTextAttachmentBytes {
		return nil, nil, core.Errorf(core.ErrInvalid, "%s is too large to open in BRUV", att.Name)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	if !utf8.Valid(raw) {
		return nil, nil, core.Errorf(core.ErrInvalid, "%s is not a text file", att.Name)
	}
	stamp := core.NewFileStamp(raw, info.ModTime())
	return raw, &stamp, nil
}
