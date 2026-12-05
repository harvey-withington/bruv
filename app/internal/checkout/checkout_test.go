package checkout

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

var ctx = context.Background()

// bench is a published workspace (a folder standing in for the server
// that holds it) and a device's copies, which clone from the folder.
type bench struct {
	*Copies
	server string // the published folder
	parent string // where this device's copies go
	src    Source
}

func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func newBench(t *testing.T) *bench {
	t.Helper()
	if !workspace.GitAvailable() {
		t.Skip("git is not installed")
	}
	server := tempDir(t)
	put(t, server, "notes.md", "one\n")
	if _, _, err := workspace.Prepare(ctx, server); err != nil {
		t.Fatal(err)
	}
	copies, err := Open(datadir.At(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	copies.remote = func(Source) string { return server }
	copies.device = func() (string, error) { return "LAPTOP", nil }
	return &bench{Copies: copies, server: server, parent: tempDir(t), src: Source{ConnectionID: "c1", RepoID: "r1", WorkspaceID: "w1", Token: "tok"}}
}

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// git runs a git command in dir for a test's setup or its checks.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@localhost", "-c", "commit.gpgsign=false"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes a file in dir and commits it there.
func commit(t *testing.T, dir, name, content string) {
	t.Helper()
	put(t, dir, name, content)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-m", "edit "+name)
}

// settled waits for a clone to end and returns how the copy stands.
func (b *bench) settled(t *testing.T, src Source) WorkspaceCheckout {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for {
		info := b.Get(ctx, src)
		if info.Status != StatusCloning {
			return info
		}
		if time.Now().After(deadline) {
			t.Fatal("the clone never ended")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// cloned is a bench whose device has its copy, and the copy's folder.
func cloned(t *testing.T) (*bench, string) {
	t.Helper()
	b := newBench(t)
	if err := b.Clone(b.src, "Song Alpha", b.parent); err != nil {
		t.Fatal(err)
	}
	info := b.settled(t, b.src)
	if !info.HasCopy || info.Status != StatusIdle {
		t.Fatalf("after cloning: %+v", info)
	}
	return b, info.LocalPath
}

func wantSync(t *testing.T, what string, got WorkspaceSync, err error, want string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if got.Status != want {
		t.Fatalf("%s: %+v, want %s", what, got, want)
	}
}

func TestADeviceWithNoCopySaysSo(t *testing.T) {
	b := newBench(t)
	info := b.Get(ctx, b.src)
	if info.HasCopy || info.Status != StatusIdle || !info.GitAvailable || info.WorkspaceID != "w1" {
		t.Errorf("info = %+v", info)
	}
	if _, err := b.Path(b.src); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("Path: %v", err)
	}
	if _, err := b.Pull(ctx, b.src); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("Pull: %v", err)
	}
}

func TestCloneMakesACopyNamedAfterTheProjectInTheChosenFolder(t *testing.T) {
	b, dir := cloned(t)
	if want := filepath.Join(b.parent, "song-alpha"); dir != want {
		t.Errorf("copy at %s, want %s", dir, want)
	}
	if got := read(t, dir, "notes.md"); got != "one\n" {
		t.Errorf("notes.md = %q", got)
	}
	info := b.Get(ctx, b.src)
	if info.Branch == "" || info.Dirty || info.Ahead != 0 || info.Behind != 0 || info.Diverged {
		t.Errorf("a fresh copy: %+v", info)
	}
	// The token is passed with each command, never kept in the copy.
	if config := read(t, dir, filepath.Join(".git", "config")); strings.Contains(config, "tok") || strings.Contains(config, "extraHeader") {
		t.Errorf("the copy's config keeps the token:\n%s", config)
	}

	if err := b.Clone(b.src, "Song Alpha", b.parent); core.CodeOf(err) != core.ErrConflict {
		t.Errorf("a second copy of the same workspace: %v", err)
	}

	// The folder that was chosen is remembered, and a name that is
	// taken is not reused.
	other := Source{ConnectionID: "c1", RepoID: "r1", WorkspaceID: "w2", Token: "tok"}
	if err := b.Clone(other, "Song Alpha", ""); err != nil {
		t.Fatal(err)
	}
	if got, want := b.settled(t, other).LocalPath, filepath.Join(b.parent, "song-alpha-2"); got != want {
		t.Errorf("second copy at %s, want %s", got, want)
	}
	// The same workspace through another server is another copy.
	if b.Get(ctx, Source{ConnectionID: "c2", RepoID: "r1", WorkspaceID: "w1"}).HasCopy {
		t.Error("a copy made through one server answers for another")
	}
}

func TestACopyGoesUnderTheHomeFolderUntilAFolderIsChosen(t *testing.T) {
	b := newBench(t)
	home := tempDir(t)
	b.store.home = func() (string, error) { return home, nil }
	if err := b.Clone(b.src, "", ""); err != nil {
		t.Fatal(err)
	}
	if got, want := b.settled(t, b.src).LocalPath, filepath.Join(home, "bruv-workspaces", "workspace"); got != want {
		t.Errorf("copy at %s, want %s", got, want)
	}
}

func TestACloneThatFailsLeavesNothingBehindAndCanBeTriedAgain(t *testing.T) {
	b := newBench(t)
	server := b.server
	b.remote = func(Source) string { return filepath.Join(server, "nowhere") }
	if err := b.Clone(b.src, "Song", b.parent); err != nil {
		t.Fatal(err)
	}
	info := b.settled(t, b.src)
	if info.HasCopy || info.Status != StatusError || info.Error == "" {
		t.Fatalf("after a failed clone: %+v", info)
	}
	if strings.Contains(info.Error, "hint:") || strings.Contains(info.Error, "\n") {
		t.Errorf("error is not one sentence: %q", info.Error)
	}
	if entries, _ := os.ReadDir(b.parent); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}

	b.remote = func(Source) string { return server }
	if err := b.Clone(b.src, "Song", b.parent); err != nil {
		t.Fatal(err)
	}
	if info := b.settled(t, b.src); !info.HasCopy || info.Status != StatusIdle || info.Error != "" {
		t.Errorf("after trying again: %+v", info)
	}
}

func TestPullGetsWhatTheServerHasCommitted(t *testing.T) {
	b, dir := cloned(t)
	got, err := b.Pull(ctx, b.src)
	wantSync(t, "nothing new", got, err, SyncUpToDate)

	commit(t, b.server, "notes.md", "one\ntwo\n")
	got, err = b.Pull(ctx, b.src)
	wantSync(t, "one commit behind", got, err, SyncOK)
	if text := read(t, dir, "notes.md"); text != "one\ntwo\n" {
		t.Errorf("notes.md = %q", text)
	}
}

func TestPushCommitsTheCopysEditsAndSendsThem(t *testing.T) {
	b, dir := cloned(t)
	got, err := b.Push(ctx, b.src)
	wantSync(t, "nothing to send", got, err, SyncUpToDate)

	put(t, dir, "new.md", "from the laptop\n")
	if info := b.Get(ctx, b.src); !info.Dirty {
		t.Errorf("an edited copy is not dirty: %+v", info)
	}
	got, err = b.Push(ctx, b.src)
	wantSync(t, "an edit", got, err, SyncOK)
	// The server's folder moves along with the push.
	if text := read(t, b.server, "new.md"); text != "from the laptop\n" {
		t.Errorf("on the server, new.md = %q", text)
	}
	if subject := git(t, b.server, "log", "-1", "--format=%s|%an"); subject != "Changes from LAPTOP|BRUV" {
		t.Errorf("commit = %q", subject)
	}
	if info := b.Get(ctx, b.src); info.Dirty || info.Ahead != 0 {
		t.Errorf("after sending: %+v", info)
	}
}

func TestPushIsRefusedWhileTheServersFolderHasEditsNotCommitted(t *testing.T) {
	b, dir := cloned(t)
	put(t, b.server, "notes.md", "typed straight onto the server\n")
	put(t, dir, "notes.md", "from the laptop\n")
	got, err := b.Push(ctx, b.src)
	wantSync(t, "a dirty server", got, err, SyncServerDirty)
	if text := read(t, b.server, "notes.md"); text != "typed straight onto the server\n" {
		t.Errorf("the server's own edit was overwritten: %q", text)
	}
}

func TestBothSidesChangedIsSaidThenMergedThenSent(t *testing.T) {
	b, dir := cloned(t)
	commit(t, b.server, "server.md", "theirs\n")
	put(t, dir, "laptop.md", "mine\n")

	got, err := b.Push(ctx, b.src)
	wantSync(t, "send", got, err, SyncDiverged)
	got, err = b.Pull(ctx, b.src)
	wantSync(t, "get", got, err, SyncDiverged)
	if info := b.Get(ctx, b.src); !info.Diverged || info.Ahead != 1 || info.Behind != 1 {
		t.Errorf("info = %+v", info)
	}

	got, err = b.Merge(ctx, b.src)
	wantSync(t, "merge", got, err, SyncOK)
	if text := read(t, dir, "server.md"); text != "theirs\n" {
		t.Errorf("server.md = %q", text)
	}
	got, err = b.Push(ctx, b.src)
	wantSync(t, "send after merging", got, err, SyncOK)
	if text := read(t, b.server, "laptop.md"); text != "mine\n" {
		t.Errorf("on the server, laptop.md = %q", text)
	}
}

func TestAMergeThatConflictsIsUndoneAndNamesTheFiles(t *testing.T) {
	b, dir := cloned(t)
	commit(t, b.server, "notes.md", "theirs\n")
	commit(t, dir, "notes.md", "mine\n")

	got, err := b.Merge(ctx, b.src)
	wantSync(t, "merge", got, err, SyncConflict)
	if got.Detail != "notes.md" {
		t.Errorf("detail = %q", got.Detail)
	}
	if text := read(t, dir, "notes.md"); text != "mine\n" {
		t.Errorf("the copy was left changed: %q", text)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "MERGE_HEAD")); err == nil {
		t.Error("the copy was left in the middle of a merge")
	}
}

func TestForgetDropsTheRecordAndLeavesTheFolder(t *testing.T) {
	b, dir := cloned(t)
	if err := b.Forget(b.src); err != nil {
		t.Fatal(err)
	}
	if info := b.Get(ctx, b.src); info.HasCopy {
		t.Errorf("still has a copy: %+v", info)
	}
	if text := read(t, dir, "notes.md"); text != "one\n" {
		t.Errorf("the folder was touched: %q", text)
	}
}

func TestACopyWhoseFolderIsGoneCountsAsNone(t *testing.T) {
	b, dir := cloned(t)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if info := b.Get(ctx, b.src); info.HasCopy {
		t.Errorf("info = %+v", info)
	}
	// And a new one can be made.
	if err := b.Clone(b.src, "Song Alpha", ""); err != nil {
		t.Fatal(err)
	}
	if info := b.settled(t, b.src); !info.HasCopy {
		t.Errorf("after cloning again: %+v", info)
	}
}

func TestRemoteURLIsWhereTheServerServesGit(t *testing.T) {
	got := remoteURL(Source{URL: "http://ripped:9870/", RepoID: "r1", WorkspaceID: "w1"})
	if want := "http://ripped:9870/repos/r1/workspaces/w1/git"; got != want {
		t.Errorf("remoteURL = %s, want %s", got, want)
	}
}

func TestFolderName(t *testing.T) {
	for name, want := range map[string]string{
		"Song Alpha":      "song-alpha",
		"  BRUV 2.0  ":    "bruv-2-0",
		"a/b\\c:d":        "a-b-c-d",
		"Émile's notes!":  "émile-s-notes",
		"":                "workspace",
		"...":             "workspace",
		"already-a-slug_": "already-a-slug",
	} {
		if got := folderName(name); got != want {
			t.Errorf("folderName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestReasonIsTheOneUsefulSentenceOfAGitFailure(t *testing.T) {
	cases := []struct{ name, out, want string }{
		{"a refused push", "To http://ripped:9870/repos/r/workspaces/w/git\n ! [rejected]        main -> main (fetch first)\nerror: failed to push some refs to 'http://ripped'\nhint: Updates were rejected because the remote contains work that you do\nhint: See the 'Note about fast-forwards' in 'git push --help' for details.", "fetch first"},
		{"a dirty server", "remote: error: Working directory has unstaged changes\n ! [remote rejected] main -> main (Working directory has unstaged changes)\nerror: failed to push some refs to 'x'", "Working directory has unstaged changes"},
		{"fatal", "Cloning into 'x'...\nfatal: repository 'http://ripped/' not found", "repository 'http://ripped/' not found"},
		{"an error", "warning: something\r\nerror: Your local changes would be overwritten", "Your local changes would be overwritten"},
		{"anything else", "hint: nothing\nCONFLICT (content): Merge conflict in notes.md", "CONFLICT (content): Merge conflict in notes.md"},
		{"only noise", "hint: only this", "hint: only this"},
	}
	for _, c := range cases {
		if got := reason(c.out); got != c.want {
			t.Errorf("%s: reason = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestScanProgressPassesOnTheCountersAndKeepsTheRest(t *testing.T) {
	var seen []string
	rest := scanProgress(strings.NewReader("Cloning into 'x'...\nReceiving objects:  45% (9/20)\rReceiving objects: 100% (20/20), done.\nfatal: early EOF\n"), func(line string) { seen = append(seen, line) })
	if len(seen) != 2 || seen[0] != "Receiving objects:  45% (9/20)" || seen[1] != "Receiving objects: 100% (20/20), done." {
		t.Errorf("progress = %q", seen)
	}
	if rest != "Cloning into 'x'...\nfatal: early EOF" {
		t.Errorf("rest = %q", rest)
	}
}
