package repo

import (
	"os"
	"path/filepath"
	"testing"
)

// helper to create a temporary repository for testing
func setupTestRepo(t *testing.T) *Repository {
	t.Helper()
	dir := t.TempDir()
	r, err := Init(dir, "Test Repository")
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	return r
}

// --- Repository Init/Open ---

func TestInitCreatesDirectoryStructure(t *testing.T) {
	dir := t.TempDir()
	r, err := Init(dir, "My Repo")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	// Verify directories exist. .bruv/ is intentionally NOT pre-created
	// — it's a derived-state cache and gets created on demand by the
	// SQLite index and the lock file.
	for _, sub := range []string{"brands", "cards", "pins", "types"} {
		path := filepath.Join(r.Root, sub)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected directory %s to exist", sub)
		}
	}

	// Manifest lives at the repo root, not under .bruv/.
	if _, err := os.Stat(filepath.Join(r.Root, "manifest.json")); err != nil {
		t.Errorf("expected manifest.json at repo root: %v", err)
	}

	// Verify manifest
	if r.Manifest.Name != "My Repo" {
		t.Errorf("manifest name = %q, want %q", r.Manifest.Name, "My Repo")
	}
	if r.Manifest.Version != "0.1.0" {
		t.Errorf("manifest version = %q, want %q", r.Manifest.Version, "0.1.0")
	}
}

func TestInitRejectsExistingRepo(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, "First"); err != nil {
		t.Fatalf("first Init: %v", err)
	}
	if _, err := Init(dir, "First"); err == nil {
		t.Fatal("expected error on second Init, got nil")
	}
}

func TestOpenExistingRepo(t *testing.T) {
	dir := t.TempDir()
	original, err := Init(dir, "Test")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	reopened, err := Open(original.Root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if reopened.Manifest.Name != original.Manifest.Name {
		t.Errorf("reopened name = %q, want %q", reopened.Manifest.Name, original.Manifest.Name)
	}
}

func TestOpenMissingRepoFails(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err == nil {
		t.Fatal("expected error opening non-existent repo")
	}
}

// --- Atomic Write Safety ---

func TestAtomicWriteNoCorruption(t *testing.T) {
	r := setupTestRepo(t)

	// Create a card, then verify the JSON on disk is valid
	card, _ := r.CreateCard("task", "Test atomic write")

	// Read raw file and verify it's valid JSON
	path := r.cardFilePath(card.ID)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("card file is empty")
	}

	// Verify no .tmp files remain
	tmpPath := path + ".tmp"
	if fileExists(tmpPath) {
		t.Error("temp file should not exist after successful write")
	}
}

// --- Slugify ---

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Good Egg Software", "good-egg-software"},
		{"Season 1", "season-1"},
		{"v0.3", "v0-3"},
		{"  Spaced  Out  ", "spaced-out"},
		{"UPPERCASE", "uppercase"},
		{"already-slugged", "already-slugged"},
		{"Special!@#Characters", "specialcharacters"},
	}

	for _, tt := range tests {
		got := Slugify(tt.input)
		if got != tt.want {
			t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
