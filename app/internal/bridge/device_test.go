package bridge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/device"
	"github.com/harvey-withington/bruv-2.0/app/internal/update"
)

// deviceShell is a shell over a real service with one project, whose
// workspace is a folder holding docs/plan.md. What the shell would start
// is collected instead of started.
type deviceShell struct {
	*Shell
	repo, project, root string
	started             []device.Command
	api                 *app.RepoAPI
}

func newDeviceShell(t *testing.T) *deviceShell {
	t.Helper()
	data := datadir.At(t.TempDir())
	svc, err := app.New(app.Options{Desktop: true, Data: data})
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
	brand, err := api.CreateBrand("Good Egg")
	if err != nil {
		t.Fatal(err)
	}
	stream, err := api.CreateStream(brand.ID, "Apps")
	if err != nil {
		t.Fatal(err)
	}
	project, err := api.CreateProject(stream.ID, "BRUV")
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "plan.md"), []byte("# Plan"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := api.CreateWorkspace(context.Background(), project.ID, root); err != nil {
		t.Fatal(err)
	}
	d := &deviceShell{repo: info.ID, project: project.ID, root: root, api: api}
	d.Shell = &Shell{svc: svc, data: data, run: func(c device.Command) error {
		d.started = append(d.started, c)
		return nil
	}}
	return d
}

func (d *deviceShell) wantStarted(t *testing.T, want device.Command) {
	t.Helper()
	if len(d.started) != 1 || !reflect.DeepEqual(d.started[0], want) {
		t.Errorf("started %+v, want %+v", d.started, want)
	}
	d.started = nil
}

func TestShellOpensAndRevealsWorkspaceFiles(t *testing.T) {
	d := newDeviceShell(t)
	file := filepath.Join(d.root, "docs", "plan.md")

	if err := d.ApplyWorkspaceOpen(d.repo, d.project, "docs/plan.md"); err != nil {
		t.Fatal(err)
	}
	d.wantStarted(t, device.Open(runtime.GOOS, file))

	if err := d.ApplyWorkspaceOpen(d.repo, d.project, ""); err != nil {
		t.Fatal(err)
	}
	d.wantStarted(t, device.Open(runtime.GOOS, d.root))

	if err := d.ApplyWorkspaceReveal(d.repo, d.project, "docs/plan.md"); err != nil {
		t.Fatal(err)
	}
	d.wantStarted(t, device.Reveal(runtime.GOOS, file, filepath.Dir(file)))
}

func TestShellStartsNothingForAFileThatIsNotThere(t *testing.T) {
	d := newDeviceShell(t)
	if err := d.ApplyWorkspaceOpen(d.repo, d.project, "gone.md"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("open: %v", err)
	}
	if err := d.ApplyWorkspaceReveal(d.repo, d.project, "../outside"); err == nil {
		t.Error("revealed a path outside the workspace")
	}
	if len(d.started) != 0 {
		t.Errorf("started %+v", d.started)
	}
}

func TestShellLaunchesTheCommandInTheWorkspacesSettings(t *testing.T) {
	d := newDeviceShell(t)
	if err := d.ApplyWorkspaceLaunch(d.repo, d.project); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("with no command: %v", err)
	}
	if len(d.started) != 0 {
		t.Fatalf("started %+v", d.started)
	}
	command := "code ."
	if _, err := d.api.UpdateWorkspace(d.project, app.WorkspaceEdit{LaunchCommand: &command}); err != nil {
		t.Fatal(err)
	}
	if err := d.ApplyWorkspaceLaunch(d.repo, d.project); err != nil {
		t.Fatal(err)
	}
	want, _ := device.Launch(runtime.GOOS, d.root, command)
	d.wantStarted(t, want)
}

func TestShellOpensTheDataFolder(t *testing.T) {
	d := newDeviceShell(t)
	if err := d.ApplyDataFolderOpen(); err != nil {
		t.Fatal(err)
	}
	d.wantStarted(t, device.Open(runtime.GOOS, d.data.Root()))
}

func TestShellSaysWhenThisComputerCouldNotStartAProgram(t *testing.T) {
	d := newDeviceShell(t)
	d.run = func(device.Command) error {
		return core.Errorf(core.ErrUnavailable, "nope")
	}
	if err := d.ApplyDataFolderOpen(); core.CodeOf(err) != core.ErrUnavailable {
		t.Errorf("err = %v", err)
	}
}

type fakePicker struct {
	folders []string
	err     error
}

func (p *fakePicker) folder(title string) (string, error) {
	p.folders = append(p.folders, title)
	return "/picked", p.err
}

func TestShellAsksForAFolderOnceTheWindowIsUp(t *testing.T) {
	shell := &Shell{}
	if _, err := shell.GetFolderChoice("Vault folder"); core.CodeOf(err) != core.ErrUnavailable {
		t.Errorf("before the window: %v", err)
	}

	pick := &fakePicker{}
	shell.pick = pick
	if got, err := shell.GetFolderChoice("Vault folder"); err != nil || got != "/picked" {
		t.Errorf("folder = %q, %v", got, err)
	}
	if !reflect.DeepEqual(pick.folders, []string{"Vault folder"}) {
		t.Errorf("asked for %v", pick.folders)
	}

	pick.err = errors.New("no dialog")
	if _, err := shell.GetFolderChoice("x"); err == nil {
		t.Error("a dialog that failed was answered")
	}
}

func TestShellChecksForUpdatesAgainstTheRunningVersion(t *testing.T) {
	var asked string
	shell := &Shell{check: func(version string) update.UpdateCheck {
		asked = version
		return update.UpdateCheck{Status: "update_available", CurrentVersion: version, LatestVersion: "9.9.9"}
	}}
	got := shell.GetUpdateCheck()
	if asked != app.Version || got.Status != "update_available" || got.LatestVersion != "9.9.9" {
		t.Errorf("asked %q, got %+v", asked, got)
	}
}
