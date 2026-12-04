package repo

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func attachTo(t *testing.T, r *Repository, cardID, name, content string) core.FileAttachment {
	t.Helper()
	card, err := r.CreateCardAttachment(cardID, name, []byte(content))
	if err != nil {
		t.Fatalf("CreateCardAttachment: %v", err)
	}
	return card.FileAttachments[len(card.FileAttachments)-1]
}

func newCard(t *testing.T, r *Repository) *core.Card {
	t.Helper()
	card, err := r.CreateCard("", "A card")
	if err != nil {
		t.Fatal(err)
	}
	return card
}

func wantKind(t *testing.T, err error, code core.ErrorCode) {
	t.Helper()
	if err == nil || core.CodeOf(err) != code {
		t.Fatalf("error = %v, want one of kind %s", err, code)
	}
}

func TestAttachmentIsStoredUnderItsCardAndID(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)

	updated, err := r.CreateCardAttachment(card.ID, "notes.md", []byte("# Hi"))
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.FileAttachments) != 1 || updated.Rev != card.Rev+1 {
		t.Fatalf("card = %+v", updated)
	}
	att := updated.FileAttachments[0]
	if !strings.HasPrefix(att.ID, "att-") || att.Name != "notes.md" || att.Mime != "text/markdown" || att.Size != 4 || att.AddedAt == "" {
		t.Fatalf("attachment = %+v", att)
	}
	// The layout v1 wrote: raw bytes, no extension, nothing else beside.
	raw, err := os.ReadFile(filepath.Join(r.Root, "attachments", card.ID, att.ID))
	if err != nil || string(raw) != "# Hi" {
		t.Fatalf("bytes on disk = %q, %v", raw, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(r.Root, "attachments", card.ID)); len(entries) != 1 {
		t.Fatalf("attachment folder holds %d entries, want only the file", len(entries))
	}

	found, err := r.GetCardAttachment(card.ID, att.ID)
	if err != nil || *found != att {
		t.Fatalf("GetCardAttachment = %+v, %v", found, err)
	}
	_, err = r.GetCardAttachment(card.ID, "att-nope")
	wantKind(t, err, core.ErrNotFound)
	_, err = r.GetCardAttachment("no-such-card", att.ID)
	wantKind(t, err, core.ErrNotFound)
}

func TestDeleteCardAttachment(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)
	first := attachTo(t, r, card.ID, "a.txt", "one")
	second := attachTo(t, r, card.ID, "b.txt", "two")

	// An id the card doesn't have is refused, and nothing is written.
	before, _ := r.GetCard(card.ID)
	_, err := r.DeleteCardAttachment(card.ID, "att-nope")
	wantKind(t, err, core.ErrNotFound)
	_, err = r.DeleteCardAttachment(card.ID, "../"+first.ID)
	wantKind(t, err, core.ErrNotFound)
	if after, _ := r.GetCard(card.ID); after.Rev != before.Rev || len(after.FileAttachments) != 2 {
		t.Fatalf("a refused delete changed the card: %+v", after)
	}

	updated, err := r.DeleteCardAttachment(card.ID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.FileAttachments) != 1 || updated.FileAttachments[0].ID != second.ID {
		t.Fatalf("attachments = %+v", updated.FileAttachments)
	}
	if fileExists(r.AttachmentPath(card.ID, first.ID)) || !fileExists(r.AttachmentPath(card.ID, second.ID)) {
		t.Fatal("the deleted file should be gone and the other kept")
	}

	// The last one out takes the folder, and the record list, with it.
	if _, err := r.DeleteCardAttachment(card.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(r.Root, "attachments", card.ID)) {
		t.Fatal("an empty attachment folder was left behind")
	}
	raw, _ := os.ReadFile(r.cardFilePath(card.ID))
	if strings.Contains(string(raw), "file_attachments") {
		t.Fatalf("a card with no attachments should not carry the key: %s", raw)
	}
}

func TestDeleteCardRemovesItsAttachments(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)
	other := newCard(t, r)
	attachTo(t, r, card.ID, "a.txt", "one")
	kept := attachTo(t, r, other.ID, "b.txt", "two")

	if err := r.DeleteCard(card.ID); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(r.Root, "attachments", card.ID)) {
		t.Fatal("a deleted card's attachment files were left behind")
	}
	if !fileExists(r.AttachmentPath(other.ID, kept.ID)) {
		t.Fatal("another card's attachment was removed")
	}
}

