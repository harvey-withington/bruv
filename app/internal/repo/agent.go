package repo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Per-field caps applied to tool-call payloads before they're written to
// disk. Without these, an agent that writes large files (e.g. a news
// scanner dumping web-fetch results to disk) can balloon the agent.json
// file into megabytes, which every GetAgentConfig call then drags along.
const (
	maxToolInputChars  = 800
	maxToolResultChars = 400
)

// sanitizeToolCalls returns a copy of the tool actions with oversized
// Input and Result fields truncated. This is a one-way operation: the
// full payloads are not preserved. Intended to be applied just before
// persisting a run so the stored history stays small.
func sanitizeToolCalls(actions []core.ToolAction) []core.ToolAction {
	if len(actions) == 0 {
		return actions
	}
	out := make([]core.ToolAction, len(actions))
	for i, a := range actions {
		out[i] = core.ToolAction{
			Tool:   a.Tool,
			Input:  truncateAny(a.Input, maxToolInputChars),
			Result: truncateString(a.Result, maxToolResultChars),
		}
	}
	return out
}

// truncateString shortens s to maxLen characters, appending an ellipsis
// marker so consumers can tell the value was trimmed. Empty strings are
// returned as-is.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "… (truncated)"
}

// truncateAny renders v as JSON and truncates it if the result is too
// long. The returned value is always safe to re-marshal. For small values
// the original is returned unchanged so typed data (objects, numbers)
// keeps its shape in the UI.
func truncateAny(v any, maxLen int) any {
	if v == nil {
		return nil
	}
	buf, err := json.Marshal(v)
	if err != nil || len(buf) <= maxLen {
		return v
	}
	return truncateString(string(buf), maxLen)
}

// agentFilePath returns the path to a card's agent config file.
func (r *Repository) agentFilePath(cardID string) string {
	return filepath.Join(r.Root, cardsDir, safeSeg(cardID)+".agent.json")
}

// agentRunsFilePath returns the path to a card's agent run history.
// Empty string when RunsDir isn't configured — runs then live inside
// the `.agent.json` alongside config.
//
// When set, runs live in <RunsDir>/<cardID>.json, outside the repo
// tree, so git/Syncthing/Dropbox don't pick them up: sharing a repo
// must not mix one person's run history into another's.
func (r *Repository) agentRunsFilePath(cardID string) string {
	if r.RunsDir == "" {
		return ""
	}
	return filepath.Join(r.RunsDir, safeSeg(cardID)+".json")
}

// SetRunsDir configures the server-side runs directory, creating it if
// needed. Call it after Open/Init with a per-repo path outside the repo.
//
// Empty is a valid state: runs are then stored merged into the in-repo
// agent file.
func (r *Repository) SetRunsDir(dir string) error {
	if dir == "" {
		r.RunsDir = ""
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("runs dir: %w", err)
	}
	r.RunsDir = dir
	return nil
}

// loadAgentRuns reads runs from the split runs file. Returns empty
// slice when RunsDir is unset, the file doesn't exist, or it's
// malformed — run history is non-authoritative, so failing loud
// here would just punish users whose history file corrupted.
func (r *Repository) loadAgentRuns(cardID string) []core.AgentRun {
	path := r.agentRunsFilePath(cardID)
	if path == "" {
		return nil
	}
	if !fileExists(path) {
		return nil
	}
	var file struct {
		CardID string          `json:"card_id"`
		Runs   []core.AgentRun `json:"runs"`
	}
	if err := readJSON(path, &file); err != nil {
		return nil
	}
	return file.Runs
}

// saveAgentRuns writes runs to the split runs file. No-op when
// RunsDir isn't configured — the caller writes the merged file in
// that case.
func (r *Repository) saveAgentRuns(cardID string, runs []core.AgentRun) error {
	path := r.agentRunsFilePath(cardID)
	if path == "" {
		return nil
	}
	payload := struct {
		CardID string          `json:"card_id"`
		Runs   []core.AgentRun `json:"runs"`
	}{CardID: cardID, Runs: runs}
	return writeJSON(path, payload)
}

// GetAgentConfig retrieves the agent configuration for a card.
// Returns a default AgentFile if no agent config file exists yet.
//
// Storage split: config lives in cards/<id>.agent.json (syncs with the
// repo); runs live in <RunsDir>/<id>.json (server-side, doesn't sync).
// An .agent.json with embedded runs is migrated on first read — both
// files are rewritten and the in-repo copy no longer carries run
// history.
//
// Run data is sanitized on read, so the returned payload never carries
// full tool-call bodies even when an old file stored them.
//
// Takes the card's agent lock because the migration / compaction above
// rewrites files.
func (r *Repository) GetAgentConfig(cardID string) (*core.AgentFile, error) {
	unlock := r.lockAgent(cardID)
	defer unlock()
	return r.loadAgentFileLocked(cardID)
}

