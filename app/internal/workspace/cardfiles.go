package workspace

import (
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// The files a card is about: its Workspace Files blocks name them, and
// a model reading "the card's files" may read exactly those: an entry
// that is a file, and anything under an entry that is a folder.

// CardFileEntries is every entry of every Workspace Files block on the
// card. A block read back from disk holds plain maps; both shapes are
// taken.
func CardFileEntries(card *core.Card) []core.WorkspaceFileEntry {
	var out []core.WorkspaceFileEntry
	for _, b := range card.Blocks {
		if b.Type != core.BlockWorkspaceFiles {
			continue
		}
		switch items := b.Value.(type) {
		case []core.WorkspaceFileEntry:
			out = append(out, items...)
		case []any:
			for _, item := range items {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				id, _ := m["id"].(string)
				p, _ := m["path"].(string)
				ws, _ := m["workspace_id"].(string)
				isDir, _ := m["is_dir"].(bool)
				if p != "" && ws != "" {
					out = append(out, core.WorkspaceFileEntry{ID: id, WorkspaceID: ws, Path: p, IsDir: isDir})
				}
			}
		}
	}
	return out
}

// CardFilePaths is the entries' paths as a person reads them: a folder
// ends in "/".
func CardFilePaths(entries []core.WorkspaceFileEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = strings.Trim(e.Path, "/")
		if e.IsDir {
			out[i] += "/"
		}
	}
	return out
}

// AllowedCardFile is the entry that lets path be read: the file itself,
// or a folder it is under. A path with "." or ".." in it is never
// allowed: it could name something other than it seems to.
func AllowedCardFile(entries []core.WorkspaceFileEntry, path string) (core.WorkspaceFileEntry, bool) {
	clean := strings.Trim(strings.ReplaceAll(path, `\`, "/"), "/")
	for _, segment := range strings.Split(clean, "/") {
		if segment == "." || segment == ".." {
			return core.WorkspaceFileEntry{}, false
		}
	}
	for _, e := range entries {
		own := strings.Trim(e.Path, "/")
		if (!e.IsDir && clean == own) || (e.IsDir && (clean == own || strings.HasPrefix(clean, own+"/"))) {
			return e, true
		}
	}
	return core.WorkspaceFileEntry{}, false
}
