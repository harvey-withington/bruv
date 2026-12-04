package app

import (
	"slices"

	"github.com/harvey-withington/bruv-2.0/app/internal/index"
)

// CardSearchResult is one card a search found, best match first.
type CardSearchResult struct {
	CardID string `json:"card_id"`
	Title  string `json:"title"`
	Type   string `json:"type"`
	// ProjectContext names where the card is filed ("Brand › Stream ›
	// Project", one per project); empty for an unfiled card.
	ProjectContext string `json:"project_context"`
}

// ListUnfiledCards returns the cards filed in no category, the most
// recently changed first.
func (a *RepoAPI) ListUnfiledCards() ([]CardSummary, error) {
	ids, err := a.v.index.ListOrphanedCardIDs()
	if err != nil {
		return nil, err
	}
	cards := make([]CardSummary, 0, len(ids))
	for _, id := range ids {
		card, err := a.v.repo.GetCard(id)
		if err != nil {
			continue // the index is ahead of a sync; the card isn't here (yet)
		}
		cards = append(cards, summarize(card))
	}
	// The index keeps times to the second; the cards know better.
	slices.SortStableFunc(cards, func(x, y CardSummary) int { return y.UpdatedAt.Compare(x.UpdatedAt) })
	return cards, nil
}

// SearchCards finds cards by their text: each word of the query matches
// words that start with it. A limit of zero or less means fifty.
func (a *RepoAPI) SearchCards(query string, limit int) ([]CardSearchResult, error) {
	return searchResults(a.v.index.Search(query, limit))
}

// SearchUnfiledCards is SearchCards over the cards filed in no category.
func (a *RepoAPI) SearchUnfiledCards(query string, limit int) ([]CardSearchResult, error) {
	return searchResults(a.v.index.SearchOrphanedCards(query, limit))
}

func searchResults(found []index.SearchResult, err error) ([]CardSearchResult, error) {
	if err != nil {
		return nil, err
	}
	results := make([]CardSearchResult, len(found))
	for i, r := range found {
		results[i] = CardSearchResult{CardID: r.CardID, Title: r.Title, Type: r.Type, ProjectContext: r.ProjectContext}
	}
	return results, nil
}
