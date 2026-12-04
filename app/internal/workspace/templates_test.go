package workspace

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ft "github.com/harvey-withington/bruv-2.0/app/internal/foldertemplate"
)

func ptr(s string) *string { return &s }

// templateIn makes a template folder at root/rel asking for one "name".
func templateIn(t *testing.T, root, rel string, d FolderTemplateDescriptor, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if d.Parameters == nil {
		d.Parameters = []FolderTemplateParam{{Name: "name", Type: "text", Prompt: ptr("Name?"), ReplaceInFileNames: true, ReplaceInFiles: true}}
	}
	if err := SaveTemplate(dir, d); err != nil {
		t.Fatal(err)
	}
	write(t, dir, files)
	return dir
}

func TestScanTemplatesFindsTemplateRootsAndStopsThere(t *testing.T) {
	root := tree(t, map[string]string{"plain/readme.txt": "", ".git/x": ""})
	templateIn(t, root, "Shows/{name}", FolderTemplateDescriptor{Name: "Show", Description: "A show"}, map[string]string{"a.txt": ""})
	templateIn(t, root, "Shows/{name}/nested", FolderTemplateDescriptor{Name: "Hidden"}, nil)
	templateIn(t, root, ".git/sneaky", FolderTemplateDescriptor{Name: "State"}, nil)
	templateIn(t, root, "Episode", FolderTemplateDescriptor{Name: "Episode", DefaultTargetPath: "../Episodes"}, nil)

	found := ScanTemplates(TemplateSource{Dir: root, IDPrefix: "templates/", Scope: ScopeBrand, BrandID: "b1"})
	var ids []string
	for _, tpl := range found {
		ids = append(ids, tpl.ID)
		if tpl.Scope != ScopeBrand || tpl.BrandID != "b1" || tpl.Parameters == nil {
			t.Errorf("template = %+v", tpl)
		}
	}
	if want := []string{"templates/Episode", "templates/Shows/{name}"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if found[0].DefaultTargetPath != "../Episodes" || found[1].Description != "A show" {
		t.Errorf("found = %+v", found)
	}
	if got := ScanTemplates(TemplateSource{Dir: filepath.Join(root, "missing")}); got == nil || len(got) != 0 {
		t.Errorf("a missing folder scanned as %v", got)
	}
	// The source itself may be a template: its id is the bare prefix.
	if got := ScanTemplates(TemplateSource{Dir: filepath.Join(root, "Episode"), IDPrefix: "workspace:w1:"}); len(got) != 1 || got[0].ID != "workspace:w1:" {
		t.Errorf("a source that is a template scanned as %+v", got)
	}
}

func TestVaultTemplateDirAcceptsOnlyTemplateFolders(t *testing.T) {
	vault := tree(t, map[string]string{"cards/": "", "templates/T/": "", "brands/b/templates/T/": ""})
	for _, id := range []string{"templates/T", `templates\T`, "brands/b/templates/T", "templates/Deep/{title}"} {
		if _, err := VaultTemplateDir(vault, id); err != nil {
			t.Errorf("VaultTemplateDir(%q): %v", id, err)
		}
	}
	for _, id := range []string{"", "templates", "cards", "cards/x", "brands/b", "brands/b/templates", "brands/b/streams/s", "templates/../cards", "../templates/T", filepath.Join(vault, "templates", "T")} {
		if dir, err := VaultTemplateDir(vault, id); err == nil {
			t.Errorf("VaultTemplateDir(%q) = %q, want a refusal", id, dir)
		}
	}
}

func TestSaveLoadAndDeleteATemplate(t *testing.T) {
	root := tree(t, map[string]string{"folder/keep.txt": "x"})
	dir := filepath.Join(root, "folder")
	if _, err := LoadTemplate(dir); !errors.Is(err, ft.ErrNotATemplate) {
		t.Errorf("a plain folder loaded: %v", err)
	}
	if err := DeleteTemplate(dir); !errors.Is(err, ft.ErrNotATemplate) {
		t.Errorf("a plain folder was deleted as a template: %v", err)
	}
	want := FolderTemplateDescriptor{Name: "N", Description: "D", DefaultTargetPath: "out", Parameters: []FolderTemplateParam{
		{Name: "title", Type: "text", Prompt: ptr("Title?"), Placeholder: ptr("e.g."), DefaultValue: ptr(""), Match: ptr(`\{title\}`), ReplaceInFileNames: true},
		{Name: "internal", Type: "text", ReplaceInFiles: true},
	}}
	if err := SaveTemplate(dir, want); err != nil {
		t.Fatal(err)
	}
	// The file is the C# app's format: camelCase.
	if raw := readFile(t, dir, ".ft", "template.json"); !strings.Contains(raw, `"defaultTargetPath": "out"`) || !strings.Contains(raw, `"replaceInFileNames": true`) {
		t.Errorf("descriptor on disk:\n%s", raw)
	}
	got, err := LoadTemplate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "N" || len(got.Parameters) != 2 || *got.Parameters[0].DefaultValue != "" || got.Parameters[1].Prompt != nil || got.Parameters[1].DefaultValue != nil {
		t.Errorf("loaded %+v", got)
	}
	if err := SaveTemplate(filepath.Join(root, "missing"), want); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("saving into a folder that isn't there: %v", err)
	}
	if err := DeleteTemplate(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the template's folder is still there")
	}
}

