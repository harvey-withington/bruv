package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// commentsFilePath returns the on-disk path for a card's comments file,
// mirroring the sibling-file pattern used by chat and agent state.
func (r *Repository) commentsFilePath(cardID string) string {
	return filepath.Join(r.Root, cardsDir, safeSeg(cardID)+".comments.json")
}

// GetCardComments retrieves all comments for a card.
// Returns an empty CommentFile if no file exists yet.
func (r *Repository) GetCardComments(cardID string) (*core.CommentFile, error) {
	path := r.commentsFilePath(cardID)
	if !fileExists(path) {
		return &core.CommentFile{
			CardID:   cardID,
			Comments: []core.Comment{},
		}, nil
	}

	var cf core.CommentFile
	if err := readJSON(path, &cf); err != nil {
		return nil, fmt.Errorf("read comments file for card %q: %w", cardID, err)
	}
	return &cf, nil
}

// saveComments persists the entire comment file to disk. Callers hold
// the comments file lock across their load → save.
func (r *Repository) saveComments(cf *core.CommentFile) error {
	return writeJSON(r.commentsFilePath(cf.CardID), cf)
}

// CreateCardComment appends a new comment to a card's comment history.
// If createdAt is the zero time, the current time is used; this allows
// importers to preserve original timestamps while interactive adds get "now".
func (r *Repository) CreateCardComment(cardID, author, text string, createdAt time.Time) (*core.Comment, error) {
	if _, err := r.GetCard(cardID); err != nil {
		return nil, err
	}
	unlock := lockPath(r.commentsFilePath(cardID))
	defer unlock()
	cf, err := r.GetCardComments(cardID)
	if err != nil {
		return nil, err
	}

	ts := createdAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	comment := core.Comment{
		ID:        fmt.Sprintf("cm-%s", uuid.New().String()[:8]),
		Author:    author,
		CreatedAt: ts,
		UpdatedAt: ts,
		Text:      text,
	}
	cf.Comments = append(cf.Comments, comment)

	if err := r.saveComments(cf); err != nil {
		return nil, err
	}
	return &comment, nil
}

// UpdateCardComment edits an existing comment's text. The author is not editable.
func (r *Repository) UpdateCardComment(cardID, commentID, text string) (*core.Comment, error) {
	unlock := lockPath(r.commentsFilePath(cardID))
	defer unlock()
	cf, err := r.GetCardComments(cardID)
	if err != nil {
		return nil, err
	}
	for i := range cf.Comments {
		if cf.Comments[i].ID == commentID {
			cf.Comments[i].Text = text
			cf.Comments[i].UpdatedAt = time.Now().UTC()
			if err := r.saveComments(cf); err != nil {
				return nil, err
			}
			updated := cf.Comments[i]
			return &updated, nil
		}
	}
	return nil, core.Errorf(core.ErrNotFound, "no comment with id %q on card %q", commentID, cardID)
}

// DeleteCardComment removes a single comment by ID.
func (r *Repository) DeleteCardComment(cardID, commentID string) error {
	unlock := lockPath(r.commentsFilePath(cardID))
	defer unlock()
	cf, err := r.GetCardComments(cardID)
	if err != nil {
		return err
	}
	filtered := make([]core.Comment, 0, len(cf.Comments))
	found := false
	for _, c := range cf.Comments {
		if c.ID == commentID {
			found = true
			continue
		}
		filtered = append(filtered, c)
	}
	if !found {
		return core.Errorf(core.ErrNotFound, "no comment with id %q on card %q", commentID, cardID)
	}
	cf.Comments = filtered
	return r.saveComments(cf)
}

// DeleteCardComments removes a card's entire comment history from disk.
// No error if the file doesn't exist — used during card deletion.
func (r *Repository) DeleteCardComments(cardID string) error {
	err := os.Remove(r.commentsFilePath(cardID))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete comments file for card %q: %w", cardID, err)
	}
	return nil
}
