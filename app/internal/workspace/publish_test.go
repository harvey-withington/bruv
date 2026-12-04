package workspace

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectAPlainFolderCountsAFirstCommit(t *testing.T) {
	needGit(t)
	root := tree(t, map[string]string{"a.txt": "12345", "build/out.bin": "junk", ".gitignore": "build/\n"})
	rep, err := Inspect(context.Background(), open(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if !rep.GitAvailable || rep.GitVersion == "" || rep.Path != root {
		t.Errorf("report = %+v", rep)
	}
	if rep.IsRepo || rep.HasCommits || rep.EnclosingRepo != "" || !rep.HasGitignore {
		t.Errorf("report = %+v", rep)
	}
	if rep.Files != 2 || rep.Bytes != 5+7 || rep.Truncated {
		t.Errorf("counted %d files, %d bytes; want 2 and 12", rep.Files, rep.Bytes)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); !os.IsNotExist(err) {
		t.Error("inspecting made a repository")
	}
}

func TestPrepareMakesAFolderARepositoryAndCommitsEverything(t *testing.T) {
	needGit(t)
	root := tree(t, map[string]string{"a.txt": "a", "sub/b.txt": "b"})
	branch, created, err := Prepare(context.Background(), root)
	if err != nil || !created || branch == "" {
		t.Fatalf("Prepare = %q, %v, %v", branch, created, err)
	}
	if got := git(t, root, "status", "--porcelain"); got != "" {
		t.Errorf("the tree isn't clean after the first commit: %q", got)
	}
	if got := git(t, root, "log", "--format=%an|%s"); got != "BRUV|Initial commit (published by BRUV)" {
		t.Errorf("log = %q", got)
	}
	if got := git(t, root, "config", "receive.denyCurrentBranch"); got != "updateInstead" {
		t.Errorf("receive.denyCurrentBranch = %q", got)
	}

	// Again changes nothing: no second commit.
	if _, created, err := Prepare(context.Background(), root); err != nil || created {
		t.Errorf("second Prepare: created %v, %v", created, err)
	}
	if got := git(t, root, "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("%s commits after preparing twice", got)
	}

	rep, err := Inspect(context.Background(), open(t, root))
	if err != nil || !rep.IsRepo || !rep.HasCommits || rep.Branch != branch || rep.UncommittedPaths != 0 || rep.Files != 2 {
		t.Errorf("report = %+v, %v", rep, err)
	}
}

func TestPrepareLeavesAnExistingRepositorysHistoryAlone(t *testing.T) {
	needGit(t)
	root := tree(t, map[string]string{"a.txt": "a"})
	git(t, root, "init", "-b", "work")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "Mine")
	write(t, root, map[string]string{"uncommitted.txt": "wip"})

	branch, created, err := Prepare(context.Background(), root)
	if err != nil || created || branch != "work" {
		t.Fatalf("Prepare = %q, %v, %v", branch, created, err)
	}
	if got := git(t, root, "log", "--format=%s"); got != "Mine" {
		t.Errorf("log = %q: history was added to", got)
	}
	rep, err := Inspect(context.Background(), open(t, root))
	if err != nil || rep.UncommittedPaths != 1 {
		t.Errorf("report = %+v, %v", rep, err)
	}
}

// A folder that is only part of a larger repository can't be served on
// its own, and configuring or committing would touch the larger one.
func TestAFolderInsideALargerRepositoryIsNotPublished(t *testing.T) {
	needGit(t)
	outer := tree(t, map[string]string{"top.txt": "x", "part/inner.txt": "y"})
	git(t, outer, "init", "-b", "main")
	git(t, outer, "add", "-A")
	git(t, outer, "commit", "-m", "Outer")
	part := filepath.Join(outer, "part")

	rep, err := Inspect(context.Background(), open(t, part))
	if err != nil || rep.IsRepo || rep.EnclosingRepo == "" {
		t.Errorf("report = %+v, %v", rep, err)
	}
	if _, _, err := Prepare(context.Background(), part); err == nil || !strings.Contains(err.Error(), "part of the git repository") {
		t.Errorf("Prepare err = %v", err)
	}
	if out, err := exec.Command("git", "-C", outer, "config", "receive.denyCurrentBranch").Output(); err == nil {
		t.Errorf("the larger repository was configured: %q", out)
	}
}

func TestCommitTakesOnlyThePathsNamed(t *testing.T) {
	needGit(t)
	root := tree(t, map[string]string{"a.txt": "a", "mine.txt": "v1", ".gitignore": "ignored/\n"})
	if _, _, err := Prepare(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	write(t, root, map[string]string{"a.txt": "edited", "mine.txt": "the user's own work", "new/b.txt": "b", "ignored/c.txt": "c"})

	if err := Commit(context.Background(), root, []string{"a.txt", "new/b.txt", "ignored/c.txt", "."}, "Update a.txt (BRUV)"); err != nil {
		t.Fatal(err)
	}
	if got := git(t, root, "log", "-1", "--format=%an|%s"); got != "BRUV|Update a.txt (BRUV)" {
		t.Errorf("last commit = %q", got)
	}
	if got := git(t, root, "show", "--name-only", "--format=", "HEAD"); got != "a.txt\nnew/b.txt" {
		t.Errorf("committed %q", got)
	}
	if got := git(t, root, "status", "--porcelain"); got != "M mine.txt" {
		t.Errorf("status = %q: the user's own edit should be all that is left", got)
	}

	// Nothing changed: no commit, no error.
	before := git(t, root, "rev-parse", "HEAD")
	if err := Commit(context.Background(), root, []string{"a.txt"}, "Again"); err != nil {
		t.Errorf("committing nothing: %v", err)
	}
	if git(t, root, "rev-parse", "HEAD") != before {
		t.Error("an empty commit was made")
	}
}

func TestPackCommandServesOnlyTheTwoServices(t *testing.T) {
	for _, service := range []string{"git-upload-archive", "upload-pack", "", "git-upload-pack; rm -rf /"} {
		if _, err := PackCommand(context.Background(), t.TempDir(), service, "", false); err == nil {
			t.Errorf("service %q was accepted", service)
		}
	}
	cmd, err := PackCommand(context.Background(), "the-dir", "git-upload-pack", "version=2", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cmd.Args[1:], " "); got != "-c safe.directory=* upload-pack --stateless-rpc --advertise-refs the-dir" {
		t.Errorf("args = %q", got)
	}
	if !hasEnv(cmd, "GIT_PROTOCOL=version=2") {
		t.Error("the protocol version wasn't passed on")
	}
	cmd, _ = PackCommand(context.Background(), "the-dir", "git-receive-pack", "version=2\nGIT_DIR=/elsewhere", false)
	if len(cmd.Env) != 0 {
		t.Errorf("a malformed protocol header reached the environment: %v", cmd.Env)
	}
}

func hasEnv(cmd *exec.Cmd, want string) bool {
	for _, kv := range cmd.Env {
		if kv == want {
			return true
		}
	}
	return false
}
