package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// bg is the context of a call nobody will cancel.
var bg = context.Background()

// folder makes a folder of files outside the vault and returns its
// path. A name ending in "/" is a folder.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	ok(t, err)
	writeFiles(t, root, files)
	return root
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if strings.HasSuffix(rel, "/") {
			ok(t, os.MkdirAll(abs, 0o755))
			continue
		}
		ok(t, os.MkdirAll(filepath.Dir(abs), 0o755))
		ok(t, os.WriteFile(abs, []byte(content), 0o644))
	}
}

func fileText(t *testing.T, path ...string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(path...))
	ok(t, err)
	return string(raw)
}

// attach connects a new folder of files to the fixture's project,
// forgets the events that made, and returns the folder.
func (f *fixture) attach(t *testing.T, files map[string]string) string {
	t.Helper()
	root := folder(t, files)
	must(f.api.CreateWorkspace(bg, f.project, root))(t)
	f.topics()
	return root
}

// wantWorkspaceChanged checks the feed told of the project's workspace,
// and of nothing else.
func (f *fixture) wantWorkspaceChanged(t *testing.T) {
	t.Helper()
	got := f.drain()
	if len(got) == 0 {
		t.Fatal("nothing was published")
	}
	for _, ev := range got {
		if changed, isIt := ev.Payload.(WorkspaceChanged); ev.Topic != TopicWorkspaceChanged || !isIt || changed.ProjectID != f.project {
			t.Errorf("published %s %+v, want %s for the project", ev.Topic, ev.Payload, TopicWorkspaceChanged)
		}
	}
}

func TestAProjectStartsWithNoWorkspace(t *testing.T) {
	f := newFixture(t)
	state := must(f.api.GetWorkspace(f.project))(t)
	if state.Attached || state.Workspace != nil || state.Index != nil {
		t.Errorf("state = %+v", state)
	}
	_, err := f.api.GetWorkspace("no-such-project")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.GetWorkspaceIndex(f.project)
	wantCode(t, err, core.ErrNotFound)
	wantCode(t, f.api.DeleteWorkspace(f.project), core.ErrNotFound)
}

func TestCreateWorkspaceConnectsAFolderAndIndexesIt(t *testing.T) {
	f := newFixture(t)
	root := folder(t, map[string]string{"README.md": "# T\n\nAbout this.", "notes/a.md": "a", ".obsidian/app.json": "{}"})
	f.topics()

	ws := must(f.api.CreateWorkspace(bg, f.project, root))(t)
	if ws.ID == "" || ws.ProjectID != f.project || ws.Origin.Kind != core.OriginLocal || ws.Origin.URL != root || ws.Adapter != workspace.AdapterObsidian {
		t.Errorf("workspace = %+v", ws)
	}
	f.wantWorkspaceChanged(t)

	state := must(f.api.GetWorkspace(f.project))(t)
	if !state.Attached || state.Workspace.ID != ws.ID || state.Index == nil {
		t.Fatalf("state = %+v", state)
	}
	if state.Index.Adapter != workspace.AdapterObsidian || state.Index.Entries != 3 || !strings.HasPrefix(state.Index.Summary, "Obsidian vault with 2 notes") {
		t.Errorf("overview = %+v", state.Index)
	}
	wantNoNullLists(t, "GetWorkspace", state)

	idx := must(f.api.GetWorkspaceIndex(f.project))(t)
	if idx.WorkspaceID != ws.ID || len(idx.Tree) != 3 || idx.GeneratedAt.IsZero() {
		t.Errorf("index = %+v", idx)
	}

	location := must(f.api.GetWorkspaceLocation(ws.ID))(t)
	if location.ProjectID != f.project || location.Workspace.ID != ws.ID {
		t.Errorf("location = %+v", location)
	}
	_, err := f.api.GetWorkspaceLocation("nope")
	wantCode(t, err, core.ErrNotFound)
}

