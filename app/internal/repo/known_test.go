package repo

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
)

func knownTestRepo(t *testing.T) *Repository {
	t.Helper()
	r, err := InitAt(filepath.Join(t.TempDir(), "vault"), "Vault")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSeenKnowsThisProcesssWritesFromOthers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "thing.json")
	if Seen(path) {
		t.Fatal("a file that is not there is never known")
	}

	if err := writeJSON(path, map[string]string{"a": "1"}); err != nil {
		t.Fatal(err)
	}
	if !Seen(path) {
		t.Fatal("what writeJSON wrote should be known")
	}

	// Something else rewrites it: news once, then known.
	if err := os.WriteFile(path, []byte(`{"a":"2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if Seen(path) {
		t.Fatal("an outside write should be news")
	}
	if !Seen(path) {
		t.Fatal("the same content should be news only once")
	}

	// Gone, and back exactly as it was: news again.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if Seen(path) {
		t.Fatal("a missing file is never known")
	}
	if err := os.WriteFile(path, []byte(`{"a":"2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if Seen(path) {
		t.Fatal("a file that came back should be news")
	}
}

// The watcher may read a file between the app noting a write and the
// rename landing: what it finds then is the app's own earlier content.
func TestWhatAFileHeldIsKnownWhileItIsBeingRewritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "thing.json")
	if err := writeJSON(path, map[string]string{"a": "1"}); err != nil {
		t.Fatal(err)
	}
	done := known.begin(path, sha256.Sum256([]byte(`{"a":"2"}`)))
	if !Seen(path) {
		t.Fatal("the content being replaced should still be known mid-write")
	}
	if err := os.WriteFile(path, []byte(`{"a":"2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	done()
	if !Seen(path) {
		t.Fatal("what was written should be known")
	}
	if err := os.WriteFile(path, []byte(`{"a":"1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if Seen(path) {
		t.Fatal("once the write is over, the old content coming back is news")
	}
}

func TestSeenKnowsAFileHoweverItIsNamed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "thing.json")
	if err := writeJSON(path, 1); err != nil {
		t.Fatal(err)
	}
	if !Seen(filepath.Join(dir, "sub", "..", "thing.json")) {
		t.Fatal("the same file by another spelling should be known")
	}
}

func TestCopiedFilesAndCardTypesAreKnown(t *testing.T) {
	r := knownTestRepo(t)
	src := filepath.Join(t.TempDir(), "src.json")
	if err := os.WriteFile(src, []byte(`{"copied":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(r.Root, "dst.json")
	if err := copyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	if !Seen(dst) {
		t.Fatal("a file this process copied should be known")
	}

	if _, err := r.UpdateUserTypeStore(func(*core.UserTypeStore) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if !Seen(r.cardTypesPath()) {
		t.Fatal("the card types this process wrote should be known")
	}
}

func TestADeletedCardIsForgotten(t *testing.T) {
	r := knownTestRepo(t)
	card, err := r.CreateCard("", "A")
	if err != nil {
		t.Fatal(err)
	}
	path := r.cardFilePath(card.ID)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteCard(card.ID); err != nil {
		t.Fatal(err)
	}
	// A sync restores it byte for byte.
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if Seen(path) {
		t.Fatal("a card that came back after being deleted should be news")
	}
}
