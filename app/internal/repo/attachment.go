package repo

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// CreateCardAttachment stores a file and adds it to the card's FileAttachments list.
// data is the base64-encoded file content. Bytes land at
// <repo>/attachments/<cardID>/<id> with no name suffix, so the
// server can resolve cardID+id to a file path at request time
// without re-reading the card metadata.
func (r *Repository) CreateCardAttachment(cardID, name, data string) (*core.Card, error) {
	// Validate + confirm the card exists BEFORE touching the disk, so a
	// bogus (or traversal) card ID never creates directories or writes
	// caller-controlled bytes.
	if err := validID(cardID); err != nil {
		return nil, err
	}
	if !fileExists(r.cardFilePath(cardID)) {
		return nil, core.Errorf(core.ErrNotFound, "no card with id %q", cardID)
	}

	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("decode attachment: %w", err)
	}

	dir := r.attachmentsDirPath(cardID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create attachments dir: %w", err)
	}

	id := fmt.Sprintf("att-%s", uuid.New().String())
	if err := os.WriteFile(filepath.Join(dir, id), decoded, 0o644); err != nil {
		return nil, fmt.Errorf("write attachment file: %w", err)
	}

	return r.UpdateCard(cardID, func(card *core.Card) {
		card.FileAttachments = append(card.FileAttachments, core.FileAttachment{
			ID:      id,
			Name:    name,
			Mime:    DetectMime(name),
			Size:    int64(len(decoded)),
			AddedAt: time.Now().UTC().Format(time.RFC3339),
		})
	})
}

// DeleteCardAttachment removes a file attachment from a card and
// deletes the underlying file from disk.
func (r *Repository) DeleteCardAttachment(cardID, attachmentID string) (*core.Card, error) {
	return r.UpdateCard(cardID, func(card *core.Card) {
		for i, att := range card.FileAttachments {
			if att.ID == attachmentID {
				_ = os.Remove(r.AttachmentPath(cardID, att.ID))
				card.FileAttachments = append(card.FileAttachments[:i], card.FileAttachments[i+1:]...)
				return
			}
		}
	})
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
	for i := range card.FileAttachments {
		if card.FileAttachments[i].ID == attachmentID {
			return &card.FileAttachments[i], nil
		}
	}
	return nil, core.Errorf(core.ErrNotFound, "no attachment with id %q on card %q", attachmentID, cardID)
}

// DetectMime returns a MIME type guess from the file extension.
func DetectMime(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lower, ".png"):
		return "image/png"
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif"
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp"
	case strings.HasSuffix(lower, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(lower, ".mp4"):
		return "video/mp4"
	case strings.HasSuffix(lower, ".webm"):
		return "video/webm"
	case strings.HasSuffix(lower, ".pdf"):
		return "application/pdf"
	case strings.HasSuffix(lower, ".txt"):
		return "text/plain"
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "text/markdown"
	case strings.HasSuffix(lower, ".csv"):
		return "text/csv"
	case strings.HasSuffix(lower, ".html"), strings.HasSuffix(lower, ".htm"):
		return "text/html"
	case strings.HasSuffix(lower, ".yaml"), strings.HasSuffix(lower, ".yml"):
		return "application/yaml"
	case strings.HasSuffix(lower, ".xml"):
		return "application/xml"
	case strings.HasSuffix(lower, ".json"):
		return "application/json"
	default:
		return "application/octet-stream"
	}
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
