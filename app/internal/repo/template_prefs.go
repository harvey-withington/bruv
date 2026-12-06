package repo

// Repo-level slide-template preferences.
//
// Auto template selection is tunable per repo: a priority order for
// multi-match URLs and per-template urlHint regex overrides. The prefs
// live in the repo — <root>/template_prefs.json, like card_types.json —
// because the choice of "how my captured posts look" travels with the
// data it styles.
//
// The backend never interprets these values (matching runs in the
// renderer); it only loads and saves them. Regex validity is a renderer
// concern — an uncompilable override falls back to the template's
// built-in hint there.

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// TemplatePrefs is consumed verbatim by the frontend, so its JSON keys are
// camelCase and must not change.
type TemplatePrefs struct {
	// Priority for Auto multi-match: template ids, first match wins;
	// unlisted templates follow in registration order.
	Order []string `json:"order,omitempty"`
	// Per-template urlHint replacement (regex source), keyed by template id.
	URLOverrides map[string]string `json:"urlOverrides,omitempty"`
}

// TemplatePrefsStore is the on-disk wrapper: a version marker around the
// prefs, so the file format can grow.
type TemplatePrefsStore struct {
	Version int `json:"version"`
	TemplatePrefs
}

func (r *Repository) templatePrefsPath() string {
	return filepath.Join(r.Root, "template_prefs.json")
}

// GetTemplatePrefs reads the repo's template prefs. A missing file is the
// normal fresh-repo state and returns empty prefs, not an error.
func (r *Repository) GetTemplatePrefs() (TemplatePrefs, error) {
	data, err := fsutil.ReadFile(r.templatePrefsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return TemplatePrefs{}, nil
		}
		return TemplatePrefs{}, err
	}
	var store TemplatePrefsStore
	if err := json.Unmarshal(data, &store); err != nil {
		return TemplatePrefs{}, err
	}
	return store.TemplatePrefs, nil
}

// SaveTemplatePrefs writes the repo's template prefs.
func (r *Repository) SaveTemplatePrefs(p TemplatePrefs) error {
	store := TemplatePrefsStore{Version: 1, TemplatePrefs: p}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(r.templatePrefsPath(), data, 0o644)
}
