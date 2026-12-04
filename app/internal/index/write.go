package index

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// IndexCard inserts or replaces a card in the index.
// projectContext is an optional string of brand/stream/project names that gets
// prepended to the FTS content so cards are searchable by project name.
// fileMtime is a fallback: when the card's file can be stat'd its own
// mtime is stored instead, so IncrementalRefresh recognises the card as
// up to date rather than reindexing it on every run.
func (idx *Index) IndexCard(card *core.Card, fileMtime time.Time, projectContext string) error {
	if m, ok := idx.cardFileMtime(card.ID); ok {
		fileMtime = m
	}
	return idx.inTx(func(tx *sql.Tx) error {
		return indexCardTx(tx, card, fileMtime, projectContext)
	})
}

// cardFileMtime stats cards/<id>.json next to the index.
func (idx *Index) cardFileMtime(cardID string) (time.Time, bool) {
	if idx.cardsDir == "" {
		return time.Time{}, false
	}
	name := cardID + core.CardFileExt
	if _, ok := core.CardIDFromFileName(name); !ok {
		return time.Time{}, false
	}
	m, err := statMtime(filepath.Join(idx.cardsDir, name))
	return m, err == nil
}

// statMtime is the one way the index reads a card file's mtime. It stats
// the file rather than trusting os.DirEntry.Info: on Windows that comes
// from the directory listing, whose timestamps can lag the file's own —
// the two would never compare equal and the card would reindex forever.
func statMtime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime().UTC(), nil
}

// indexCardTx upserts one card's row, tags and FTS entry. The upsert keeps
// the row's rid (and the agent columns UpdateAgentIndex writes) stable, so
// the FTS entry is replaced by rowid — an O(log n) lookup.
func indexCardTx(tx *sql.Tx, card *core.Card, fileMtime time.Time, projectContext string) error {
	var rid int64
	err := tx.QueryRow(`
		INSERT INTO cards (id, type, title, context_level, due_date, created_at, updated_at, file_mtime, project_context)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			type = excluded.type,
			title = excluded.title,
			context_level = excluded.context_level,
			due_date = excluded.due_date,
			created_at = excluded.created_at,
			updated_at = excluded.updated_at,
			file_mtime = excluded.file_mtime,
			project_context = excluded.project_context
		RETURNING rid`,
		card.ID, card.Type, card.Title, string(card.ContextLevel),
		formatNullableTime(card.DueDate),
		card.CreatedAt.Format(time.RFC3339),
		card.UpdatedAt.Format(time.RFC3339),
		formatMtime(fileMtime),
		projectContext,
	).Scan(&rid)
	if err != nil {
		return fmt.Errorf("upsert card: %w", err)
	}

	// Rebuild tags for this card
	if _, err := tx.Exec("DELETE FROM tags WHERE card_id = ?", card.ID); err != nil {
		return fmt.Errorf("delete old tags: %w", err)
	}
	for _, tag := range card.Tags {
		if _, err := tx.Exec("INSERT OR IGNORE INTO tags (card_id, tag) VALUES (?, ?)", card.ID, tag); err != nil {
			return fmt.Errorf("insert tag: %w", err)
		}
	}

	// Rebuild FTS entry
	if _, err := tx.Exec("DELETE FROM cards_fts WHERE rowid = ?", rid); err != nil {
		return fmt.Errorf("delete old fts: %w", err)
	}

	// Build searchable content from fields, prepend project context
	content := buildSearchContent(card)
	if projectContext != "" {
		content = projectContext + " " + content
	}

	if _, err := tx.Exec("INSERT INTO cards_fts (rowid, id, title, content, tags) VALUES (?, ?, ?, ?, ?)",
		rid, card.ID, card.Title, content, strings.Join(card.Tags, " ")); err != nil {
		return fmt.Errorf("insert fts: %w", err)
	}
	return nil
}

