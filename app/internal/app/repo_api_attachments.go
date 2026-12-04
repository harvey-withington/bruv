package app

import (
	"encoding/base64"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// MaxAttachmentBytes caps one attachment. An upload is a single call, and
// the largest call a transport takes has to hold it base64-encoded.
const MaxAttachmentBytes = 10 << 20

// maxAttachmentName caps an attachment's name, in characters.
const maxAttachmentName = 255

// AttachmentDraft is a file to attach to a card.
type AttachmentDraft struct {
	// Name is the file's name; any folders in front of it are dropped.
	Name string `json:"name"`
	// Data is the file's bytes, base64-encoded.
	Data string `json:"data"`
}

// AttachmentTextEdit is a save of a text attachment from the document
// editor.
type AttachmentTextEdit struct {
	Content string `json:"content"`
	// ExpectedHash is the hash of the stamp the editor last saw; the save
	// goes ahead only if the file still has it. Empty overwrites whatever
	// is there.
	ExpectedHash string `json:"expected_hash,omitempty"`
}

// CreateCardAttachment attaches a file to a card.
func (a *RepoAPI) CreateCardAttachment(cardID string, draft AttachmentDraft) (*core.Card, error) {
	name, err := attachmentName(draft.Name)
	if err != nil {
		return nil, err
	}
	data, err := attachmentData(draft.Data)
	if err != nil {
		return nil, err
	}
	card, err := a.v.repo.CreateCardAttachment(cardID, name, data)
	if err != nil {
		return nil, err
	}
	return card, a.cardWritten(card)
}

// DeleteCardAttachment deletes an attachment from a card, and its file.
func (a *RepoAPI) DeleteCardAttachment(cardID, attachmentID string) (*core.Card, error) {
	card, err := a.v.repo.DeleteCardAttachment(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	return card, a.cardWritten(card)
}

// GetCardAttachmentURL returns a short-lived URL for an attachment's
// bytes, relative to the server, that needs no token.
func (a *RepoAPI) GetCardAttachmentURL(cardID, attachmentID string) (string, error) {
	if _, err := a.v.repo.GetCardAttachment(cardID, attachmentID); err != nil {
		return "", err
	}
	return a.urls.url(a.v.repo.Manifest.ID, cardID, attachmentID), nil
}

// GetCardAttachmentText returns a text attachment's content, and the
// stamp to save it against.
func (a *RepoAPI) GetCardAttachmentText(cardID, attachmentID string) (*core.WorkspaceFileContent, error) {
	return a.v.repo.GetAttachmentText(cardID, attachmentID)
}

// GetCardAttachmentStamp returns a text attachment's current stamp, to
// tell whether it changed since it was opened.
func (a *RepoAPI) GetCardAttachmentStamp(cardID, attachmentID string) (*core.WorkspaceFileStamp, error) {
	text, err := a.v.repo.GetAttachmentText(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	return &text.Stamp, nil
}

// UpdateCardAttachmentText saves a text attachment's content, unless the
// file changed since the stamp the edit names.
func (a *RepoAPI) UpdateCardAttachmentText(cardID, attachmentID string, edit AttachmentTextEdit) (*core.WorkspaceSaveResult, error) {
	result, card, err := a.v.repo.UpdateAttachmentText(cardID, attachmentID, edit.Content, edit.ExpectedHash)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return result, nil // diverged: nothing was written
	}
	return result, a.cardWritten(card)
}

// attachmentName cleans the name a file arrives with: the last part of a
// path, without control characters. The name is only ever shown and sent
// back as a download's name; the bytes are stored under the attachment's
// id.
func attachmentName(name string) (string, error) {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, name))
	if name == "" || name == "." || name == ".." {
		return "", core.Errorf(core.ErrInvalid, "an attachment needs a file name")
	}
	if utf8.RuneCountInString(name) > maxAttachmentName {
		return "", core.Errorf(core.ErrInvalid, "an attachment's name can be at most %d characters", maxAttachmentName)
	}
	return name, nil
}

// attachmentData decodes an upload, refusing one over the limit before
// decoding it.
func attachmentData(encoded string) ([]byte, error) {
	tooLarge := core.Errorf(core.ErrInvalid, "an attachment can be at most %d MB", MaxAttachmentBytes>>20)
	if base64.StdEncoding.DecodedLen(len(encoded)) > MaxAttachmentBytes+2 { // +2: padding
		return nil, tooLarge
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, core.Errorf(core.ErrInvalid, "the attachment's data isn't valid base64")
	}
	if len(data) > MaxAttachmentBytes {
		return nil, tooLarge
	}
	return data, nil
}
