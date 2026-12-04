package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// workspace connects a folder holding files to the fixture's project
// and returns the folder and the workspace's id.
func (f *fixture) workspace(files map[string]string) (root, id string) {
	f.t.Helper()
	root = f.t.TempDir()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			f.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			f.t.Fatal(err)
		}
	}
	ws := must(f.vault.CreateWorkspace(context.Background(), f.project, root))(f.t)
	return root, ws.ID
}

// answers runs a tool that should work, and checks its answer says each
// of the things wanted.
func (f *fixture) answers(name string, arguments map[string]any, want ...string) string {
	f.t.Helper()
	text := f.call(name, arguments)
	for _, w := range want {
		if !strings.Contains(text, w) {
			f.t.Errorf("%s answered\n%s\nwant it to say %q", name, text, w)
		}
	}
	return text
}

const noWorkspaceAnswer = "No workspace is attached to this project."

func TestWorkspaceIndex(t *testing.T) {
	f := newFixture(t)
	// No workspace is an answer to pass on, not an error to retry.
	f.answers("workspace_index", place, noWorkspaceAnswer)

	f.workspace(map[string]string{"README.md": "# Book\n\nA novel in progress.", "chapters/01.md": "one", "chapters/02.md": "two"})
	text := f.answers("workspace_index", place,
		"Folder with 3 files in 1 folders", "README: A novel in progress.", "types: md (", "\nFiles:\nREADME.md\nchapters/01.md\nchapters/02.md\n")
	if strings.Contains(text, "\nchapters\n") {
		t.Errorf("folders are listed among the files:\n%s", text)
	}

	f.refused("workspace_index", map[string]any{"brand": "Good Egg", "stream": "Apps"}, "brand, stream and project are required")
	f.refused("workspace_index", map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "Nope"}, `project "Nope" not found`)
}

