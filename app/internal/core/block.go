package core

// Block is an ordered content element within a card.
// Template fields and user content live in the same list.
type Block struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`               // "text", "checklist", "list", "media", "url", "divider"
	Label    string         `json:"label"`              // display label (e.g. "Description", "Recording Status")
	Key      string         `json:"key,omitempty"`      // schema field key (e.g. "recording_status"); empty for user-added blocks
	Value    any            `json:"value"`              // type-specific value
	Required bool           `json:"required,omitempty"` // from schema — advisory only
	Meta     map[string]any `json:"meta,omitempty"`     // type-specific config (enum options, collapsed state, etc.)
}

// Block type constants.
const (
	BlockText          = "text"
	BlockChecklist     = "checklist"
	BlockList          = "list"
	BlockMedia         = "media"
	BlockURL           = "url"
	BlockDivider       = "divider"
	BlockSelect        = "select"
	BlockNumber        = "number"
	BlockDate          = "date"
	BlockRating        = "rating"
	BlockCheckbox      = "checkbox"
	BlockRadio         = "radio"
	BlockCheckboxGroup = "checkbox_group"
	BlockProgress      = "progress"
	BlockAlarm         = "alarm"
	BlockSlideDeck     = "slide_deck"
	// BlockWorkspaceFiles lists workspace files/folders the card is about;
	// value is []WorkspaceFileEntry, meta.display is "tree" or "flat".
	BlockWorkspaceFiles = "workspace_files"

	// BlockVideo is no longer created; old cards may still carry it.
	BlockVideo = "video"
	// BlockImage is no longer created: UpgradeBlocks makes each one a
	// media block holding its picture.
	BlockImage = "image"
)

// WorkspaceFileEntry is one item of a BlockWorkspaceFiles value: a file or
// folder in a project Workspace that this card is about. Path is
// slash-relative to the workspace root and chokepoint-resolved on every
// use; the entry carries its own workspace id so the block renders (and
// opens the editor) wherever the card renders, Inbox included.
type WorkspaceFileEntry struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Path        string `json:"path"`
	IsDir       bool   `json:"is_dir,omitempty"`
}
