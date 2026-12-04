package app

import (
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// defaultCommentAuthor signs a comment whose draft names no one, when the
// profile has no name either.
const defaultCommentAuthor = "You"

// CommentDraft is a comment to add to a card.
type CommentDraft struct {
	// Author is who wrote it; empty means the person using this BRUV, by
	// the name in their profile.
	Author string `json:"author,omitempty"`
	Text   string `json:"text"`
}

// ListCardComments returns a card's comments, oldest first.
func (a *RepoAPI) ListCardComments(cardID string) ([]core.Comment, error) {
	if _, err := a.v.repo.GetCard(cardID); err != nil {
		return nil, err
	}
	file, err := a.v.repo.GetCardComments(cardID)
	if err != nil {
		return nil, err
	}
	if file.Comments == nil {
		return []core.Comment{}, nil
	}
	return file.Comments, nil
}

// CreateCardComment adds a comment to a card.
func (a *RepoAPI) CreateCardComment(cardID string, draft CommentDraft) (*core.Comment, error) {
	text, err := commentText(draft.Text)
	if err != nil {
		return nil, err
	}
	author := strings.TrimSpace(draft.Author)
	if author == "" {
		author = a.v.profileName()
	}
	if author == "" {
		author = defaultCommentAuthor
	}
	comment, err := a.v.repo.CreateCardComment(cardID, author, text, time.Time{})
	if err != nil {
		return nil, err
	}
	a.logActivity(core.ActivityCommented, "", cardID, a.cardTitle(cardID), "")
	a.commentsChanged(cardID)
	return comment, nil
}

// UpdateCardComment changes a comment's text.
func (a *RepoAPI) UpdateCardComment(cardID, commentID, text string) (*core.Comment, error) {
	text, err := commentText(text)
	if err != nil {
		return nil, err
	}
	comment, err := a.v.repo.UpdateCardComment(cardID, commentID, text)
	if err != nil {
		return nil, err
	}
	a.commentsChanged(cardID)
	return comment, nil
}

// DeleteCardComment deletes a comment from a card.
func (a *RepoAPI) DeleteCardComment(cardID, commentID string) error {
	if err := a.v.repo.DeleteCardComment(cardID, commentID); err != nil {
		return err
	}
	a.commentsChanged(cardID)
	return nil
}

func commentText(text string) (string, error) {
	text = strings.TrimSpace(repo.SanitizeText(text))
	if text == "" {
		return "", core.Errorf(core.ErrInvalid, "a comment needs some text")
	}
	return text, nil
}

func (a *RepoAPI) commentsChanged(cardID string) {
	a.v.hub.Publish(TopicCommentsChanged, CommentsChanged{CardID: cardID})
}