func TestCreateWorkspaceRefusals(t *testing.T) {
	f := newFixture(t)
	root := folder(t, map[string]string{"a.txt": ""})

	_, err := f.api.CreateWorkspace(bg, f.project, "relative/path")
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateWorkspace(bg, f.project, filepath.Join(root, "missing"))
	wantCode(t, err, core.ErrNotFound)
	if host, _ := os.Hostname(); err == nil || !strings.Contains(err.Error(), host) {
		t.Errorf("a missing folder should name the machine looked on: %v", err)
	}
	_, err = f.api.CreateWorkspace(bg, f.project, filepath.Join(root, "a.txt"))
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateWorkspace(bg, "no-such-project", root)
	wantCode(t, err, core.ErrNotFound)

	must(f.api.CreateWorkspace(bg, f.project, root))(t)
	_, err = f.api.CreateWorkspace(bg, f.project, root)
	wantCode(t, err, core.ErrConflict)
}

func TestDeleteWorkspaceLeavesTheFolderAlone(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"keep.txt": "mine"})
	ok(t, f.api.DeleteWorkspace(f.project))
	f.wantWorkspaceChanged(t)
	if state := must(f.api.GetWorkspace(f.project))(t); state.Attached {
		t.Errorf("still attached: %+v", state)
	}
	if got := fileText(t, root, "keep.txt"); got != "mine" {
		t.Errorf("the folder was touched: %q", got)
	}
	// And it can be connected again.
	must(f.api.CreateWorkspace(bg, f.project, root))(t)
}

func TestUpdateWorkspaceChangesOnlyWhatIsSent(t *testing.T) {
	f := newFixture(t)
	f.attach(t, nil)
	ws := must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{LaunchCommand: ptr("code .")}))(t)
	if ws.LaunchCommand != "code ." || ws.CommitOnSave {
		t.Errorf("workspace = %+v", ws)
	}
	f.wantWorkspaceChanged(t)
	ws = must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{CommitOnSave: ptr(true)}))(t)
	if ws.LaunchCommand != "code ." || !ws.CommitOnSave {
		t.Errorf("workspace = %+v", ws)
	}
	if got := must(f.api.GetWorkspace(f.project))(t).Workspace; got.LaunchCommand != "code ." || !got.CommitOnSave {
		t.Errorf("saved = %+v", got)
	}
	ok(t, f.api.DeleteWorkspace(f.project))
	_, err := f.api.UpdateWorkspace(f.project, WorkspaceEdit{LaunchCommand: ptr("x")})
	wantCode(t, err, core.ErrNotFound)
}

func TestUpdateWorkspaceIndexSeesWhatChangedOnDisk(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"a.txt": ""})
	writeFiles(t, root, map[string]string{"b.txt": "", "sub/c.txt": ""})
	if got := must(f.api.GetWorkspaceIndex(f.project))(t); len(got.Tree) != 1 {
		t.Errorf("the stored index changed by itself: %+v", got.Tree)
	}
	idx := must(f.api.UpdateWorkspaceIndex(bg, f.project))(t)
	if len(idx.Tree) != 4 {
		t.Errorf("tree = %+v", idx.Tree)
	}
	f.wantWorkspaceChanged(t)
	if got := must(f.api.GetWorkspace(f.project))(t).Index.Entries; got != 4 {
		t.Errorf("overview counts %d entries", got)
	}

	// The folder gone: the workspace is still there, and says so.
	ok(t, os.RemoveAll(root))
	_, err := f.api.UpdateWorkspaceIndex(bg, f.project)
	wantCode(t, err, core.ErrUnavailable)
	if !must(f.api.GetWorkspace(f.project))(t).Attached {
		t.Error("a workspace whose folder is gone must still be listed")
	}
}

