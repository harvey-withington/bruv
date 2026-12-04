package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// episode is a template asking for one "name", which names its folder
// and a file in it.
var episode = workspace.FolderTemplateDescriptor{
	Name:        "Episode",
	Description: "One episode",
	Parameters: []workspace.FolderTemplateParam{
		{Name: "name", Type: "text", Prompt: ptr("Episode name?"), ReplaceInFileNames: true, ReplaceInFiles: true},
	},
}

var episodeFiles = map[string]string{"script {name}.md.ft$": "# {{$name}}\n{{$bruvBrand}} / {{$bruvStream}} / {{$bruvProject}} / {{$bruvCard}}\n"}

// templateFolder makes a template at root/rel and returns its folder.
func templateFolder(t *testing.T, root, rel string, d workspace.FolderTemplateDescriptor, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(rel))
	ok(t, os.MkdirAll(dir, 0o755))
	ok(t, workspace.SaveTemplate(dir, d))
	writeFiles(t, dir, files)
	return dir
}

func templateIDs(templates []workspace.FolderTemplate) []string {
	ids := make([]string, len(templates))
	for i, tpl := range templates {
		ids[i] = tpl.ID
	}
	return ids
}

func TestAVaultStartsWithTheBuiltinFolderTemplates(t *testing.T) {
	f := newFixture(t)
	templates := must(f.api.ListFolderTemplates())(t)
	same(t, templateIDs(templates), "templates/Manuscript/{title}", "templates/Screenplay/{title}")
	if templates[0].Name != "Manuscript" || templates[0].Scope != workspace.ScopeGlobal || len(templates[0].Parameters) != 2 {
		t.Errorf("Manuscript = %+v", templates[0])
	}
	wantNoNullLists(t, "ListFolderTemplates", templates)

	params := must(f.api.GetFolderTemplateParams("templates/Manuscript/{title}"))(t)
	if len(params) != 2 || params[0].Name != "title" || *params[0].Prompt != "Book title?" || !params[0].ReplaceInFileNames {
		t.Errorf("params = %+v", params)
	}
	_, err := f.api.GetFolderTemplateParams("templates/Nope")
	wantCode(t, err, core.ErrNotFound)
	// An id reaches templates and nothing else in the vault.
	for _, id := range []string{"cards", "brands", "../outside", "templates/../cards", ".bruv"} {
		_, err := f.api.GetFolderTemplateParams(id)
		if err == nil {
			t.Errorf("GetFolderTemplateParams(%q) worked", id)
		}
	}
}

