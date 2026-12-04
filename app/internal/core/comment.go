package core

import "time"

// Comment is a user- or import-authored comment on a card.
// Stored separately from the card itself in cards/<cardID>.comments.json,
// matching the on-disk layout used by chat history.
type Comment struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Text      string    `json:"text"`
}

// CommentFile is the on-disk format for cards/<card-uuid>.comments.json.
type CommentFile struct {
	CardID   string    `json:"card_id"`
	Comments []Comment `json:"comments"`
}
