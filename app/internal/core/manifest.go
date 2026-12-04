package core

import "time"

// Manifest holds repository-level metadata stored in .bruv/manifest.json.
//
// ID is a stable UUID generated at repo creation time. It is used to key
// per-user data (chat history, window state, etc.) in the OS config folder
// so that personal state stays separate from the repo itself. The ID
// survives zipping, cloning, and sharing — if Alice shares her repo with
// Bob, both machines see the same ID and keep their chats keyed
// independently in their own config folders.
//
// A repo whose manifest has no ID gets one backfilled when it is opened.
type Manifest struct {
	ID          string    `json:"id"`
	Version     string    `json:"version"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
