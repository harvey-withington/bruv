package bridge

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/checkout"
	"github.com/harvey-withington/bruv-2.0/app/internal/connections"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/device"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// elsewhere is a desktop shell using another BRUV Server: a real one,
// over HTTP, with one project whose workspace is published.
type elsewhere struct {
	*Shell
	repo, workspace string
	folder          string // the workspace's folder, on the server
	parent          string // where this computer's copies go
	started         []device.Command
}

func newElsewhere(t *testing.T) *elsewhere {
	t.Helper()
	if !workspace.GitAvailable() {
		t.Skip("git is not installed")
	}
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	info, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"})
	if err != nil {
		t.Fatal(err)
	}
	api, err := svc.Repo(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	brand, _ := api.CreateBrand("Brand")
	stream, _ := api.CreateStream(brand.ID, "Stream")
	project, err := api.CreateProject(stream.ID, "Song Alpha")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.md"), []byte("from the server"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws, err := api.CreateWorkspace(context.Background(), project.ID, folder)
	if err != nil {
		t.Fatal(err)
	}
	on := true
	if _, err := api.UpdateWorkspace(project.ID, app.WorkspaceEdit{Published: &on}); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		state, err := api.GetWorkspace(project.ID)
		if err != nil {
			t.Fatal(err)
		}
		if state.Workspace.GitServe == core.GitServeReady {
			break
		}
		if state.Workspace.GitServe == core.GitServeError || time.Now().After(deadline) {
			t.Fatalf("the workspace was not published: %+v", state.Workspace)
		}
	}
	srv := httptest.NewServer(remote.NewHandler(svc, remote.Options{Auth: remote.StaticToken("secret")}))
	t.Cleanup(srv.Close)

	data := datadir.At(t.TempDir())
	servers, err := connections.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	copies, err := checkout.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	e := &elsewhere{repo: info.ID, workspace: ws.ID, folder: folder, parent: t.TempDir()}
	e.Shell = &Shell{local: localServer{URL: "http://127.0.0.1:9870", Token: "own"}, servers: servers, copies: copies, run: func(c device.Command) error {
		e.started = append(e.started, c)
		return nil
	}}
	home, err := e.CreateConnection(connections.ConnectionDraft{Name: "Home", URL: srv.URL, DeviceToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.UpdateActiveConnection(home.ID); err != nil {
		t.Fatal(err)
	}
	return e
}

// settled waits for the clone to end.
func (e *elsewhere) settled(t *testing.T) checkout.WorkspaceCheckout {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(20 * time.Millisecond) {
		info, err := e.GetWorkspaceCheckout(e.repo, e.workspace)
		if err != nil {
			t.Fatal(err)
		}
		if info.Status != checkout.StatusCloning {
			return info
		}
		if time.Now().After(deadline) {
			t.Fatal("the clone never ended")
		}
	}
}

func TestShellClonesAWorkspaceFromAnotherServerAndSendsWorkBack(t *testing.T) {
	e := newElsewhere(t)
	if info, err := e.GetWorkspaceCheckout(e.repo, e.workspace); err != nil || info.HasCopy {
		t.Fatalf("before cloning: %+v, %v", info, err)
	}
	if _, err := e.CreateWorkspaceCheckout(WorkspaceCheckoutDraft{RepoID: e.repo, WorkspaceID: e.workspace, Name: "Song Alpha", Parent: e.parent}); err != nil {
		t.Fatal(err)
	}
	info := e.settled(t)
	if !info.HasCopy || info.Status != checkout.StatusIdle {
		t.Fatalf("after cloning: %+v", info)
	}
	if filepath.Base(info.LocalPath) != "song-alpha" {
		t.Errorf("copy at %s", info.LocalPath)
	}
	if raw, err := os.ReadFile(filepath.Join(info.LocalPath, "a.md")); err != nil || string(raw) != "from the server" {
		t.Errorf("a.md = %q, %v", raw, err)
	}

	if err := os.WriteFile(filepath.Join(info.LocalPath, "b.md"), []byte("from this computer"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := e.ApplyWorkspaceCheckoutPush(e.repo, e.workspace); err != nil || got.Status != checkout.SyncOK {
		t.Fatalf("send: %+v, %v", got, err)
	}
	if raw, err := os.ReadFile(filepath.Join(e.folder, "b.md")); err != nil || string(raw) != "from this computer" {
		t.Errorf("on the server, b.md = %q, %v", raw, err)
	}
	if got, err := e.ApplyWorkspaceCheckoutPull(e.repo, e.workspace); err != nil || got.Status != checkout.SyncUpToDate {
		t.Errorf("get: %+v, %v", got, err)
	}
	if got, err := e.ApplyWorkspaceCheckoutMerge(e.repo, e.workspace); err != nil || got.Status != checkout.SyncOK {
		t.Errorf("merge with nothing to merge: %+v, %v", got, err)
	}

	// The copy's folder and its files open on this computer, from where the copy is.
	if err := e.ApplyWorkspaceCheckoutOpen(e.repo, e.workspace, ""); err != nil {
		t.Fatal(err)
	}
	if err := e.ApplyWorkspaceCheckoutOpen(e.repo, e.workspace, "b.md"); err != nil {
		t.Fatal(err)
	}
	if err := e.ApplyWorkspaceCheckoutReveal(e.repo, e.workspace, "a.md"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(info.LocalPath, "a.md")
	want := []device.Command{device.Open(runtime.GOOS, info.LocalPath), device.Open(runtime.GOOS, filepath.Join(info.LocalPath, "b.md")), device.Reveal(runtime.GOOS, file, info.LocalPath)}
	if !reflect.DeepEqual(e.started, want) {
		t.Errorf("started %+v, want %+v", e.started, want)
	}
	// What the copy doesn't have, and what is outside it, starts nothing.
	if err := e.ApplyWorkspaceCheckoutOpen(e.repo, e.workspace, "only-on-the-server.md"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a file the copy lacks: %v", err)
	}
	if err := e.ApplyWorkspaceCheckoutReveal(e.repo, e.workspace, "../elsewhere.md"); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a path outside the copy: %v", err)
	}
	if len(e.started) != len(want) {
		t.Errorf("a refused path started something: %+v", e.started)
	}

	if err := e.DeleteWorkspaceCheckout(e.repo, e.workspace); err != nil {
		t.Fatal(err)
	}
	if after, _ := e.GetWorkspaceCheckout(e.repo, e.workspace); after.HasCopy {
		t.Errorf("after forgetting: %+v", after)
	}
	if _, err := os.Stat(filepath.Join(info.LocalPath, "b.md")); err != nil {
		t.Errorf("forgetting touched the folder: %v", err)
	}
}

func TestShellSaysWhyACloneWasTurnedAway(t *testing.T) {
	e := newElsewhere(t)
	// The server no longer knows this device's token.
	list, _ := e.ListConnections()
	if _, err := e.CreateConnection(connections.ConnectionDraft{URL: list.Connections[0].URL, DeviceToken: "stale"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.CreateWorkspaceCheckout(WorkspaceCheckoutDraft{RepoID: e.repo, WorkspaceID: e.workspace, Name: "Song", Parent: e.parent}); err != nil {
		t.Fatal(err)
	}
	info := e.settled(t)
	if info.HasCopy || info.Status != checkout.StatusError || info.Error == "" {
		t.Fatalf("info = %+v", info)
	}
	if entries, _ := os.ReadDir(e.parent); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
}

func TestACopyIsOnlyForAWorkspaceOnAnotherServer(t *testing.T) {
	e := newElsewhere(t)
	if _, err := e.UpdateActiveConnection(""); err != nil {
		t.Fatal(err)
	}
	info, err := e.GetWorkspaceCheckout(e.repo, e.workspace)
	if err != nil || info.HasCopy || info.Status != checkout.StatusIdle {
		t.Errorf("with its own server: %+v, %v", info, err)
	}
	if _, err := e.CreateWorkspaceCheckout(WorkspaceCheckoutDraft{RepoID: e.repo, WorkspaceID: e.workspace}); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("clone: %v", err)
	}
	if _, err := e.ApplyWorkspaceCheckoutPush(e.repo, e.workspace); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("send: %v", err)
	}
	if err := e.DeleteWorkspaceCheckout(e.repo, e.workspace); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("forget: %v", err)
	}
}