func TestWorkspaceFilesAreListedReadAndSaved(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"notes/a.md": "one", "notes/deep/b.md": "", "image.bin": "\xff\xfe", ".git/HEAD": ""})

	top := must(f.api.ListWorkspaceDir(bg, f.project, ""))(t)
	if len(top) != 2 || top[0].Path != "image.bin" || top[1].Path != "notes" || !top[1].IsDir {
		t.Errorf("root = %+v", top)
	}
	if level := must(f.api.ListWorkspaceDir(bg, f.project, "notes"))(t); len(level) != 2 || level[0].Path != "notes/a.md" || level[0].Size != 3 {
		t.Errorf("notes = %+v", level)
	}
	if empty := must(f.api.ListWorkspaceDir(bg, f.project, "notes/deep"))(t); empty == nil || len(empty) != 1 {
		t.Errorf("notes/deep = %+v", empty)
	}

	file := must(f.api.GetWorkspaceFile(f.project, "notes/a.md"))(t)
	if file.Content != "one" || file.Stamp.Hash == "" {
		t.Errorf("file = %+v", file)
	}
	if stamp := must(f.api.GetWorkspaceFileStamp(f.project, "notes/a.md"))(t); stamp.Hash != file.Stamp.Hash {
		t.Errorf("stamp = %+v, want the hash the file was opened with", stamp)
	}
	f.topics()

	saved := must(f.api.UpdateWorkspaceFile(bg, f.project, "notes/a.md", "two", file.Stamp.Hash))(t)
	if saved.Diverged || fileText(t, root, "notes", "a.md") != "two" {
		t.Errorf("save = %+v", saved)
	}
	f.wantWorkspaceChanged(t)

	// Changed by another program since: nothing is written, nobody told.
	writeFiles(t, root, map[string]string{"notes/a.md": "theirs"})
	refused := must(f.api.UpdateWorkspaceFile(bg, f.project, "notes/a.md", "mine", saved.Stamp.Hash))(t)
	if !refused.Diverged || fileText(t, root, "notes", "a.md") != "theirs" {
		t.Errorf("save over an outside edit = %+v", refused)
	}
	if got := f.topics(); len(got) != 0 {
		t.Errorf("a refused save published %v", got)
	}

	if got := must(f.api.CreateWorkspaceFile(bg, f.project, `drafts\new.md`))(t); got != "drafts/new.md" {
		t.Errorf("created %q", got)
	}
	if got := must(f.api.CreateWorkspaceDir(f.project, "assets/img/"))(t); got != "assets/img" {
		t.Errorf("created %q", got)
	}
	f.wantWorkspaceChanged(t)
}

func TestWorkspaceFileRefusalsHaveKindsAClientCanActOn(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"a.md": "x", "image.bin": "\xff\xfe", "dir/": ""})
	outside := folder(t, map[string]string{"secret.txt": "s"})

	for path, code := range map[string]core.ErrorCode{
		"missing.md": core.ErrNotFound,
		"image.bin":  core.ErrInvalid,
		"dir":        core.ErrInvalid,
		"../" + filepath.Base(outside) + "/secret.txt": core.ErrInvalid,
		filepath.Join(outside, "secret.txt"):           core.ErrInvalid,
		"/etc/passwd":                                  core.ErrInvalid,
	} {
		_, err := f.api.GetWorkspaceFile(f.project, path)
		wantCode(t, err, code)
		if err != nil && strings.Contains(err.Error(), root) {
			t.Errorf("GetWorkspaceFile(%q) tells the client where the folder is on disk: %v", path, err)
		}
		_, err = f.api.GetWorkspaceFileStamp(f.project, path)
		wantCode(t, err, code)
	}
	for _, path := range []string{"../escape.md", filepath.Join(outside, "new.md"), `..\escape.md`} {
		_, err := f.api.UpdateWorkspaceFile(bg, f.project, path, "x", "")
		wantCode(t, err, core.ErrInvalid)
		_, err = f.api.CreateWorkspaceFile(bg, f.project, path)
		wantCode(t, err, core.ErrInvalid)
		_, err = f.api.CreateWorkspaceDir(f.project, path)
		wantCode(t, err, core.ErrInvalid)
		_, err = f.api.ListWorkspaceDir(bg, f.project, path)
		wantCode(t, err, core.ErrInvalid)
	}
	if items, _ := os.ReadDir(outside); len(items) != 1 {
		t.Errorf("something was written outside the workspace: %v", items)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape.md")); !os.IsNotExist(err) {
		t.Error("a file was written beside the workspace")
	}

	_, err := f.api.CreateWorkspaceFile(bg, f.project, "a.md")
	wantCode(t, err, core.ErrConflict)
	_, err = f.api.CreateWorkspaceDir(f.project, "dir")
	wantCode(t, err, core.ErrConflict)
	_, err = f.api.UpdateWorkspaceFile(bg, f.project, "nowhere/x.md", "x", "")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.ListWorkspaceDir(bg, f.project, "nowhere")
	wantCode(t, err, core.ErrNotFound)

	// With no workspace, every one of them is a plain not-found.
	ok(t, f.api.DeleteWorkspace(f.project))
	_, err = f.api.GetWorkspaceFile(f.project, "a.md")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.ListWorkspaceDir(bg, f.project, "")
	wantCode(t, err, core.ErrNotFound)
}

// ---- publishing ------------------------------------------------------------

