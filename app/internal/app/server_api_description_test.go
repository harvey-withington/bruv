package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// manifestOnDisk reads a vault's manifest.json as loose JSON, to see
// exactly which keys are written.
func manifestOnDisk(t *testing.T, root string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

func TestCreateRepoDescribesANewVault(t *testing.T) {
	svc, data := newService(t)
	root := filepath.Join(t.TempDir(), "notes")

	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "Notes", Description: "  Everything about the garden.\n"}))(t)
	if info.Description != "Everything about the garden." {
		t.Fatalf("description = %q", info.Description)
	}
	if got := manifestOnDisk(t, root)["description"]; got != "Everything about the garden." {
		t.Fatalf("the manifest holds %v", got)
	}

	// The list remembers it across a restart.
	svc.Close()
	again, err := New(Options{Data: data})
	ok(t, err)
	defer again.Close()
	if got := again.Server().ListRepos()[0]; got.Description != info.Description {
		t.Fatalf("listed as %+v", got)
	}
}

func TestANewVaultWithoutADescriptionWritesNone(t *testing.T) {
	svc, _ := newService(t)
	root := filepath.Join(t.TempDir(), "plain")
	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "Plain"}))(t)
	if info.Description != "" {
		t.Fatalf("description = %q", info.Description)
	}
	if _, has := manifestOnDisk(t, root)["description"]; has {
		t.Fatal("an empty description should not be written")
	}
}

// A vault made by v1: its manifest at the root, description and all.
const v1Manifest = `{
  "created_at": "2025-03-01T10:00:00Z",
  "description": "Made by BRUV 1",
  "id": "5b0c8a52-4e0b-4d5c-9d0e-0a8f5d1c2e3f",
  "name": "Old Faithful",
  "updated_at": "2025-03-02T11:30:00Z",
  "version": "0.1.0"
}
`

func v1Vault(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "old-faithful")
	for _, dir := range []string{"brands", "cards", "pins", "types"} {
		ok(t, os.MkdirAll(filepath.Join(root, dir), 0o755))
	}
	ok(t, os.WriteFile(filepath.Join(root, "manifest.json"), []byte(v1Manifest), 0o644))
	return root
}

func TestAVaultFromV1KeepsItsDescriptionAndItsManifest(t *testing.T) {
	svc, _ := newService(t)
	root := v1Vault(t)

	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "ignored", Description: "ignored"}))(t)
	if info.Name != "Old Faithful" || info.Description != "Made by BRUV 1" {
		t.Fatalf("info = %+v", info)
	}
	must(svc.Repo(info.ID))(t)
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	ok(t, err)
	if string(raw) != v1Manifest {
		t.Fatalf("adding and opening a v1 vault rewrote its manifest:\n%s", raw)
	}
}

func TestUpdateRepoSetsAndClearsTheDescription(t *testing.T) {
	svc, _ := newService(t)
	root := filepath.Join(t.TempDir(), "v")
	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "V"}))(t)

	described := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Description: ptr(" What it is for ")}))(t)
	if described.Description != "What it is for" || described.Name != "V" {
		t.Fatalf("described = %+v", described)
	}
	if got := manifestOnDisk(t, root); got["description"] != "What it is for" || got["name"] != "V" {
		t.Fatalf("manifest = %v", got)
	}

	// A rename leaves the description alone, and the other way round.
	renamed := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("W")}))(t)
	if renamed.Name != "W" || renamed.Description != "What it is for" {
		t.Fatalf("renamed = %+v", renamed)
	}
	both := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("X"), Description: ptr("Both at once")}))(t)
	if both.Name != "X" || both.Description != "Both at once" {
		t.Fatalf("both = %+v", both)
	}
	if got := manifestOnDisk(t, root); got["description"] != "Both at once" || got["name"] != "X" {
		t.Fatalf("manifest = %v", got)
	}

	cleared := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Description: ptr("")}))(t)
	if cleared.Description != "" || cleared.Name != "X" {
		t.Fatalf("cleared = %+v", cleared)
	}
	if _, has := manifestOnDisk(t, root)["description"]; has {
		t.Fatal("a cleared description should leave the manifest")
	}
	if got := svc.Server().ListRepos()[0]; got != cleared {
		t.Fatalf("listed as %+v, want %+v", got, cleared)
	}
}

func TestUpdateRepoWithNothingToChangeLeavesTheManifestAlone(t *testing.T) {
	svc, _ := newService(t)
	root := v1Vault(t)
	info := must(svc.Server().CreateRepo(RepoDraft{Path: root}))(t)

	same := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("Old Faithful"), Description: ptr("Made by BRUV 1")}))(t)
	if same != info {
		t.Fatalf("got %+v, want %+v", same, info)
	}
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	ok(t, err)
	if string(raw) != v1Manifest {
		t.Fatalf("an edit that changes nothing rewrote the manifest:\n%s", raw)
	}
}

func TestUpdateRepoTurnsAVaultOffAndOnAgain(t *testing.T) {
	svc, _ := newService(t)
	info := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "v"), Name: "V"}))(t)
	must(svc.Repo(info.ID))(t)

	off := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Disabled: ptr(true)}))(t)
	if !off.Disabled {
		t.Fatalf("off = %+v", off)
	}
	_, err := svc.Repo(info.ID)
	wantCode(t, err, core.ErrUnavailable)

	// A vault that is off can still be renamed and described.
	edited := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Name: ptr("Resting"), Description: ptr("Not now")}))(t)
	if !edited.Disabled || edited.Name != "Resting" || edited.Description != "Not now" {
		t.Fatalf("edited = %+v", edited)
	}

	on := must(svc.Server().UpdateRepo(info.ID, RepoEdit{Disabled: ptr(false)}))(t)
	if on.Disabled {
		t.Fatalf("on = %+v", on)
	}
	must(svc.Repo(info.ID))(t)
}

func TestOpeningAVaultRefreshesItsListedNameAndDescription(t *testing.T) {
	svc, _ := newService(t)
	root := filepath.Join(t.TempDir(), "v")
	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "Before"}))(t)

	// Another machine renamed and described it; a sync brought that here.
	must(repo.RewriteManifest(root, ptr("After"), ptr("Synced in")))(t)
	if got := svc.Server().ListRepos()[0]; got.Name != "Before" {
		t.Fatalf("listed as %+v before the vault was opened", got)
	}

	must(svc.Repo(info.ID))(t)
	if got := svc.Server().ListRepos()[0]; got.Name != "After" || got.Description != "Synced in" || got.Path != root {
		t.Fatalf("listed as %+v", got)
	}
}
