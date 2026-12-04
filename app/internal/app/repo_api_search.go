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

const (
	// defaultRecentCards is how many cards ListRecentCards returns when
	// it isn't told.
	defaultRecentCards = 8
	// maxRecentCards is the most it returns, whatever it is told: each
	// card is read from disk.
	maxRecentCards = 200
)

// RecentCard is a card that changed lately, and where it is filed.
type RecentCard struct {
	CardSummary
	// Places is each category the card is filed in; empty for an unfiled
	// card.
	Places []Place `json:"places"`
}

// ListRecentCards returns the cards changed most recently, newest first,
// filed or not. A limit of zero or less means eight; two hundred is the
// most.
func (a *RepoAPI) ListRecentCards(limit int) ([]RecentCard, error) {
	if limit <= 0 {
		limit = defaultRecentCards
	}
	limit = min(limit, maxRecentCards)
	ids, err := a.v.index.ListRecentCardIDs(limit)
	if err != nil {
		return nil, err
	}
	h, err := a.v.loaded()
	if err != nil {
		return nil, err
	}
	cards := make([]RecentCard, 0, len(ids))
	for _, id := range ids {
		card, err := a.v.repo.GetCard(id)
		if err != nil {
			continue // the index is ahead of a sync; the card isn't here (yet)
		}
		recent := RecentCard{CardSummary: summarize(card), Places: []Place{}}
		pins, _ := a.v.repo.ListCardPins(id)
		for _, pin := range pins {
			// A pin can outlive its category; there is nowhere to show.
			if place, ok := h.place(pin.CategoryID); ok {
				recent.Places = append(recent.Places, place)
			}
		}
		cards = append(cards, recent)
	}
	// The index keeps times to the second; the cards know better.
	slices.SortStableFunc(cards, func(x, y RecentCard) int { return y.UpdatedAt.Compare(x.UpdatedAt) })
	if len(cards) > limit {
		cards = cards[:limit]
	}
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
