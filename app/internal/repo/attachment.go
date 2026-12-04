package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// CreateCardAttachment stores a file and adds it to the card's
// FileAttachments list. Bytes land at <repo>/attachments/<cardID>/<id>
// with no name suffix, so cardID+id resolve to a path without reading the
// card. The file is written under the card's lock, after the card is
// known to exist, so a bogus (or traversal) card ID never creates
// directories or writes caller-controlled bytes, and a card deleted
// meanwhile leaves no orphan behind.
func (r *Repository) CreateCardAttachment(cardID, name string, data []byte) (*core.Card, error) {
	id := "att-" + uuid.NewString()
	path := r.AttachmentPath(cardID, id)
	card, err := r.MutateCard(cardID, func(card *core.Card) error {
		if err := fsutil.WriteFileAtomic(path, data, 0o644); err != nil {
			return fmt.Errorf("write attachment file: %w", err)
		}
		card.FileAttachments = append(card.FileAttachments, core.FileAttachment{
			ID:      id,
			Name:    name,
			Mime:    DetectMime(name),
			Size:    int64(len(data)),
			AddedAt: time.Now().UTC().Format(time.RFC3339),
		})
		return nil
	})
	if err != nil {
		// The record was not saved: bytes no card names are garbage.
		r.removeAttachmentFile(cardID, id)
		return nil, err
	}
	return card, nil
}

// DeleteCardAttachment removes a file attachment from a card and deletes
// the underlying file from disk. The record goes first: a failed write
// then leaves the attachment whole rather than a record without a file.
func (r *Repository) DeleteCardAttachment(cardID, attachmentID string) (*core.Card, error) {
	card, err := r.MutateCard(cardID, func(card *core.Card) error {
		i := attachmentIndex(card, attachmentID)
		if i < 0 {
			return noAttachment(cardID, attachmentID)
		}
		card.FileAttachments = slices.Delete(card.FileAttachments, i, i+1)
		return nil
	})
	if err != nil {
		return nil, err
	}
	r.removeAttachmentFile(cardID, attachmentID)
	return card, nil
}

// removeAttachmentFile deletes an attachment's bytes, and the card's
// attachment folder once it is empty (os.Remove refuses a folder that
// still holds files).
func (r *Repository) removeAttachmentFile(cardID, attachmentID string) {
	_ = os.Remove(r.AttachmentPath(cardID, attachmentID))
	_ = os.Remove(r.attachmentsDirPath(cardID))
}

// attachmentsDirPath returns the directory holding a card's
// attachment files.
func (r *Repository) attachmentsDirPath(cardID string) string {
	return filepath.Join(r.Root, "attachments", safeSeg(cardID))
}

// AttachmentPath resolves an attachment's location on disk. Returns
// the path even if the file doesn't exist; the caller checks.
func (r *Repository) AttachmentPath(cardID, attachmentID string) string {
	return filepath.Join(r.attachmentsDirPath(cardID), safeSeg(attachmentID))
}

// GetCardAttachment returns the metadata entry for an attachment ID on a
// card.
func (r *Repository) GetCardAttachment(cardID, attachmentID string) (*core.FileAttachment, error) {
	card, err := r.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	i := attachmentIndex(card, attachmentID)
	if i < 0 {
		return nil, noAttachment(cardID, attachmentID)
	}
	return &card.FileAttachments[i], nil
}

func attachmentIndex(card *core.Card, attachmentID string) int {
	return slices.IndexFunc(card.FileAttachments, func(att core.FileAttachment) bool { return att.ID == attachmentID })
}

func noAttachment(cardID, attachmentID string) error {
	return core.Errorf(core.ErrNotFound, "no attachment with id %q on card %q", attachmentID, cardID)
}

// ServedMime is the type to serve an attachment as. The record's type was
// frozen at upload from the extension table of that day, so one added
// before the table learned its extension is stuck at octet-stream in the
// card file; the name is asked again so it renders as what it is.
func ServedMime(att *core.FileAttachment) string {
	if att.Mime != "" && att.Mime != mimeUnknown {
		return att.Mime
	}
	return DetectMime(att.Name)
}

const mimeUnknown = "application/octet-stream"

// mimeByExtension is what DetectMime knows; every other extension is
// mimeUnknown.
var mimeByExtension = map[string]string{
	".jpg":      "image/jpeg",
	".jpeg":     "image/jpeg",
	".png":      "image/png",
	".gif":      "image/gif",
	".webp":     "image/webp",
	".svg":      "image/svg+xml",
	".mp4":      "video/mp4",
	".webm":     "video/webm",
	".pdf":      "application/pdf",
	".txt":      "text/plain",
	".md":       "text/markdown",
	".markdown": "text/markdown",
	".csv":      "text/csv",
	".html":     "text/html",
	".htm":      "text/html",
	".yaml":     "application/yaml",
	".yml":      "application/yaml",
	".xml":      "application/xml",
	".json":     "application/json",
}

// DetectMime returns a MIME type guess from the file extension.
func DetectMime(name string) string {
	if mime, ok := mimeByExtension[strings.ToLower(filepath.Ext(name))]; ok {
		return mime
	}
	return mimeUnknown
}

// duplicateAttachmentFiles copies each attachment file from the source
// card's directory into the destination card's, generating fresh
// attachment IDs so the two cards' on-disk files stay independent.
// Returns a new metadata slice (same order, new IDs). Orphan metadata
// on the source (entries whose underlying file is missing) is dropped
// silently rather than failing the whole duplicate — the copy ends
// up matching the source's actual on-disk state.
func (r *Repository) duplicateAttachmentFiles(srcCardID, dstCardID string, atts []core.FileAttachment) ([]core.FileAttachment, error) {
	dstDir := r.attachmentsDirPath(dstCardID)
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return nil, fmt.Errorf("create attachments dir: %w", err)
	}
	out := make([]core.FileAttachment, 0, len(atts))
	for _, att := range atts {
		srcPath := r.AttachmentPath(srcCardID, att.ID)
		newID := fmt.Sprintf("att-%s", uuid.New().String())
		dstPath := filepath.Join(dstDir, newID)
		if err := copyFile(srcPath, dstPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("copy attachment %q: %w", att.ID, err)
		}
		next := att
		next.ID = newID
		out = append(out, next)
	}
	return out, nil
}