// GetCardProjectContext returns the stored project context for a card, or "" if not found.
func (idx *Index) GetCardProjectContext(cardID string) string {
	var ctx string
	err := idx.db.QueryRow("SELECT project_context FROM cards WHERE id = ?", cardID).Scan(&ctx)
	if err != nil {
		return ""
	}
	return ctx
}

// DeleteCard removes a card from the index entirely.
func (idx *Index) DeleteCard(cardID string) error {
	return idx.inTx(func(tx *sql.Tx) error {
		for _, stmt := range []string{
			"DELETE FROM cards_fts WHERE rowid = (SELECT rid FROM cards WHERE id = ?)",
			"DELETE FROM cards WHERE id = ?",
			"DELETE FROM tags WHERE card_id = ?",
			"DELETE FROM pins WHERE card_id = ?",
		} {
			if _, err := tx.Exec(stmt, cardID); err != nil {
				return fmt.Errorf("remove card: %w", err)
			}
		}
		return nil
	})
}

// UpdateAgentIndex updates the agent-related columns for a card in the index.
func (idx *Index) UpdateAgentIndex(cardID string, enabled bool, status string, nextRunAt string) error {
	_, err := idx.db.Exec(
		"UPDATE cards SET agent_enabled = ?, agent_status = ?, next_run_at = ? WHERE id = ?",
		enabled, status, nextRunAt, cardID,
	)
	return err
}

// IndexPins replaces all pin entries for a card.
func (idx *Index) IndexPins(cardID string, pins []core.Pin) error {
	return idx.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM pins WHERE card_id = ?", cardID); err != nil {
			return err
		}
		return insertPinsTx(tx, pins)
	})
}

// insertPinsTx inserts one card's pins.
func insertPinsTx(tx *sql.Tx, pins []core.Pin) error {
	// A pin file naming one category twice must not poison the index for
	// the whole card (every later pin write for it would fail on the
	// unique key): the first occurrence wins, matching repo.Revalidate.
	seen := make(map[string]bool, len(pins))
	for _, p := range pins {
		key := p.ProjectID + "\x00" + p.CategoryID
		if seen[key] {
			continue
		}
		seen[key] = true
		_, err := tx.Exec(`
			INSERT INTO pins (card_id, project_id, category_id, position, pinned_at)
			VALUES (?, ?, ?, ?, ?)`,
			p.CardID, p.ProjectID, p.CategoryID, p.Position,
			p.PinnedAt.Format(time.RFC3339),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func formatNullableTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

// formatMtime stores a file mtime at full precision: IncrementalRefresh
// compares it for equality with the file's nanosecond ModTime, which a
// seconds-precision RFC3339 value could never match.
func formatMtime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// buildSearchContent flattens the searchable text out of a card for the
// FTS index (the title has its own column): the intrinsic description,
// then every block — text/url block values contribute their string
// verbatim; checklist/list block items contribute their per-item text.
// Anything else (numbers, dates, media URLs) is intentionally skipped —
// searching for "42" across every numeric field would be more noise than
// signal.
func buildSearchContent(card *core.Card) string {
	var parts []string
	if card.Description != "" {
		parts = append(parts, card.Description)
	}
	for _, b := range card.Blocks {
		switch b.Type {
		case core.BlockText, core.BlockURL:
			if s, ok := b.Value.(string); ok && s != "" {
				parts = append(parts, s)
			}
		case core.BlockChecklist, core.BlockList:
			items, ok := b.Value.([]any)
			if !ok {
				continue
			}
			for _, raw := range items {
				m, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if t, _ := m["text"].(string); t != "" {
					parts = append(parts, t)
				}
			}
		case core.BlockWorkspaceFiles:
			// A card is findable by the files it's about.
			items, ok := b.Value.([]any)
			if !ok {
				continue
			}
			for _, raw := range items {
				m, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if p, _ := m["path"].(string); p != "" {
					parts = append(parts, p)
				}
			}
		}
	}
	return strings.Join(parts, " ")
}