// ErrAgentNotFound is returned by UpdateAgentConfig when the card has no
// agent file yet — it refuses to create one.
var ErrAgentNotFound = core.Errorf(core.ErrNotFound, "this card has no agent")

// lockAgent takes the one lock covering a card's .agent.json AND its
// split runs file, so config and run writers serialize.
func (r *Repository) lockAgent(cardID string) func() {
	return lockPath(r.agentFilePath(cardID))
}

// loadAgentFileLocked is GetAgentConfig's body; the caller holds
// lockAgent(cardID).
func (r *Repository) loadAgentFileLocked(cardID string) (*core.AgentFile, error) {
	path := r.agentFilePath(cardID)
	if !fileExists(path) {
		return &core.AgentFile{
			CardID: cardID,
			Config: core.AgentConfig{
				Status:       core.AgentStatusDisabled,
				AllowedTools: []string{},
			},
			Runs: []core.AgentRun{},
		}, nil
	}

	var af core.AgentFile
	if err := readJSON(path, &af); err != nil {
		return nil, fmt.Errorf("read agent file for card %q: %w", cardID, err)
	}

	// Migration: if the in-repo file carries embedded runs AND a
	// runs directory is configured, move the runs out. Rewrites the
	// in-repo file without runs so next read is clean. One-shot per
	// file — idempotent once migrated.
	migratedFromMerged := false
	if r.RunsDir != "" && len(af.Runs) > 0 {
		sideRuns := r.loadAgentRuns(cardID)
		if len(sideRuns) == 0 {
			// Nothing side-stored yet — the embedded runs ARE the
			// history. Split them out.
			if err := r.saveAgentRuns(cardID, af.Runs); err != nil {
				return nil, fmt.Errorf("migrate agent runs for card %q: %w", cardID, err)
			}
		}
		af.Runs = nil // drop from in-repo file
		migratedFromMerged = true
	}

	// Overlay server-side runs if the split is active.
	if r.RunsDir != "" {
		af.Runs = r.loadAgentRuns(cardID)
	}

	// Sanitize any runs we ended up with.
	origSize := int64(0)
	if fi, err := os.Stat(path); err == nil {
		origSize = fi.Size()
	}
	for i := range af.Runs {
		af.Runs[i].ToolCalls = sanitizeToolCalls(af.Runs[i].ToolCalls)
		af.Runs[i].Summary = truncateString(af.Runs[i].Summary, 600)
		af.Runs[i].Error = truncateString(af.Runs[i].Error, 600)
	}

	// Rewrite the in-repo file if the migration stripped runs, or if
	// sanitizing shrank it meaningfully.
	if migratedFromMerged {
		configOnly := core.AgentFile{CardID: cardID, Config: af.Config}
		_ = writeJSON(path, configOnly)
	} else if origSize > 0 {
		if sanitized, err := json.MarshalIndent(af, "", "  "); err == nil {
			saved := origSize - int64(len(sanitized))
			if saved > 8*1024 || (origSize > 0 && saved*5 > origSize) {
				_ = writeJSON(path, af)
			}
		}
	}
	return &af, nil
}

// SaveAgentConfig persists the agent configuration for a card. When
// the runs-dir split is active, config is written alone; run history
// stays in its separate file untouched.
//
// This is a blind replace of the whole config; for a read-modify-write
// use UpdateAgentConfig so concurrent edits aren't lost.
func (r *Repository) SaveAgentConfig(cardID string, config core.AgentConfig) error {
	unlock := r.lockAgent(cardID)
	defer unlock()
	af, err := r.loadAgentFileLocked(cardID)
	if err != nil {
		return err
	}
	af.Config = config
	return r.writeAgentConfigLocked(cardID, af)
}

// UpdateAgentConfig loads the card's agent config under its lock, applies
// fn and saves the result — the read-modify-write counterpart of
// SaveAgentConfig. Returns ErrAgentNotFound (without creating a file)
// when the card has no agent file. fn returning ErrNoChange skips the
// write and returns the current config with a nil error (MutateCard's
// contract); any other error from fn aborts without writing and is
// returned as-is. fn must not call other agent-locking methods for the
// same card.
func (r *Repository) UpdateAgentConfig(cardID string, fn func(cfg *core.AgentConfig) error) (*core.AgentConfig, error) {
	if err := validID(cardID); err != nil {
		return nil, err
	}
	unlock := r.lockAgent(cardID)
	defer unlock()
	if !fileExists(r.agentFilePath(cardID)) {
		return nil, fmt.Errorf("card %q: %w", cardID, ErrAgentNotFound)
	}
	af, err := r.loadAgentFileLocked(cardID)
	if err != nil {
		return nil, err
	}
	if err := fn(&af.Config); err != nil {
		if errors.Is(err, ErrNoChange) {
			cfg := af.Config
			return &cfg, nil
		}
		return nil, err
	}
	if err := r.writeAgentConfigLocked(cardID, af); err != nil {
		return nil, err
	}
	cfg := af.Config
	return &cfg, nil
}