func TestPreviewAndGenerate(t *testing.T) {
	root := tree(t, nil)
	dir := templateIn(t, root, "{name}", FolderTemplateDescriptor{Name: "T"}, map[string]string{"{name}.md.ft$": "# {{$name}} for {{$bruvProject}}"})

	preview, err := PreviewTemplate(dir, map[string]string{"name": "Pilot"}, nil)
	if err != nil || preview.Warnings == nil {
		t.Fatal(err, preview)
	}
	if len(preview.Entries) != 2 || preview.Entries[1].OutputPath != "Pilot/Pilot.md" || !preview.Entries[1].Processed || preview.Entries[1].SourcePath != "{name}.md.ft$" {
		t.Errorf("preview = %+v", preview.Entries)
	}

	target := filepath.Join(root, "out")
	made, err := GenerateTemplate(dir, target, map[string]string{"name": "Pilot"}, map[string]string{"bruvProject": "Show"})
	if err != nil || made != filepath.Join(target, "Pilot") {
		t.Fatalf("GenerateTemplate = %q, %v", made, err)
	}
	if got := readFile(t, made, "Pilot.md"); got != "# Pilot for Show" {
		t.Errorf("content = %q", got)
	}
	if _, err := GenerateTemplate(dir, target, map[string]string{"name": "../../escaped"}, nil); err == nil {
		t.Error("a value with .. in it generated")
	}
}

func TestTemplateTargetStaysInsideTheWorkspace(t *testing.T) {
	ws := tree(t, map[string]string{"Show/Episodes/": ""})
	elsewhere := tree(t, nil)
	inside := templateIn(t, ws, "Show/_Template", FolderTemplateDescriptor{DefaultTargetPath: "Episodes"}, nil)
	noDefault := templateIn(t, ws, "Show/_Plain", FolderTemplateDescriptor{}, nil)
	climbs := templateIn(t, ws, "_Climber", FolderTemplateDescriptor{DefaultTargetPath: "../.."}, nil)
	absolute := templateIn(t, ws, "_Absolute", FolderTemplateDescriptor{DefaultTargetPath: elsewhere}, nil)
	fromVault := templateIn(t, elsewhere, "templates/T", FolderTemplateDescriptor{DefaultTargetPath: "Episodes"}, nil)

	for name, c := range map[string]struct{ dir, rel, want string }{
		"the user's choice":         {inside, "Other/Place", filepath.Join(ws, "Other", "Place")},
		"the template's default":    {inside, "", filepath.Join(ws, "Show", "Episodes")},
		"no default: the root":      {noDefault, "", ws},
		"the choice over a default": {climbs, "Show", filepath.Join(ws, "Show")},
	} {
		if got, err := TemplateTarget(ws, c.dir, c.rel); err != nil || got != c.want {
			t.Errorf("%s: TemplateTarget = %q, %v; want %q", name, got, err, c.want)
		}
	}
	for name, c := range map[string]struct{ dir, rel string }{
		"a choice that climbs out":            {inside, "../out"},
		"a default that climbs out":           {climbs, ""},
		"an absolute default elsewhere":       {absolute, ""},
		"a vault template's relative default": {fromVault, ""},
	} {
		if got, err := TemplateTarget(ws, c.dir, c.rel); !errors.Is(err, ErrPathEscapes) {
			t.Errorf("%s: TemplateTarget = %q, %v; want ErrPathEscapes", name, got, err)
		}
	}
}

