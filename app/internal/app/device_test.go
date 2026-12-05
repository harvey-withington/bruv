package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestWorkspacePathIsWhereAFileIsOnThisMachine(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, map[string]string{"docs/plan.md": "# Plan"})

	got := must(f.svc.WorkspacePath(f.repoID, f.project, "docs/plan.md"))(t)
	if got != filepath.Join(root, "docs", "plan.md") {
		t.Errorf("file = %q", got)
	}
	if got := must(f.svc.WorkspacePath(f.repoID, f.project, ""))(t); got != root {
		t.Errorf("the workspace's folder = %q, want %q", got, root)
	}
}

func TestWorkspacePathRefusals(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.WorkspacePath(f.repoID, f.project, "")
	wantCode(t, err, core.ErrNotFound) // no workspace yet

	root := f.attach(t, map[string]string{"a.md": "a"})
	_, err = f.svc.WorkspacePath(f.repoID, f.project, "../outside.md")
	if err == nil {
		t.Error("a path that leaves the workspace was answered")
	}
	_, err = f.svc.WorkspacePath(f.repoID, f.project, "gone.md")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.svc.WorkspacePath("no-such-vault", f.project, "a.md")
	wantCode(t, err, core.ErrNotFound)

	ok(t, os.RemoveAll(root))
	_, err = f.svc.WorkspacePath(f.repoID, f.project, "")
	if err == nil {
		t.Error("a workspace whose folder is gone was answered")
	}
}

func TestWorkspaceLaunchReadsTheCommandFromTheVault(t *testing.T) {
	f := newFixture(t)
	root := f.attach(t, nil)
	gotRoot, command, err := f.svc.WorkspaceLaunch(f.repoID, f.project)
	if err != nil || gotRoot != root || command != "" {
		t.Errorf("before one is set: %q, %q, %v", gotRoot, command, err)
	}
	must(f.api.UpdateWorkspace(f.project, WorkspaceEdit{LaunchCommand: ptr("code .")}))(t)
	gotRoot, command, err = f.svc.WorkspaceLaunch(f.repoID, f.project)
	if err != nil || gotRoot != root || command != "code ." {
		t.Errorf("got %q, %q, %v", gotRoot, command, err)
	}
}