func needGit(t *testing.T) {
	t.Helper()
	if !workspace.GitAvailable() {
		t.Skip("git is not installed")
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// awaitPublished waits for publishing to end and returns the record.
func (f *fixture) awaitPublished(t *testing.T) *core.Workspace {
	t.Helper()
	var ws *core.Workspace
	f.await(t, "the end of publishing", func(ev events.Event) bool {
		if ev.Topic != TopicWorkspaceChanged {
			return false
		}
		ws = must(f.api.GetWorkspace(f.project))(t).Workspace
		return ws.GitServe != core.GitServeInitializing
	})
	return ws
}

func TestPublishingMakesTheFolderARepositoryAndCommitsWhatBRUVWrites(t *testing.T) {
	needGit(t)
	f := newFixture(t)
	root := f.attach(t, map[string]string{"a.md": "one"})

	report := must(f.api.GetWorkspacePublishReport(bg, f.project))(t)
	if !report.GitAvailable || report.IsRepo || report.Files != 1 || report.State != core.GitServeOff || report.Path != root {
		t.Errorf("report before = %+v", report)
	}
	_, err := f.svc.WorkspaceGitDir(f.repoID, must(f.api.GetWorkspace(f.project))(t).Workspace.ID)
	wantCode(t, err, core.ErrNotFound)

	started := must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{Published: ptr(true)}))(t)
	if started.GitServe != core.GitServeInitializing {
		t.Errorf("git_serve = %q straight after asking", started.GitServe)
	}
	ws := f.awaitPublished(t)
	if ws.GitServe != core.GitServeReady || ws.GitServeError != "" || ws.DefaultBranch == "" || !ws.CommitOnSave {
		t.Fatalf("published = %+v", ws)
	}
	if dir := must(f.svc.WorkspaceGitDir(f.repoID, ws.ID))(t); dir != root {
		t.Errorf("served from %q, want %q", dir, root)
	}
	if report := must(f.api.GetWorkspacePublishReport(bg, f.project))(t); !report.IsRepo || !report.HasCommits || report.State != core.GitServeReady {
		t.Errorf("report after = %+v", report)
	}

	// What BRUV writes is committed, so the folder stays clean.
	must(f.api.UpdateWorkspaceFile(bg, f.project, "a.md", "two", ""))(t)
	must(f.api.CreateWorkspaceFile(bg, f.project, "new/b.md"))(t)
	if got := gitIn(t, root, "log", "--format=%s"); got != "Create new/b.md (BRUV)\nUpdate a.md (BRUV)\nInitial commit (published by BRUV)" {
		t.Errorf("log =\n%s", got)
	}
	if got := gitIn(t, root, "status", "--porcelain"); got != "" {
		t.Errorf("status = %q, want a clean folder", got)
	}

	// Unpublished, it is off the network; the repository stays.
	off := must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{Published: ptr(false)}))(t)
	if off.GitServe != core.GitServeOff || !off.CommitOnSave {
		t.Errorf("unpublished = %+v", off)
	}
	_, err = f.svc.WorkspaceGitDir(f.repoID, ws.ID)
	wantCode(t, err, core.ErrNotFound)
	if got := gitIn(t, root, "rev-list", "--count", "HEAD"); got != "3" {
		t.Errorf("history after unpublishing: %s commits", got)
	}
	must(f.api.UpdateWorkspaceFile(bg, f.project, "a.md", "three", ""))(t)
	if got := gitIn(t, root, "rev-list", "--count", "HEAD"); got != "3" {
		t.Error("a save to an unpublished workspace was committed")
	}
}

func TestPublishingAFolderThatCannotBeSaysWhy(t *testing.T) {
	needGit(t)
	f := newFixture(t)
	outer := folder(t, map[string]string{"part/a.md": "x"})
	gitIn(t, outer, "init", "-b", "main")
	must(f.api.CreateWorkspace(bg, f.project, filepath.Join(outer, "part")))(t)
	f.topics()

	must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{Published: ptr(true)}))(t)
	ws := f.awaitPublished(t)
	if ws.GitServe != core.GitServeError || !strings.Contains(ws.GitServeError, "part of the git repository") {
		t.Errorf("workspace = %+v", ws)
	}
	_, err := f.svc.WorkspaceGitDir(f.repoID, ws.ID)
	wantCode(t, err, core.ErrNotFound)
}
