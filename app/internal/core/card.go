package core

import "time"

// ContextLevel controls how much repository context the LLM receives for a card.
type ContextLevel string

const (
	ContextIsolated ContextLevel = "isolated"
	ContextProject  ContextLevel = "project"
	ContextBrand    ContextLevel = "brand"
	ContextGlobal   ContextLevel = "global"
)

// FileAttachment is a file attached to a card (card-level, not per-block).
//
// Bytes live at <repo>/attachments/<cardID>/<id>. There is intentionally
// no on-disk Path field — paths are server-machine-local and would
// break the moment the repo is shared. The server resolves <cardID>+<id>
// to a path at request time.
type FileAttachment struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Mime    string `json:"mime"`
	Size    int64  `json:"size"`
	AddedAt string `json:"added_at"`
}

// Card is the atomic unit of work. Exists once in the repository, can be pinned
// to multiple Projects via Pins.
//
// Description is the card's primary rich-text body (markdown, mentions,
// the lot). Intrinsic — every card has one, even if empty. Reads and
// writes go through dedicated paths (UpdateCardDescription); never
// merge it into the Block list.
//
// Blocks are the structured user-facing fields a card carries —
// checklists, ratings, dates, the per-card-type template entries.
// One Block in the data is one Field in the UI; templates pre-define
// these and switching Card Type merges them into the card.
type Card struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// Rev counts saves: every write of the card file bumps it (cards
	// written before revisions existed read as 0). Offline edits name the
	// revision they were made against so a sync can tell whether the card
	// changed meanwhile — wall clocks across devices can't.
	Rev             int64            `json:"rev,omitempty"`
	ContextLevel    ContextLevel     `json:"context_level"`
	DueDate         *time.Time       `json:"due_date"`
	Tags            []string         `json:"tags"`
	ProjectTagIDs   []string         `json:"labels,omitempty"`  // ProjectTag IDs from the project's tags.json
	Members         []string         `json:"members,omitempty"` // member IDs/usernames
	Blocks          []Block          `json:"blocks"`
	FileAttachments []FileAttachment `json:"file_attachments,omitempty"`
}

// CardEdit is a content edit applied only if the card is still at an
// expected revision (CommitCardEdit). Nil fields are left alone; DueDate
// "" clears the date. The type, attachments and placement are never part
// of it — offline editing covers content only.
type CardEdit struct {
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty"`
	DueDate     *string   `json:"due_date,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	// ProjectTagIDs are ids of tags the card's projects define.
	ProjectTagIDs *[]string `json:"project_tag_ids,omitempty"`
	Blocks        *[]Block  `json:"blocks,omitempty"`
}

// CardCommitResult reports a CommitCardEdit. Conflict means the card had
// moved past the expected revision and nothing was written; Card is then
// the current card so the caller can merge against it and retry.
type CardCommitResult struct {
	Conflict bool  `json:"conflict"`
	Card     *Card `json:"card"`
}
