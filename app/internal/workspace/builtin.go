package workspace

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// The templates BRUV comes with are copied into a vault's templates/
// once and never again. From then on they are the user's: edited,
// replaced or deleted, they are not put back. The marker that says
// which were copied is in the vault, so a vault shared by several
// devices is seeded by one of them.
//
// builtin_templates/<Name>/{title}/…: the outer folder is what lands in
// templates/, the inner one is the template (its name, with {title}
// replaced, names the folder generated).

//go:embed all:builtin_templates
var builtinTemplates embed.FS

const (
	builtinDir        = "builtin_templates"
	seedMarkerFile    = ".bruv-builtin.json"
	seedMarkerVersion = 1
)

// seedMarker is templates/.bruv-builtin.json.
type seedMarker struct {
	Version int      `json:"version"`
	Seeded  []string `json:"seeded"`
}

// SeedBuiltinTemplates copies into the vault's templates/ each built-in
// template the vault has not been offered yet, and returns the names of
// those it wrote. A folder of the user's with the same name is left as
// it is, and counted as offered.
func SeedBuiltinTemplates(vaultRoot string) ([]string, error) {
	dir := filepath.Join(vaultRoot, TemplatesDir)
	markerPath := filepath.Join(dir, seedMarkerFile)
	marker := seedMarker{Version: seedMarkerVersion}
	if raw, err := os.ReadFile(markerPath); err == nil {
		if err := json.Unmarshal(raw, &marker); err != nil {
			return nil, fmt.Errorf("%s: %w", markerPath, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	offered := map[string]bool{}
	for _, name := range marker.Seeded {
		offered[name] = true
	}

	entries, err := fs.ReadDir(builtinTemplates, builtinDir)
	if err != nil {
		return nil, err
	}
	var written []string
	changed := false
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || offered[name] {
			continue
		}
		target := filepath.Join(dir, name)
		if _, err := os.Lstat(target); err != nil {
			if err := copyEmbedded(path.Join(builtinDir, name), target); err != nil {
				return written, fmt.Errorf("seed template %s: %w", name, err)
			}
			written = append(written, name)
		}
		marker.Seeded = append(marker.Seeded, name)
		changed = true
	}
	if !changed {
		return nil, nil
	}
	sort.Strings(marker.Seeded)
	raw, err := json.MarshalIndent(marker, "", "  ")
	if err != nil {
		return written, err
	}
	return written, fsutil.WriteFileAtomic(markerPath, append(raw, '\n'), 0o644)
}

// copyEmbedded writes the embedded tree at src to dst, byte for byte.
func copyEmbedded(src, dst string) error {
	return fs.WalkDir(builtinTemplates, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		out := filepath.Join(dst, filepath.FromSlash(p[len(src):]))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		raw, err := builtinTemplates.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, raw, 0o644)
	})
}
