package index

import (
	"fmt"
	"strings"
	"time"
)

// SearchResult represents a single search hit.
type SearchResult struct {
	CardID         string
	Title          string
	Type           string
	Rank           float64
	ProjectContext string
}

// Search performs a full-text search across the index.
// Each word in the query gets a prefix wildcard so partial matches work (e.g. "Prem" → "Prem*").
func (idx *Index) Search(query string, limit int) ([]SearchResult, error) {
	return idx.search(query, limit, false)
}

// SearchOrphanedCards performs a full-text search limited to orphaned (inbox) cards.
func (idx *Index) SearchOrphanedCards(query string, limit int) ([]SearchResult, error) {
	return idx.search(query, limit, true)
}

// search runs one FTS query; orphanedOnly limits it to cards with no pins.
func (idx *Index) search(query string, limit int, orphanedOnly bool) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 50
	}
	ftsQuery := ftsPrefixQuery(query)
	if ftsQuery == "" {
		return nil, nil
	}

	sqlQuery := `
		SELECT f.id, f.title, c.type, rank, c.project_context
		FROM cards_fts f
		JOIN cards c ON c.rid = f.rowid AND c.id = f.id
		WHERE cards_fts MATCH ?`
	if orphanedOnly {
		sqlQuery += `
		  AND NOT EXISTS (SELECT 1 FROM pins p WHERE p.card_id = c.id)`
	}
	sqlQuery += `
		ORDER BY rank
		LIMIT ?`

	rows, err := idx.db.Query(sqlQuery, ftsQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("search query: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.CardID, &r.Title, &r.Type, &r.Rank, &r.ProjectContext); err != nil {
			return nil, fmt.Errorf("scan result: %w", err)
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

// ftsPrefixQuery turns free text into an FTS5 MATCH expression, or "" for
// blank input. Each word becomes a quoted FTS5 string with a prefix
// wildcard: `"non-fiction"*`. Unquoted, FTS5 reads `-` as NOT, `:` as a
// column filter and so on — "Non-Fiction" fails with "no such column:
// Fiction". A double quote inside a term is doubled, which is FTS5's
// own escape.
func ftsPrefixQuery(query string) string {
	words := strings.Fields(query)
	for i, w := range words {
		w = strings.TrimRight(w, "*")
		words[i] = `"` + strings.ReplaceAll(w, `"`, `""`) + `"*`
	}
	return strings.Join(words, " ")
}

// ListCardIDsInCategory returns card IDs pinned to a specific category,
// ordered by position. Keys on category_id alone, so pins whose
// project_id differs from it are still returned, and DISTINCT collapses
// any duplicate (card_id, *, category_id) rows.
func (idx *Index) ListCardIDsInCategory(categoryID string) ([]string, error) {
	return idx.queryIDs(`
		SELECT DISTINCT card_id FROM pins
		WHERE category_id = ?
		ORDER BY position`,
		categoryID,
	)
}

// ListCardIDsByType returns card IDs of a given type.
func (idx *Index) ListCardIDsByType(cardType string) ([]string, error) {
	return idx.queryIDs("SELECT id FROM cards WHERE type = ? ORDER BY updated_at DESC", cardType)
}

// ListCardIDsByTag returns card IDs that have a given tag.
func (idx *Index) ListCardIDsByTag(tag string) ([]string, error) {
	return idx.queryIDs("SELECT card_id FROM tags WHERE tag = ?", tag)
}

// ListRecentCardIDs returns the ids of the cards changed most recently,
// newest first. The index keeps times to the second, so every card that
// shares the last listed card's second is listed too (the result can be
// longer than limit): the caller, which knows the cards' exact times,
// makes the final cut.
func (idx *Index) ListRecentCardIDs(limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}
	return idx.queryIDs(`
		SELECT id FROM cards
		WHERE updated_at >= COALESCE((SELECT updated_at FROM cards ORDER BY updated_at DESC LIMIT 1 OFFSET ?), '')
		ORDER BY updated_at DESC`, limit-1)
}

// ListOrphanedCardIDs returns IDs of cards that have no pins.
func (idx *Index) ListOrphanedCardIDs() ([]string, error) {
	return idx.queryIDs(`
		SELECT c.id FROM cards c
		WHERE NOT EXISTS (SELECT 1 FROM pins p WHERE p.card_id = c.id)
		ORDER BY c.updated_at DESC`)
}

// queryIDs runs a query selecting a single text column.
func (idx *Index) queryIDs(query string, args ...any) ([]string, error) {
	rows, err := idx.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// indexedCard is what IncrementalRefresh needs to know about an indexed card.
type indexedCard struct {
	mtime          time.Time
	projectContext string
}

// indexedCards returns the refresh bookkeeping for every indexed card in
// one query. An unparseable mtime is left zero, so the card is reindexed.
func (idx *Index) indexedCards() (map[string]indexedCard, error) {
	rows, err := idx.db.Query("SELECT id, file_mtime, project_context FROM cards")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := make(map[string]indexedCard)
	for rows.Next() {
		var id, mtime string
		var c indexedCard
		if err := rows.Scan(&id, &mtime, &c.projectContext); err != nil {
			return nil, err
		}
		c.mtime, _ = time.Parse(time.RFC3339Nano, mtime)
		cards[id] = c
	}
	return cards, rows.Err()
}

// CardCount returns the number of cards in the index.
func (idx *Index) CardCount() (int, error) {
	var count int
	err := idx.db.QueryRow("SELECT COUNT(*) FROM cards").Scan(&count)
	return count, err
}

// HasCard reports whether the card is in the index.
func (idx *Index) HasCard(cardID string) (bool, error) {
	var count int
	err := idx.db.QueryRow("SELECT COUNT(*) FROM cards WHERE id = ?", cardID).Scan(&count)
	return count > 0, err
}

// CardPlacement is where the index holds a card to be filed: the
// position it has in each category, by category id.
func (idx *Index) CardPlacement(cardID string) (map[string]int, error) {
	rows, err := idx.db.Query("SELECT category_id, position FROM pins WHERE card_id = ?", cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	placement := map[string]int{}
	for rows.Next() {
		var categoryID string
		var position int
		if err := rows.Scan(&categoryID, &position); err != nil {
			return nil, err
		}
		placement[categoryID] = position
	}
	return placement, rows.Err()
}
