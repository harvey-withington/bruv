package app

import (
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

func newService(t *testing.T) (*Service, datadir.Dir) {
	t.Helper()
	data := datadir.At(t.TempDir())
	svc, err := New(Options{Desktop: true, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	return svc, data
}

func wantCode(t *testing.T, err error, code core.ErrorCode) {
	t.Helper()
	if err == nil || core.CodeOf(err) != code {
		t.Fatalf("error = %v, want one of kind %s", err, code)
	}
}

func ptr[T any](v T) *T { return &v }

func TestGetBuildInfo(t *testing.T) {
	svc, _ := newService(t)
	got := svc.Server().GetBuildInfo()
	if got.Version != Version || !got.Desktop {
		t.Errorf("GetBuildInfo = %+v", got)
	}
}

func TestCreateRepoMakesANewVaultAndRemembersIt(t *testing.T) {
	svc, data := newService(t)
	root := filepath.Join(t.TempDir(), "notes")

	info, err := svc.Server().CreateRepo(RepoDraft{Path: root, Name: "Notes"})
	if err != nil {
		t.Fatal(err)
	}
	if info.ID == "" || info.Name != "Notes" || info.Path != root {
		t.Fatalf("info = %+v", info)
	}
	if _, err := svc.Repo(info.ID); err != nil {
		t.Fatalf("the new vault should open: %v", err)
	}

	// A second service on the same data folder knows the vault.
	svc.Close()
	again, err := New(Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if repos := again.Server().ListRepos(); len(repos) != 1 || repos[0] != info {
		t.Fatalf("after a restart: %+v", repos)
	}
}

func TestCreateRepoAdoptsAnExistingVault(t *testing.T) {
	first, _ := newService(t)
	root := filepath.Join(t.TempDir(), "shared")
	made, err := first.Server().CreateRepo(RepoDraft{Path: root, Name: "Shared"})
	if err != nil {
		t.Fatal(err)
	}

	second, _ := newService(t)
	adopted, err := second.Server().CreateRepo(RepoDraft{Path: root, Name: "ignored"})
	if err != nil {
		t.Fatal(err)
	}
	if adopted.ID != made.ID || adopted.Name != "Shared" {
		t.Fatalf("adopted = %+v, want the vault's own id and name", adopted)
	}
	_, err = second.Server().CreateRepo(RepoDraft{Path: root})
	wantCode(t, err, core.ErrConflict)
}

func TestCreateRepoRefusesWhatItCannotUse(t *testing.T) {
	svc, _ := newService(t)
	_, err := svc.Server().CreateRepo(RepoDraft{Name: "No folder"})
	wantCode(t, err, core.ErrInvalid)
	_, err = svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "x")})
	wantCode(t, err, core.ErrInvalid)
	if repos := svc.Server().ListRepos(); len(repos) != 0 {
		t.Fatalf("nothing should be listed, got %+v", repos)
	}
}

func TestAVaultOpensInOneServiceAtATime(t *testing.T) {
	first, _ := newService(t)
	root := filepath.Join(t.TempDir(), "v")
	info, err := first.Server().CreateRepo(RepoDraft{Path: root, Name: "V"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Repo(info.ID); err != nil {
		t.Fatal(err)
	}

	second, _ := newService(t)
	if _, err := second.Server().CreateRepo(RepoDraft{Path: root}); err != nil {
		t.Fatal(err)
	}
	_, err = second.Repo(info.ID)
	wantCode(t, err, core.ErrUnavailable)

	first.Close()
	if _, err := second.Repo(info.ID); err != nil {
		t.Fatalf("once the first lets go the second should open it: %v", err)
	}
}

func TestUpdateRepoRenamesAndTurnsOff(t *testing.T) {
	svc, _ := newService(t)
	info, err := svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "v"), Name: "Old"})
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("New")})
	if err != nil || renamed.Name != "New" {
		t.Fatalf("renamed = %+v, %v", renamed, err)
	}
	_, err = svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("  ")})
	wantCode(t, err, core.ErrInvalid)

	if _, err := svc.Server().UpdateRepo(info.ID, RepoEdit{Disabled: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Repo(info.ID)
	wantCode(t, err, core.ErrUnavailable)
	if got := svc.Server().ListRepos()[0]; got.Name != "New" || !got.Disabled {
		t.Fatalf("listed as %+v", got)
	}
	_, err = svc.Server().UpdateRepo("nope", RepoEdit{})
	wantCode(t, err, core.ErrNotFound)
}

func TestDeleteRepoForgetsButKeepsTheFolder(t *testing.T) {
	svc, _ := newService(t)
	root := filepath.Join(t.TempDir(), "v")
	info, err := svc.Server().CreateRepo(RepoDraft{Path: root, Name: "V"})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Server().DeleteRepo(info.ID); err != nil {
		t.Fatal(err)
	}
	if len(svc.Server().ListRepos()) != 0 {
		t.Fatal("still listed")
	}
	_, err = svc.Repo(info.ID)
	wantCode(t, err, core.ErrNotFound)
	if _, err := svc.Server().CreateRepo(RepoDraft{Path: root}); err != nil {
		t.Fatalf("the folder should still hold the vault: %v", err)
	}
	wantCode(t, svc.Server().DeleteRepo("nope"), core.ErrNotFound)
}

func TestReorderRepos(t *testing.T) {
	svc, _ := newService(t)
	var ids []string
	for _, name := range []string{"a", "b", "c"} {
		info, err := svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), name), Name: name})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, info.ID)
	}
	if err := svc.Server().ReorderRepos([]string{ids[2], ids[0], ids[1]}); err != nil {
		t.Fatal(err)
	}
	if got := svc.Server().ListRepos(); got[0].Name != "c" || got[1].Name != "a" || got[2].Name != "b" {
		t.Fatalf("order = %+v", got)
	}
	wantCode(t, svc.Server().ReorderRepos([]string{ids[0], ids[0], ids[1]}), core.ErrInvalid)
	wantCode(t, svc.Server().ReorderRepos(ids[:2]), core.ErrInvalid)
}
