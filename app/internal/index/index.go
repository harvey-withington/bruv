// Package index is the SQLite index over a repo's files: full-text
// search and the pin queries a board needs. It is a cache, rebuilt from
// the files whenever it is missing or out of date.
package index

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Index is the SQLite performance layer over the file-based repository.
// It is never the source of truth — it can be deleted and rebuilt at any time.
type Index struct {
	db   *sql.DB
	path string
	// cardsDir is the repo's cards directory when the index lives at the
	// standard <repo>/.bruv/index.db, else "". IndexCard stats the card
	// file there so the stored mtime is always the file's own — the value
	// IncrementalRefresh compares against — whatever the caller passed.
	cardsDir string
}

// schemaVersion is the index layout version, kept in PRAGMA user_version.
// An index with any other version is dropped and recreated on Open; the
// caller's IncrementalRefresh then repopulates it from disk (the index is
// a cache, never the source of truth). It must stay in step with the
// version v1 writes, or the two would rebuild each other's index on
// every open of a shared repo.
const schemaVersion = 2

// connParams are applied by the driver to EVERY pooled connection —
// database/sql opens more than one, so a one-off db.Exec("PRAGMA ...")
// would leave the others with busy_timeout=0 and "database is locked"
// failures that silently drift the index.
//
// busy_timeout waits out transient lock contention (another process
// holding the same repo, WAL recovery after an unclean shutdown)
// instead of failing instantly; it
// must be in effect BEFORE journal_mode, because the WAL switch is itself
// the statement that hits the lock — the driver always applies
// busy_timeout first. WAL gives crash safety and readers that see the
// last committed state while a write transaction is open.
//
// _txlock=immediate: every transaction in this package writes, so take
// the write lock at BEGIN, where busy_timeout covers it, instead of a
// mid-transaction read→write upgrade that fails with SQLITE_BUSY.
var connParams = strings.Join([]string{
	"_pragma=busy_timeout(5000)",
	"_pragma=journal_mode(WAL)",
	"_pragma=synchronous(NORMAL)",
	"_txlock=immediate",
}, "&")

// Open opens (or creates) the SQLite index at the given path with WAL mode.
func Open(dbPath string) (*Index, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create index directory: %w", err)
	}
	if strings.ContainsRune(dbPath, '?') {
		return nil, core.Errorf(core.ErrInvalid, "the index path %q contains '?'", dbPath)
	}

	db, err := sql.Open("sqlite", dbPath+"?"+connParams)
	if err != nil {
		return nil, fmt.Errorf("open index db: %w", err)
	}

	idx := &Index{db: db, path: dbPath}
	if filepath.Base(dir) == ".bruv" {
		idx.cardsDir = filepath.Join(filepath.Dir(dir), "cards")
	}
	if err := idx.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}

	return idx, nil
}

// Close closes the index database.
func (idx *Index) Close() error {
	if idx.db != nil {
		return idx.db.Close()
	}
	return nil
}

const schemaSQL = `
	CREATE TABLE IF NOT EXISTS cards (
		rid             INTEGER PRIMARY KEY,
		id              TEXT NOT NULL UNIQUE,
		type            TEXT NOT NULL,
		title           TEXT NOT NULL,
		context_level   TEXT NOT NULL DEFAULT 'project',
		due_date        TEXT,
		created_at      TEXT NOT NULL,
		updated_at      TEXT NOT NULL,
		file_mtime      TEXT NOT NULL,
		project_context TEXT NOT NULL DEFAULT '',
		agent_enabled   BOOLEAN DEFAULT 0,
		agent_status    TEXT DEFAULT '',
		next_run_at     TEXT DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS pins (
		card_id     TEXT NOT NULL,
		project_id  TEXT NOT NULL,
		category_id TEXT NOT NULL,
		position    INTEGER NOT NULL DEFAULT 0,
		pinned_at   TEXT NOT NULL,
		PRIMARY KEY (card_id, project_id, category_id)
	);

	CREATE TABLE IF NOT EXISTS tags (
		card_id TEXT NOT NULL,
		tag     TEXT NOT NULL,
		PRIMARY KEY (card_id, tag)
	);

	CREATE INDEX IF NOT EXISTS idx_pins_project ON pins(project_id, category_id);
	CREATE INDEX IF NOT EXISTS idx_tags_tag ON tags(tag);
	CREATE INDEX IF NOT EXISTS idx_cards_type ON cards(type);
	CREATE INDEX IF NOT EXISTS idx_cards_updated ON cards(updated_at);

	-- rowid = cards.rid; id is kept to guard the join against stray rows.
	CREATE VIRTUAL TABLE IF NOT EXISTS cards_fts USING fts5(
		id UNINDEXED,
		title,
		content,
		tags,
		tokenize='porter unicode61'
	);
	`

// migrate brings the schema to schemaVersion. A mismatched version drops
// every index table and recreates it empty, in one transaction so a
// concurrent opener sees the old layout or the new, never a half-built
// one; the caller's refresh then refills it from disk.
func (idx *Index) migrate() error {
	return idx.inTx(func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			return fmt.Errorf("read schema version: %w", err)
		}
		if version != schemaVersion {
			for _, table := range []string{"cards_fts", "cards", "tags", "pins"} {
				if _, err := tx.Exec("DROP TABLE IF EXISTS " + table); err != nil {
					return fmt.Errorf("drop %s: %w", table, err)
				}
			}
		}
		if _, err := tx.Exec(schemaSQL); err != nil {
			return err
		}
		if version != schemaVersion {
			if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
				return fmt.Errorf("set schema version: %w", err)
			}
		}
		return nil
	})
}

// inTx runs fn in one write transaction, committing only if it succeeds.
func (idx *Index) inTx(fn func(tx *sql.Tx) error) error {
	tx, err := idx.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