func TestImportUpdateAndDeleteAFolderTemplate(t *testing.T) {
	f := newFixture(t)
	src := templateFolder(t, folder(t, nil), "Episode {name}", episode, episodeFiles)
	f.topics()

	inspection := must(f.api.GetFolderTemplateInspection(bg, src))(t)
	if !inspection.IsTemplate || inspection.Name != "Episode" || inspection.SizeBytes == 0 || inspection.LargeWarning {
		t.Errorf("inspection = %+v", inspection)
	}
	wantNoNullLists(t, "GetFolderTemplateInspection", inspection)

	global := must(f.api.ImportFolderTemplate(src, ""))(t)
	if global.ID != "templates/Episode {name}" || global.Scope != workspace.ScopeGlobal || global.Name != "Episode" {
		t.Errorf("imported = %+v", global)
	}
	same(t, f.topics(), TopicFolderTemplatesChanged)
	branded := must(f.api.ImportFolderTemplate(src, f.brand))(t)
	if branded.ID != "brands/good-egg/templates/Episode {name}" || branded.Scope != workspace.ScopeBrand || branded.BrandID != f.brand {
		t.Errorf("imported for the brand = %+v", branded)
	}
	_, err := f.api.ImportFolderTemplate(src, "")
	wantCode(t, err, core.ErrConflict)
	_, err = f.api.ImportFolderTemplate(src, "no-such-brand")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.ImportFolderTemplate(filepath.Dir(src), "")
	wantCode(t, err, core.ErrNotFound) // a plain folder is no template
	_, err = f.api.ImportFolderTemplate("relative", "")
	wantCode(t, err, core.ErrInvalid)

	ids := templateIDs(must(f.api.ListFolderTemplates())(t))
	if !slices.Contains(ids, global.ID) || ids[len(ids)-1] != branded.ID {
		t.Errorf("listed %v", ids)
	}
	f.topics()

	edited := episode
	edited.Name = "Renamed"
	ok(t, f.api.UpdateFolderTemplate(global.ID, edited))
	same(t, f.topics(), TopicFolderTemplatesChanged)
	if got := must(f.api.GetFolderTemplateInspection(bg, global.ID))(t); got.Name != "Renamed" {
		t.Errorf("after the update: %+v", got)
	}
	if got := fileText(t, src, ".ft", "template.json"); !strings.Contains(got, `"Episode"`) {
		t.Error("the folder it was imported from was changed")
	}

	preview := must(f.api.GetFolderTemplatePreview(global.ID, map[string]string{"name": "Pilot"}))(t)
	if len(preview.Entries) != 2 || preview.Entries[0].OutputPath != "Episode Pilot" || preview.Entries[1].OutputPath != "Episode Pilot/script Pilot.md" {
		t.Errorf("preview = %+v", preview)
	}
	wantNoNullLists(t, "GetFolderTemplatePreview", preview)
	_, err = f.api.GetFolderTemplatePreview(global.ID, map[string]string{"name": "../up"})
	wantCode(t, err, core.ErrInvalid)

	ok(t, f.api.DeleteFolderTemplate(global.ID))
	same(t, f.topics(), TopicFolderTemplatesChanged)
	if slices.Contains(templateIDs(must(f.api.ListFolderTemplates())(t)), global.ID) {
		t.Error("the deleted template is still listed")
	}
	// Only a template of the vault's is the vault's to delete.
	for _, id := range []string{src, "cards", "brands/good-egg", "templates", "../x"} {
		wantCode(t, f.api.DeleteFolderTemplate(id), core.ErrInvalid)
	}
	wantCode(t, f.api.DeleteFolderTemplate("templates/Nope"), core.ErrNotFound)
	if _, err := os.Stat(src); err != nil {
		t.Errorf("a folder outside the vault was deleted: %v", err)
	}
}

func TestCreateWorkspaceFromTemplateGeneratesAndConnects(t *testing.T) {
	f := newFixture(t)
	src := templateFolder(t, folder(t, nil), "{name}", episode, episodeFiles)
	tpl := must(f.api.ImportFolderTemplate(src, ""))(t)
	parent := folder(t, nil)

	_, err := f.api.CreateWorkspaceFromTemplate(bg, f.project, tpl.ID, "", map[string]string{"name": "Pilot"})
	wantCode(t, err, core.ErrInvalid) // no target, and the template names none
	_, err = f.api.CreateWorkspaceFromTemplate(bg, f.project, tpl.ID, "relative", map[string]string{"name": "Pilot"})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateWorkspaceFromTemplate(bg, f.project, tpl.ID, parent, map[string]string{"name": "a/b"})
	wantCode(t, err, core.ErrInvalid)

	ws := must(f.api.CreateWorkspaceFromTemplate(bg, f.project, tpl.ID, parent, map[string]string{"name": "Pilot"}))(t)
	if ws.Origin.URL != filepath.Join(parent, "Pilot") {
		t.Errorf("workspace = %+v", ws)
	}
	if got := fileText(t, parent, "Pilot", "script Pilot.md"); got != "# Pilot\nGood Egg / Apps / BRUV / {{$bruvCard}}\n" {
		t.Errorf("generated %q", got)
	}
	if !must(f.api.GetWorkspace(f.project))(t).Attached {
		t.Error("the generated folder wasn't connected")
	}
	_, err = f.api.CreateWorkspaceFromTemplate(bg, f.project, tpl.ID, parent, map[string]string{"name": "Second"})
	wantCode(t, err, core.ErrConflict)
	if _, err := os.Stat(filepath.Join(parent, "Second")); !os.IsNotExist(err) {
		t.Error("a folder was generated for a project that already has a workspace")
	}
}

