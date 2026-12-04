package app

import (
	"log/slog"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/importer"
)

// TrelloCredentials are the user's Trello API key and token, which
// Trello wants before it hands over a card's uploaded files. A nil field
// means the one saved in the server's preferences; an empty one means
// none, whatever is saved. An import saves neither: that is
// UpdatePreferences, for the fields the user changed.
type TrelloCredentials struct {
	APIKey   *string `json:"api_key,omitempty"`
	APIToken *string `json:"api_token,omitempty"`
}

// TrelloBoardImport is a Trello board to make a project of.
type TrelloBoardImport struct {
	// JSON is the text of the board's export file.
	JSON string `json:"json"`
	// ArchiveMode says what becomes of the board's archived lists and
	// cards: "archive" (the default) keeps them apart in categories named
	// for it, "skip" leaves them out, "inline" imports them where they
	// were.
	ArchiveMode string `json:"archive_mode,omitempty"`
	TrelloCredentials
}

// TrelloCardImport is a single Trello card to make a card of.
type TrelloCardImport struct {
	// JSON is the text of the card's export file.
	JSON string `json:"json"`
	TrelloCredentials
}

// TrelloImportResult says what importing a board made.
type TrelloImportResult struct {
	Project core.Project `json:"project"`
	// Categories, Cards, Tags and Comments count what the project was
	// given.
	Categories int `json:"categories"`
	Cards      int `json:"cards"`
	Tags       int `json:"tags"`
	Comments   int `json:"comments"`
	// Attachments counts the uploaded files that were downloaded;
	// LinkedAttachments, those that couldn't be and were kept as links.
	Attachments       int `json:"attachments"`
	LinkedAttachments int `json:"linked_attachments"`
	// Archived counts the archived cards that were imported;
	// SkippedClosed, the cards that were left out.
	Archived      int `json:"archived"`
	SkippedClosed int `json:"skipped_closed"`
}

// TrelloCardImportResult is the card a Trello card became.
type TrelloCardImportResult struct {
	Card core.Card `json:"card"`
	// Comments counts the comments it came with.
	Comments int `json:"comments"`
	// LinkedAttachments names the uploaded files that couldn't be
	// downloaded (most often: no Trello key and token saved) and were
	// kept as links on the card.
	LinkedAttachments []string `json:"linked_attachments"`
}

// trelloAccess is how the service reaches Trello: with the key and token
// in the preferences. Preferences that can't be read leave them out, and
// the import goes ahead without downloads.
func (s *Service) trelloAccess() importer.Access {
	prefs, err := s.settings.Preferences()
	if err != nil {
		slog.Warn("couldn't read the preferences; importing without Trello credentials", "err", err)
	}
	return importer.Access{APIKey: prefs.TrelloAPIKey, APIToken: prefs.TrelloAPIToken, Client: s.trelloClient}
}

// trelloAccess is how this import reaches Trello: as the vault's service
// does, but for the credentials the call gives.
func (a *RepoAPI) trelloAccess(given TrelloCredentials) importer.Access {
	var access importer.Access
	if a.v.trello != nil {
		access = a.v.trello()
	}
	if given.APIKey != nil {
		access.APIKey = strings.TrimSpace(*given.APIKey)
	}
	if given.APIToken != nil {
		access.APIToken = strings.TrimSpace(*given.APIToken)
	}
	return access
}

// CreateProjectFromTrello makes a new project in a stream of a Trello
// board export: its lists as categories, its cards with their
// descriptions, due dates, labels (as tags), checklists, comments and
// attachments. A failure part-way leaves no project. A single card's
// export is refused; that is CreateCardFromTrello's.
func (a *RepoAPI) CreateProjectFromTrello(streamID string, draft TrelloBoardImport) (*TrelloImportResult, error) {
	board, err := importer.ParseBoard([]byte(draft.JSON))
	if err != nil {
		return nil, err
	}
	mode, err := importer.ParseArchiveMode(draft.ArchiveMode)
	if err != nil {
		return nil, err
	}
	a.v.write.Lock()
	defer a.v.write.Unlock()
	stream, err := a.v.stream(streamID)
	if err != nil {
		return nil, err
	}
	imported, err := importer.ImportBoard(a.v.repo, stream.brand, stream.Slug, board, importer.BoardOptions{
		Archive:       mode,
		Access:        a.trelloAccess(draft.TrelloCredentials),
		FirstCategory: a.v.firstCategoryName(),
	})
	// Tags may have been given colours even by an import that failed.
	a.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	if err != nil {
		return nil, err
	}
	a.treeChanged()
	result := &TrelloImportResult{
		Project:           *imported.Project,
		Categories:        len(imported.CategoryIDs),
		Cards:             imported.Cards,
		Tags:              imported.Tags,
		Comments:          imported.Comments,
		Attachments:       imported.Attachments,
		LinkedAttachments: imported.LinkedAttachments,
		Archived:          imported.Archived,
		SkippedClosed:     imported.SkippedClosed,
	}
	// The project is whole on disk: an index that lags is put right by the
	// next refresh, and is no reason to call the import failed.
	if err := a.v.refreshIndex(); err != nil {
		slog.Warn("couldn't index an imported Trello board", "project", imported.Project.ID, "err", err)
	}
	a.v.hub.Publish(TopicProjectChanged, ProjectChanged{ProjectID: imported.Project.ID})
	return result, nil
}

// CreateCardFromTrello makes a new, untyped card at the end of a
// category of a single Trello card's export, with its description, due
// date, labels (as tags), checklists, comments and attachments. An
// uploaded file that can't be downloaded is kept as a link, and named in
// the result. A board's export is refused; that is
// CreateProjectFromTrello's.
func (a *RepoAPI) CreateCardFromTrello(categoryID string, draft TrelloCardImport) (*TrelloCardImportResult, error) {
	single, err := importer.ParseCard([]byte(draft.JSON))
	if err != nil {
		return nil, err
	}
	imported, err := a.importTrelloCard(categoryID, single, a.trelloAccess(draft.TrelloCredentials))
	if err != nil {
		return nil, err
	}
	card := imported.Card
	// The card's tags become ones its project offers. This takes the write
	// lock itself, so it comes after the import has let it go.
	a.shareTags(card)
	return &TrelloCardImportResult{
		Card:              *card,
		Comments:          imported.Comments,
		LinkedAttachments: imported.LinkedAttachments,
	}, a.cardWritten(card)
}

// importTrelloCard does the part of CreateCardFromTrello that files the
// card, under the write lock.
func (a *RepoAPI) importTrelloCard(categoryID string, single *importer.SingleCard, access importer.Access) (*importer.CardResult, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	if _, err := a.v.category(categoryID); err != nil {
		return nil, err
	}
	imported, err := importer.ImportCard(a.v.repo, categoryID, single, access)
	a.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	if err != nil {
		return nil, err
	}
	card := imported.Card
	if err := a.reindexPins(card.ID); err != nil {
		return nil, err
	}
	a.logActivity(core.ActivityCreated, "", card.ID, card.Title, categoryID)
	if imported.Comments > 0 {
		a.commentsChanged(card.ID)
	}
	a.placementChanged(categoryID)
	return imported, nil
}

// ExportProject returns a project as one document, for the client to
// save: its categories, tags, members and cards, with where each card is
// filed and its comments. Attachments are named, their bytes left out.
func (a *RepoAPI) ExportProject(projectID string) (*importer.ProjectExport, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	return importer.ExportProject(a.v.repo, project.brand, project.stream, project.Slug)
}