func TestWorkspaceIndexListsOnlySoManyFiles(t *testing.T) {
	f := newFixture(t)
	files := map[string]string{}
	for i := range workspaceTreeEntries + 5 {
		files[filepath.Join("d", "f"+strings.Repeat("0", 3-len(itoa(i)))+itoa(i)+".txt")] = ""
	}
	f.workspace(files)
	text := f.answers("workspace_index", place, "… and 5 more files (tree truncated)")
	if got := strings.Count(text, ".txt\n"); got != workspaceTreeEntries {
		t.Errorf("%d files listed, want %d", got, workspaceTreeEntries)
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func TestWorkspaceStatus(t *testing.T) {
	f := newFixture(t)
	f.answers("workspace_status", place, noWorkspaceAnswer)

	root, _ := f.workspace(map[string]string{"a.md": ""})
	f.answers("workspace_status", place,
		"Origin: local ("+root+")", "Adapter: plain-folder", "Files are on this machine — workspace_read_file works.", "Index last refreshed: 20")

	f.refused("workspace_status", map[string]any{"brand": "Nope", "stream": "Apps", "project": "BRUV"}, `brand "Nope" not found`)
}

func TestWorkspaceReadFile(t *testing.T) {
	f := newFixture(t)
	f.answers("workspace_read_file", with(map[string]any{"path": "a.md"}), noWorkspaceAnswer)

	f.workspace(map[string]string{"chapters/01.md": "It began.", "long.txt": strings.Repeat("x", workspaceReadBytes+10), "image.bin": "\xff\xfe"})
	if got := f.call("workspace_read_file", with(map[string]any{"path": "chapters/01.md"})); got != "It began." {
		t.Errorf("content = %q", got)
	}
	long := f.answers("workspace_read_file", with(map[string]any{"path": "long.txt"}), "[truncated — file is 102410 bytes, showing first 102400]")
	if !strings.HasPrefix(long, strings.Repeat("x", workspaceReadBytes)+"\n\n[") {
		t.Error("a long file isn't cut where it says")
	}

	f.refused("workspace_read_file", place, "path is required")
	f.refused("workspace_read_file", with(map[string]any{"path": "missing.md"}), "missing.md")
	f.refused("workspace_read_file", with(map[string]any{"path": "image.bin"}), "not a text file")
	for _, path := range []string{"../outside.md", "/etc/passwd", `C:\Windows\win.ini`, `..\..\x`} {
		f.refused("workspace_read_file", with(map[string]any{"path": path}), "outside the workspace")
	}
}

func TestReadCardFile(t *testing.T) {
	f := newFixture(t)
	_, wsID := f.workspace(map[string]string{"notes/a.md": "Note A", "Chapters/01.md": "Chapter one", "Chapters/deep/02.md": "Deep", "secret.md": "not the card's"})
	id := f.card("Book")
	f.refused("read_card_file", map[string]any{"card_id": id, "path": "notes/a.md"}, "names no workspace files")

	blocks := []core.Block{{ID: "blk-files", Type: core.BlockWorkspaceFiles, Label: "Workspace Files", Value: []core.WorkspaceFileEntry{
		{ID: "wsf-1", WorkspaceID: wsID, Path: "notes/a.md"},
		{ID: "wsf-2", WorkspaceID: wsID, Path: "Chapters", IsDir: true},
		{ID: "wsf-3", WorkspaceID: "gone", Path: "old/file.md"},
	}}}
	must(f.vault.UpdateCard(id, core.CardEdit{Blocks: &blocks}))(t)

	for path, want := range map[string]string{"notes/a.md": "Note A", "Chapters/01.md": "Chapter one", "/Chapters/deep/02.md": "Deep"} {
		if got := f.call("read_card_file", map[string]any{"card_id": id, "path": path}); got != want {
			t.Errorf("read_card_file %s = %q, want %q", path, got, want)
		}
	}

	// Only what the card names: nothing else of the workspace, by any path.
	for _, path := range []string{"secret.md", "notes/b.md", "Chapters/../secret.md", `Chapters\..\secret.md`, "notes"} {
		f.refused("read_card_file", map[string]any{"card_id": id, "path": path}, "isn't one of the card's workspace files (notes/a.md, Chapters/, old/file.md)")
	}
	f.refused("read_card_file", map[string]any{"card_id": id, "path": "old/file.md"}, "no longer attached")
	f.refused("read_card_file", map[string]any{"card_id": id, "path": "Chapters/missing.md"}, "missing.md")
	f.refused("read_card_file", map[string]any{"card_id": id}, "card_id and path are required")
	f.refused("read_card_file", map[string]any{"card_id": "nope", "path": "a"}, "nope")
}

func TestTemplateListAndParams(t *testing.T) {
	f := newFixture(t)
	f.answers("template_list", nil,
		"- Manuscript (id: templates/Manuscript/{title}, scope: global) — A novel or long-form manuscript",
		"- Screenplay (id: templates/Screenplay/{title}, scope: global)")

	// A brand's own template says whose it is.
	src := filepath.Join(t.TempDir(), "Episode")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	internal, fallback := "", "OOP"
	descriptor := workspace.FolderTemplateDescriptor{Name: "Episode", Parameters: []workspace.FolderTemplateParam{
		{Name: "channel", Prompt: &internal, DefaultValue: &fallback},
		{Match: &fallback, ReplaceInFileNames: true},
	}}
	if err := workspace.SaveTemplate(src, descriptor); err != nil {
		t.Fatal(err)
	}
	brand := must(f.vault.GetTree())(t).Brands[0]
	must(f.vault.ImportFolderTemplate(src, brand.ID))(t)
	f.answers("template_list", nil, "- Episode (id: brands/good-egg/templates/Episode, scope: good-egg)\n")

	if got, want := f.call("template_params", map[string]any{"template_id": "templates/Manuscript/{title}"}),
		"- title (prompt: \"Book title?\")\n- author (prompt: \"Author name?\")\n"; got != want {
		t.Errorf("template_params = %q, want %q", got, want)
	}
	if got, want := f.call("template_params", map[string]any{"template_id": "brands/good-egg/templates/Episode"}), "- channel (internal) default: \"OOP\"\n"; got != want {
		t.Errorf("template_params = %q, want %q", got, want)
	}

	f.refused("template_params", nil, "template_id is required")
	f.refused("template_params", map[string]any{"template_id": "templates/Nope"}, "not a folder template")
	f.refused("template_params", map[string]any{"template_id": "../../etc"}, "")
	// A folder by its path is not a model's to read, template or not.
	f.refused("template_params", map[string]any{"template_id": src}, "not a template id from template_list")
}

func TestTheWorkspaceToolsOnlyRead(t *testing.T) {
	for _, name := range []string{"workspace_index", "workspace_status", "workspace_read_file", "read_card_file", "template_list", "template_params"} {
		if IsWrite(name) {
			t.Errorf("%s counts as a write", name)
		}
	}
}
