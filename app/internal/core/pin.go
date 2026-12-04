package core

import "time"

// Pin represents a card's membership in a specific Project/Category.
type Pin struct {
	CardID     string    `json:"card_id"`
	ProjectID  string    `json:"project_id"`
	CategoryID string    `json:"category_id"`
	Position   int       `json:"position"`
	PinnedAt   time.Time `json:"pinned_at"`
}

// PinFile is the on-disk format for pins/<card-uuid>/pins.json.
type PinFile struct {
	CardID string `json:"card_id"`
	Pins   []Pin  `json:"pins"`
}