// writeAgentConfigLocked persists af's config. With the runs-dir split
// active only the config goes in the in-repo file; run history stays in
// its separate file untouched. Caller holds lockAgent(cardID).
func (r *Repository) writeAgentConfigLocked(cardID string, af *core.AgentFile) error {
	af.CardID = cardID
	if r.RunsDir != "" {
		configOnly := core.AgentFile{CardID: cardID, Config: af.Config}
		return writeJSON(r.agentFilePath(cardID), configOnly)
	}
	return writeJSON(r.agentFilePath(cardID), af)
}

// AppendAgentRun adds a run to a card's agent history, keeping the
// most recent 50. Tool call payloads are truncated before persistence
// so disk usage stays bounded even with verbose agents.
func (r *Repository) AppendAgentRun(cardID string, run core.AgentRun) error {
	unlock := r.lockAgent(cardID)
	defer unlock()

	// Read existing runs (from split file if configured, else from
	// merged in-repo file).
	var runs []core.AgentRun
	var merged *core.AgentFile
	if r.RunsDir != "" {
		runs = r.loadAgentRuns(cardID)
	} else {
		af, err := r.loadAgentFileLocked(cardID)
		if err != nil {
			return err
		}
		merged = af
		runs = af.Runs
	}

	if run.ID == "" {
		run.ID = uuid.New().String()[:8]
	}
	run.CardID = cardID
	run.ToolCalls = sanitizeToolCalls(run.ToolCalls)
	run.Summary = truncateString(run.Summary, 600)
	run.Error = truncateString(run.Error, 600)

	runs = append([]core.AgentRun{run}, runs...)
	const maxRuns = 50
	if len(runs) > maxRuns {
		runs = runs[:maxRuns]
	}

	if r.RunsDir != "" {
		return r.saveAgentRuns(cardID, runs)
	}
	merged.Runs = runs
	return writeJSON(r.agentFilePath(cardID), merged)
}

// ListAgentRuns returns the run history for a card's agent.
func (r *Repository) ListAgentRuns(cardID string) ([]core.AgentRun, error) {
	if r.RunsDir != "" {
		return r.loadAgentRuns(cardID), nil
	}
	af, err := r.GetAgentConfig(cardID)
	if err != nil {
		return nil, err
	}
	return af.Runs, nil
}

// ClearAgentRuns removes all run history for a card's agent,
// preserving config.
func (r *Repository) ClearAgentRuns(cardID string) error {
	unlock := r.lockAgent(cardID)
	defer unlock()
	if r.RunsDir != "" {
		return r.saveAgentRuns(cardID, []core.AgentRun{})
	}
	af, err := r.loadAgentFileLocked(cardID)
	if err != nil {
		return err
	}
	af.Runs = []core.AgentRun{}
	return writeJSON(r.agentFilePath(cardID), af)
}

// DeleteAgent removes a card's agent config file AND its runs
// file. No error if either doesn't exist.
func (r *Repository) DeleteAgent(cardID string) error {
	unlock := r.lockAgent(cardID)
	defer unlock()
	if err := os.Remove(r.agentFilePath(cardID)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete agent file for card %q: %w", cardID, err)
	}
	if runsPath := r.agentRunsFilePath(cardID); runsPath != "" {
		if err := os.Remove(runsPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("delete agent runs file for card %q: %w", cardID, err)
		}
	}
	return nil
}

// ListAgentCardIDs is the id of every card that has an agent file, in
// name order.
func (r *Repository) ListAgentCardIDs() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(r.Root, cardsDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("list agents: %w", err)
	}
	const suffix = ".agent.json"
	var ids []string
	for _, entry := range entries {
		if name := entry.Name(); !entry.IsDir() && strings.HasSuffix(name, suffix) {
			ids = append(ids, strings.TrimSuffix(name, suffix))
		}
	}
	return ids, nil
}

// HasAgent reports whether a card has an agent file.
func (r *Repository) HasAgent(cardID string) bool {
	return validID(cardID) == nil && fileExists(r.agentFilePath(cardID))
}