func TestDuplicateCardCopiesAttachments(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)
	att := attachTo(t, r, card.ID, "a.txt", "one")

	copied, err := r.DuplicateCard(card.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(copied.FileAttachments) != 1 || copied.FileAttachments[0].ID == att.ID || copied.FileAttachments[0].Name != "a.txt" {
		t.Fatalf("copied attachments = %+v", copied.FileAttachments)
	}
	raw, err := os.ReadFile(r.AttachmentPath(copied.ID, copied.FileAttachments[0].ID))
	if err != nil || string(raw) != "one" {
		t.Fatalf("copied bytes = %q, %v", raw, err)
	}
	// The copy owns its file: deleting the original leaves it readable.
	if err := r.DeleteCard(card.ID); err != nil {
		t.Fatal(err)
	}
	if !fileExists(r.AttachmentPath(copied.ID, copied.FileAttachments[0].ID)) {
		t.Fatal("deleting the original took the copy's file")
	}
}

func TestDetectMime(t *testing.T) {
	cases := map[string]string{
		"photo.JPG":     "image/jpeg",
		"photo.jpeg":    "image/jpeg",
		"shot.png":      "image/png",
		"anim.gif":      "image/gif",
		"pic.webp":      "image/webp",
		"logo.svg":      "image/svg+xml",
		"clip.mp4":      "video/mp4",
		"clip.webm":     "video/webm",
		"doc.pdf":       "application/pdf",
		"notes.txt":     "text/plain",
		"README.md":     "text/markdown",
		"x.markdown":    "text/markdown",
		"data.csv":      "text/csv",
		"page.html":     "text/html",
		"page.htm":      "text/html",
		"conf.yaml":     "application/yaml",
		"conf.yml":      "application/yaml",
		"feed.xml":      "application/xml",
		"data.json":     "application/json",
		"archive.tar":   "application/octet-stream",
		"html":          "application/octet-stream",
		"":              "application/octet-stream",
		"a.png.backup":  "application/octet-stream",
		"two.dots.json": "application/json",
	}
	for name, want := range cases {
		if got := DetectMime(name); got != want {
			t.Errorf("DetectMime(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestServedMimeAsksTheNameWhenTheRecordDoesNotKnow(t *testing.T) {
	cases := []struct {
		att  core.FileAttachment
		want string
	}{
		{core.FileAttachment{Name: "a.md", Mime: "application/octet-stream"}, "text/markdown"},
		{core.FileAttachment{Name: "a.md", Mime: ""}, "text/markdown"},
		{core.FileAttachment{Name: "a.bin", Mime: ""}, "application/octet-stream"},
		{core.FileAttachment{Name: "a.md", Mime: "text/plain"}, "text/plain"}, // a known type is kept
	}
	for _, c := range cases {
		if got := ServedMime(&c.att); got != c.want {
			t.Errorf("ServedMime(%+v) = %q, want %q", c.att, got, c.want)
		}
	}
}

// v1CardWithAttachments is a card file as BRUV 1.0 wrote it, with one
// attachment recorded before the extension table knew ".md".
const v1CardWithAttachments = `{
  "blocks": [],
  "context_level": "project",
  "created_at": "2025-03-01T10:00:00Z",
  "due_date": null,
  "file_attachments": [
    {
      "added_at": "2025-03-02T09:30:00Z",
      "id": "att-7b0c1d1e-52a0-4c59-9f0b-0d1c6a3f8e21",
      "mime": "image/png",
      "name": "screenshot.png",
      "size": 4
    },
    {
      "added_at": "2025-03-03T11:00:00Z",
      "id": "att-1f3e5a7c-9b2d-4e6f-8a0c-2b4d6f8a0c1e",
      "mime": "application/octet-stream",
      "name": "plan.md",
      "size": 10
    }
  ],
  "id": "3d9f2c1a-6b7e-4f80-9a1b-2c3d4e5f6a7b",
  "rev": 7,
  "tags": ["one"],
  "title": "From v1",
  "type": "note",
  "updated_at": "2025-03-03T11:00:00Z"
}
`

func TestV1VaultAttachmentsOpenUnchanged(t *testing.T) {
	const (
		cardID = "3d9f2c1a-6b7e-4f80-9a1b-2c3d4e5f6a7b"
		pngID  = "att-7b0c1d1e-52a0-4c59-9f0b-0d1c6a3f8e21"
		mdID   = "att-1f3e5a7c-9b2d-4e6f-8a0c-2b4d6f8a0c1e"
	)
	png := []byte{0x89, 'P', 'N', 'G'}
	r := setupTestRepo(t)
	dir := filepath.Join(r.Root, "attachments", cardID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string][]byte{
		r.cardFilePath(cardID):     []byte(v1CardWithAttachments),
		filepath.Join(dir, pngID):  png,
		filepath.Join(dir, mdID):   []byte("# The plan"),
		filepath.Join(dir, "junk"): []byte("not on the card"),
	} {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Reading: the records and the bytes are where v1 left them.
	card, err := r.GetCard(cardID)
	if err != nil || len(card.FileAttachments) != 2 {
		t.Fatalf("card = %+v, %v", card, err)
	}
	md, err := r.GetCardAttachment(cardID, mdID)
	if err != nil || md.Name != "plan.md" || md.Size != 10 || md.AddedAt != "2025-03-03T11:00:00Z" {
		t.Fatalf("attachment = %+v, %v", md, err)
	}
	if got := ServedMime(md); got != "text/markdown" {
		t.Fatalf("served type = %q, want the name's", got)
	}
	text, err := r.GetAttachmentText(cardID, mdID)
	if err != nil || text.Content != "# The plan" {
		t.Fatalf("text = %+v, %v", text, err)
	}
	_, err = r.GetAttachmentText(cardID, pngID)
	wantKind(t, err, core.ErrInvalid)

	// Writing: a new attachment and a text save keep what v1 wrote.
	added := attachTo(t, r, cardID, "new.txt", "new")
	if _, _, err := r.UpdateAttachmentText(cardID, mdID, "# The plan, v2", text.Stamp.Hash); err != nil {
		t.Fatal(err)
	}
	var onDisk struct {
		Rev             int64                 `json:"rev"`
		Title           string                `json:"title"`
		FileAttachments []core.FileAttachment `json:"file_attachments"`
	}
	raw, _ := os.ReadFile(r.cardFilePath(cardID))
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatal(err)
	}
	want := []core.FileAttachment{
		{ID: pngID, Name: "screenshot.png", Mime: "image/png", Size: 4, AddedAt: "2025-03-02T09:30:00Z"},
		{ID: mdID, Name: "plan.md", Mime: "application/octet-stream", Size: 14, AddedAt: "2025-03-03T11:00:00Z"},
		added,
	}
	if onDisk.Rev != 9 || onDisk.Title != "From v1" || len(onDisk.FileAttachments) != len(want) {
		t.Fatalf("card on disk = %+v", onDisk)
	}
	for i := range want {
		if onDisk.FileAttachments[i] != want[i] {
			t.Errorf("attachment %d = %+v, want %+v", i, onDisk.FileAttachments[i], want[i])
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, pngID)); !bytes.Equal(got, png) {
		t.Fatalf("the v1 image's bytes changed: %v", got)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, mdID)); string(got) != "# The plan, v2" {
		t.Fatalf("saved text = %q", got)
	}

	// Removing one v1 attachment leaves the rest, the stray file included.
	if _, err := r.DeleteCardAttachment(cardID, pngID); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(dir, pngID)) || !fileExists(filepath.Join(dir, mdID)) || !fileExists(filepath.Join(dir, "junk")) {
		t.Fatal("delete should remove exactly the one file")
	}
}

func TestAttachmentTextGuardedSave(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)
	att := attachTo(t, r, card.ID, "notes.md", "one")

	opened, err := r.GetAttachmentText(card.ID, att.ID)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Content != "one" || opened.Stamp.Size != 3 || !strings.HasPrefix(opened.Stamp.Hash, "sha256:") || opened.Stamp.MTime.IsZero() {
		t.Fatalf("opened = %+v", opened)
	}

	// A save against the stamp that was opened goes through.
	result, saved, err := r.UpdateAttachmentText(card.ID, att.ID, "one, two", opened.Stamp.Hash)
	if err != nil || result.Diverged || saved == nil {
		t.Fatalf("save = %+v, %v, %v", result, saved, err)
	}
	if saved.FileAttachments[0].Size != 8 || saved.Rev != 3 || result.Stamp.Size != 8 {
		t.Fatalf("the record should carry the new size: %+v, stamp %+v", saved.FileAttachments[0], result.Stamp)
	}
	reopened, _ := r.GetAttachmentText(card.ID, att.ID)
	if reopened.Content != "one, two" || reopened.Stamp.Hash != result.Stamp.Hash {
		t.Fatalf("reopened = %+v, want what was saved and its stamp", reopened)
	}

	// A save against the old stamp diverges: nothing written, the
	// current stamp handed back, the card untouched.
	result, saved, err = r.UpdateAttachmentText(card.ID, att.ID, "clobber", opened.Stamp.Hash)
	if err != nil || !result.Diverged || saved != nil || result.Stamp.Hash != reopened.Stamp.Hash {
		t.Fatalf("stale save = %+v, %v, %v", result, saved, err)
	}
	if now, _ := r.GetAttachmentText(card.ID, att.ID); now.Content != "one, two" {
		t.Fatalf("a diverged save wrote %q", now.Content)
	}
	if c, _ := r.GetCard(card.ID); c.Rev != 3 {
		t.Fatalf("a diverged save bumped the card to rev %d", c.Rev)
	}

	// So does one after another program changed the file.
	if err := os.WriteFile(r.AttachmentPath(card.ID, att.ID), []byte("edited elsewhere"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, _, err = r.UpdateAttachmentText(card.ID, att.ID, "mine", reopened.Stamp.Hash)
	if err != nil || !result.Diverged || result.Stamp.Size != int64(len("edited elsewhere")) {
		t.Fatalf("save over an outside edit = %+v, %v", result, err)
	}

	// No expected hash overwrites ("keep mine").
	result, saved, err = r.UpdateAttachmentText(card.ID, att.ID, "mine", "")
	if err != nil || result.Diverged || saved == nil {
		t.Fatalf("overwrite = %+v, %v", result, err)
	}
	if now, _ := r.GetAttachmentText(card.ID, att.ID); now.Content != "mine" {
		t.Fatalf("content = %q", now.Content)
	}

	// A file that went missing is put back by a guarded save.
	if err := os.Remove(r.AttachmentPath(card.ID, att.ID)); err != nil {
		t.Fatal(err)
	}
	_, err = r.GetAttachmentText(card.ID, att.ID)
	wantKind(t, err, core.ErrNotFound)
	result, _, err = r.UpdateAttachmentText(card.ID, att.ID, "back", result.Stamp.Hash)
	if err != nil || result.Diverged {
		t.Fatalf("save of a missing file = %+v, %v", result, err)
	}
	if now, _ := r.GetAttachmentText(card.ID, att.ID); now.Content != "back" {
		t.Fatalf("content = %q", now.Content)
	}
}

func TestAttachmentTextRefusesWhatIsNotADocument(t *testing.T) {
	r := setupTestRepo(t)
	card := newCard(t, r)
	binary, err := r.CreateCardAttachment(card.ID, "photo.png", []byte{0x89, 'P', 'N', 'G', 0xff, 0xfe})
	if err != nil {
		t.Fatal(err)
	}
	binaryID := binary.FileAttachments[0].ID
	text := attachTo(t, r, card.ID, "notes.txt", "hi")
	huge := attachTo(t, r, card.ID, "huge.txt", "x")
	if err := os.WriteFile(r.AttachmentPath(card.ID, huge.ID), bytes.Repeat([]byte("x"), MaxTextAttachmentBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}
	atLimit := strings.Repeat("x", MaxTextAttachmentBytes)

	_, err = r.GetAttachmentText(card.ID, binaryID)
	wantKind(t, err, core.ErrInvalid)
	_, err = r.GetAttachmentText(card.ID, huge.ID)
	wantKind(t, err, core.ErrInvalid)
	_, err = r.GetAttachmentText(card.ID, "att-nope")
	wantKind(t, err, core.ErrNotFound)
	_, err = r.GetAttachmentText("no-such-card", text.ID)
	wantKind(t, err, core.ErrNotFound)

	// Not even an unguarded save turns a binary file into text.
	_, _, err = r.UpdateAttachmentText(card.ID, binaryID, "text now", "")
	wantKind(t, err, core.ErrInvalid)
	if raw, _ := os.ReadFile(r.AttachmentPath(card.ID, binaryID)); len(raw) != 6 {
		t.Fatalf("the binary attachment was overwritten: %q", raw)
	}
	_, _, err = r.UpdateAttachmentText(card.ID, text.ID, atLimit+"x", "")
	wantKind(t, err, core.ErrInvalid)
	_, _, err = r.UpdateAttachmentText(card.ID, "att-nope", "x", "")
	wantKind(t, err, core.ErrNotFound)
	_, _, err = r.UpdateAttachmentText("no-such-card", text.ID, "x", "")
	wantKind(t, err, core.ErrNotFound)
	_, _, err = r.UpdateAttachmentText("../"+card.ID, text.ID, "x", "")
	wantKind(t, err, core.ErrInvalid)

	// Exactly the limit is a document.
	if _, _, err := r.UpdateAttachmentText(card.ID, text.ID, atLimit, ""); err != nil {
		t.Fatalf("a save at the limit: %v", err)
	}
	if opened, err := r.GetAttachmentText(card.ID, text.ID); err != nil || len(opened.Content) != MaxTextAttachmentBytes {
		t.Fatalf("an open at the limit: %v", err)
	}
}
