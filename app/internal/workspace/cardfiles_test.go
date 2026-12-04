package workspace

import (
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestCardFileEntriesReadsBothShapesOfABlock(t *testing.T) {
	card := &core.Card{Blocks: []core.Block{
		{Type: core.BlockText, Value: "not files"},
		{Type: core.BlockWorkspaceFiles, Value: []core.WorkspaceFileEntry{{ID: "wsf-1", WorkspaceID: "w", Path: "a.md"}}},
		{Type: core.BlockWorkspaceFiles, Value: []any{
			map[string]any{"id": "wsf-2", "workspace_id": "w", "path": "Chapters", "is_dir": true},
			map[string]any{"workspace_id": "", "path": "no-workspace.md"},
			map[string]any{"workspace_id": "w"},
			"not an entry",
		}},
	}}
	entries := CardFileEntries(card)
	if got, want := CardFilePaths(entries), []string{"a.md", "Chapters/"}; !slices.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
	if entries[1].ID != "wsf-2" || !entries[1].IsDir {
		t.Errorf("entries = %+v", entries)
	}
	if got := CardFileEntries(&core.Card{}); len(got) != 0 {
		t.Errorf("a card with no blocks names %v", got)
	}
}

func TestAllowedCardFileIsTheFileOrUnderTheFolder(t *testing.T) {
	entries := []core.WorkspaceFileEntry{
		{WorkspaceID: "w1", Path: "notes/a.md"},
		{WorkspaceID: "w2", Path: "/Chapters/", IsDir: true},
	}
	for path, want := range map[string]string{
		"notes/a.md":         "w1",
		`notes\a.md`:         "w1",
		"/notes/a.md":        "w1",
		"Chapters":           "w2",
		"Chapters/01.md":     "w2",
		"Chapters/deep/x.md": "w2",
	} {
		if got, ok := AllowedCardFile(entries, path); !ok || got.WorkspaceID != want {
			t.Errorf("AllowedCardFile(%q) = %+v, %v; want workspace %s", path, got, ok, want)
		}
	}
	for _, path := range []string{
		"", "notes", "notes/b.md", "notes/a.md/x", "Chapters2/01.md", "chapters/01.md",
		// Out of a named folder by way of "..": never, whatever it cleans to.
		"Chapters/../secret.md", "Chapters/../notes/a.md", `Chapters\..\secret.md`, "Chapters/./01.md", "..",
	} {
		if got, ok := AllowedCardFile(entries, path); ok {
			t.Errorf("AllowedCardFile(%q) = %+v, want it refused", path, got)
		}
	}
}
