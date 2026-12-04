package app

import "github.com/harvey-withington/bruv-2.0/app/internal/core"

// The topics a vault's feed carries. Each has one payload type; the
// contract generator pairs them for the frontend (contract.BRUV.Events).
const (
	// TopicTreeChanged: a brand, stream, project or category was added,
	// changed, moved or deleted. Reload the tree.
	TopicTreeChanged = "tree.changed"
	// TopicProjectChanged: which cards a project's categories hold, or
	// their order, changed. Reload that project's view.
	TopicProjectChanged = "project.changed"
	// TopicCardUpdated: a card was created or its content changed.
	TopicCardUpdated = "card.updated"
	// TopicCardDeleted: a card is gone.
	TopicCardDeleted = "card.deleted"
)

// TreeChanged is TopicTreeChanged's payload: nothing but the fact.
type TreeChanged struct{}

// ProjectChanged is TopicProjectChanged's payload.
type ProjectChanged struct {
	ProjectID string `json:"project_id"`
}

// CardUpdated is TopicCardUpdated's payload: the card as it now is, and
// its tile.
type CardUpdated struct {
	Card    core.Card   `json:"card"`
	Summary CardSummary `json:"summary"`
}

// CardDeleted is TopicCardDeleted's payload.
type CardDeleted struct {
	CardID string `json:"card_id"`
}
