package repo

import (
	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// legacyCard is core.Card plus what older card files may still carry.
// It is only read, never written: migrate turns it into a core.Card.
type legacyCard struct {
	core.Card
	// Fields was a denormalised mirror of block values; its "description"
	// entry was where the card's description lived.
	Fields map[string]any `json:"fields,omitempty"`
	// Folder bound a card to one workspace folder; it becomes a Workspace
	// Files block holding that one folder entry.
	Folder *legacyCardFolder `json:"folder,omitempty"`
}

type legacyCardFolder struct {
	WorkspaceID string `json:"workspace_id"`
	Path        string `json:"path"`
}

// legacyFolderBlockLabel is the label the migration stamps. The UI
// localizes block-type labels by type, so this only shows where a label
// is rendered verbatim (exports, prompts).
const legacyFolderBlockLabel = "Workspace Files"

func (l *legacyCard) migrate() core.Card {
	card := l.Card

	// 0. A Card Folder becomes a Workspace Files block with one folder
	//    entry, appended so the card's own block order is untouched.
	if l.Folder != nil && l.Folder.WorkspaceID != "" && l.Folder.Path != "" {
		card.Blocks = append(card.Blocks, core.Block{
			ID:    "blk-" + uuid.New().String()[:8],
			Type:  core.BlockWorkspaceFiles,
			Label: legacyFolderBlockLabel,
			Value: []core.WorkspaceFileEntry{{
				ID:          "wsf-" + uuid.New().String()[:8],
				WorkspaceID: l.Folder.WorkspaceID,
				Path:        l.Folder.Path,
				IsDir:       true,
			}},
		})
	}

	// 1. Hoist the description: prefer Fields["description"]; fall back
	//    to the value of any block keyed "description".
	if card.Description == "" {
		if v, ok := l.Fields["description"]; ok {
			if s, ok := v.(string); ok {
				card.Description = s
			}
		}
	}
	if card.Description == "" {
		for _, b := range card.Blocks {
			if b.Key == "description" {
				if s, ok := b.Value.(string); ok {
					card.Description = s
				}
				break
			}
		}
	}

	// 2. Strip any description-keyed block — its value lives in
	//    Card.Description now and the block was redundant.
	if len(card.Blocks) > 0 {
		filtered := card.Blocks[:0]
		for _, b := range card.Blocks {
			if b.Key == "description" {
				continue
			}
			filtered = append(filtered, b)
		}
		card.Blocks = filtered
	}

	// 3. Everything else in Fields is dropped: the blocks still hold
	//    the values it mirrored.

	// 4. Retired block types become the ones that replaced them.
	core.UpgradeBlocks(card.ID, card.Blocks)

	return card
}