func TestInspectTemplate(t *testing.T) {
	root := tree(t, map[string]string{"plain/a.txt": "12345", "plain/sub/b.txt": "123"})
	plain, err := InspectTemplate(context.Background(), filepath.Join(root, "plain"))
	if err != nil {
		t.Fatal(err)
	}
	if plain.IsTemplate || plain.SizeBytes != 8 || plain.LargeWarning || plain.Parameters == nil || plain.Issues == nil {
		t.Errorf("plain folder = %+v", plain)
	}

	dir := templateIn(t, root, "tpl", FolderTemplateDescriptor{Name: "T", Parameters: []FolderTemplateParam{
		{Name: "a"}, {Name: "A"}, {Name: "bad", Match: ptr("("), ReplaceInFileNames: true},
	}}, nil)
	got, err := InspectTemplate(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsTemplate || got.Name != "T" || len(got.Parameters) != 3 || len(got.Issues) != 2 {
		t.Errorf("template = %+v", got)
	}
	if _, err := InspectTemplate(context.Background(), filepath.Join(root, "plain", "a.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("inspecting a file: %v", err)
	}
}

func TestImportTemplateCopiesTheFolderOnce(t *testing.T) {
	src := tree(t, nil)
	dir := templateIn(t, src, "My Template", FolderTemplateDescriptor{Name: "Mine"}, map[string]string{"sub/a.txt": "a"})
	dest := filepath.Join(tree(t, nil), "templates")

	name, err := ImportTemplate(dir, dest)
	if err != nil || name != "My Template" {
		t.Fatalf("ImportTemplate = %q, %v", name, err)
	}
	if got := readFile(t, dest, "My Template", "sub", "a.txt"); got != "a" {
		t.Errorf("copied file = %q", got)
	}
	if d, err := LoadTemplate(filepath.Join(dest, "My Template")); err != nil || d.Name != "Mine" {
		t.Errorf("the copy isn't a template: %+v, %v", d, err)
	}
	if _, err := ImportTemplate(dir, dest); !errors.Is(err, ErrExists) {
		t.Errorf("importing twice: %v", err)
	}
	if _, err := ImportTemplate(src, dest); !errors.Is(err, ft.ErrNotATemplate) {
		t.Errorf("importing a plain folder: %v", err)
	}
	bad := templateIn(t, src, "Bad", FolderTemplateDescriptor{Parameters: []FolderTemplateParam{{Name: "x", Match: ptr("("), ReplaceInFileNames: true}}}, nil)
	if _, err := ImportTemplate(bad, dest); err == nil || !strings.Contains(err.Error(), "invalid match pattern") {
		t.Errorf("importing an unsound template: %v", err)
	}
	// A template can't be copied into itself.
	if _, err := ImportTemplate(dir, filepath.Join(dir, "sub")); err == nil {
		t.Error("a template was imported into its own folder")
	}
}

func TestBuiltinTemplatesAreSeededOnce(t *testing.T) {
	vault := tree(t, map[string]string{"templates/Screenplay/mine.txt": "the user's own"})
	written, err := SeedBuiltinTemplates(vault)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(written, []string{"Manuscript"}) {
		t.Errorf("written = %v, want only Manuscript (Screenplay is the user's)", written)
	}
	if got := readFile(t, vault, "templates", "Screenplay", "mine.txt"); got != "the user's own" {
		t.Error("the user's folder was touched")
	}
	found := ScanTemplates(TemplateSource{Dir: filepath.Join(vault, "templates"), IDPrefix: "templates/", Scope: ScopeGlobal})
	if len(found) != 1 || found[0].ID != "templates/Manuscript/{title}" || found[0].Name != "Manuscript" || len(found[0].Parameters) != 2 {
		t.Fatalf("found = %+v", found)
	}
	made, err := GenerateTemplate(filepath.Join(vault, "templates", "Manuscript", "{title}"), filepath.Join(vault, "out"), map[string]string{"title": "The Long Way", "author": "A. Writer"}, nil)
	if err != nil || filepath.Base(made) != "The Long Way" {
		t.Fatalf("generated %q, %v", made, err)
	}
	if got := readFile(t, made, "manuscript.yaml"); !strings.Contains(got, "The Long Way") || !strings.Contains(got, "A. Writer") {
		t.Errorf("manuscript.yaml = %q", got)
	}

	// Deleted by the user, it stays deleted.
	if err := os.RemoveAll(filepath.Join(vault, "templates", "Manuscript")); err != nil {
		t.Fatal(err)
	}
	if written, err := SeedBuiltinTemplates(vault); err != nil || len(written) != 0 {
		t.Errorf("second seeding wrote %v, %v", written, err)
	}
	if _, err := os.Stat(filepath.Join(vault, "templates", "Manuscript")); !os.IsNotExist(err) {
		t.Error("a deleted built-in template came back")
	}
}