func TestCreateWorkspaceFolderFromTemplateStaysInsideTheWorkspace(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"Show/Episodes/": "", "notes.md": ""})
	own := episode
	own.DefaultTargetPath = "Episodes"
	templateFolder(t, root, "Show/_Template {name}", own, episodeFiles)
	card := f.card(t, "The Pilot", f.todo)

	templates := must(f.api.ListProjectFolderTemplates(f.project))(t)
	wsID := must(f.api.GetWorkspace(f.project))(t).Workspace.ID
	resident := "workspace:" + wsID + ":Show/_Template {name}"
	if ids := templateIDs(templates); len(ids) != 3 || ids[0] != resident || templates[0].Scope != workspace.ScopeWorkspace {
		t.Fatalf("project templates = %v", ids)
	}
	if strings.Contains(resident, root) {
		t.Error("a workspace template's id gives away where the folder is on disk")
	}
	f.topics()

	// To the template's own default target, from a card.
	made := must(f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, resident, "", card, map[string]string{"name": "One"}))(t)
	if made != "Show/Episodes/_Template One" {
		t.Errorf("made %q", made)
	}
	if got := fileText(t, root, "Show", "Episodes", "_Template One", "script One.md"); got != "# One\nGood Egg / Apps / BRUV / The Pilot\n" {
		t.Errorf("generated %q", got)
	}
	f.wantWorkspaceChanged(t)
	if idx := must(f.api.GetWorkspaceIndex(f.project))(t); !slices.ContainsFunc(idx.Tree, func(e core.WorkspaceEntry) bool { return e.Path == made }) {
		t.Error("the index wasn't refreshed after generating")
	}

	// To a folder the user chose, with a vault template.
	if made := must(f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, "templates/Screenplay/{title}", "Scripts", "", map[string]string{"title": "Heist"}))(t); made != "Scripts/Heist" {
		t.Errorf("made %q", made)
	}

	for name, call := range map[string]func() (string, error){
		"a target outside": func() (string, error) {
			return f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, resident, "../out", "", map[string]string{"name": "X"})
		},
		"a value that climbs out": func() (string, error) {
			return f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, resident, "", "", map[string]string{"name": "../../../X"})
		},
		"a name already there": func() (string, error) {
			return f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, resident, "", "", map[string]string{"name": "One"})
		},
		"a template id that climbs out of its workspace": func() (string, error) {
			return f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, "workspace:"+wsID+":../"+filepath.Base(root), "", "", nil)
		},
	} {
		if made, err := call(); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: made %q, err %v", name, made, err)
		}
	}
	_, err := f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, "workspace:nope:x", "", "", nil)
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateWorkspaceFolderFromTemplate(bg, f.project, resident, "", "no-such-card", map[string]string{"name": "Y"})
	wantCode(t, err, core.ErrNotFound)
	for _, beside := range []string{"out", "X"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(root), beside)); !os.IsNotExist(err) {
			t.Errorf("%s was generated beside the workspace", beside)
		}
	}
}

func TestAPlainFolderInAWorkspaceCanBeMadeATemplate(t *testing.T) {
	f := newFixture(t)
	f.attach(t, map[string]string{"Skeleton/readme.md": ""})
	wsID := must(f.api.GetWorkspace(f.project))(t).Workspace.ID
	ref := "workspace:" + wsID + ":Skeleton"

	if got := must(f.api.GetFolderTemplateInspection(bg, ref))(t); got.IsTemplate {
		t.Errorf("a plain folder inspected as %+v", got)
	}
	ok(t, f.api.UpdateFolderTemplate(ref, episode))
	if got := must(f.api.GetFolderTemplateInspection(bg, ref))(t); !got.IsTemplate || got.Name != "Episode" {
		t.Errorf("after saving a descriptor: %+v", got)
	}
	if ids := templateIDs(must(f.api.ListProjectFolderTemplates(f.project))(t)); ids[0] != ref {
		t.Errorf("project templates = %v", ids)
	}
	wantCode(t, f.api.UpdateFolderTemplate("workspace:"+wsID+":Missing", episode), core.ErrNotFound)
}
