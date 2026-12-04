package app

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// attach adds a file to a card and returns its record.
func attach(t *testing.T, api *RepoAPI, cardID, name, content string) core.FileAttachment {
	t.Helper()
	card := must(api.CreateCardAttachment(cardID, AttachmentDraft{Name: name, Data: b64(content)}))(t)
	return card.FileAttachments[len(card.FileAttachments)-1]
}

func TestCardAttachments(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	f.topics()

	card := must(f.api.CreateCardAttachment(id, AttachmentDraft{Name: "notes.md", Data: b64("# Hi")}))(t)
	if len(card.FileAttachments) != 1 {
		t.Fatalf("attachments = %+v", card.FileAttachments)
	}
	att := card.FileAttachments[0]
	if att.ID == "" || att.Name != "notes.md" || att.Mime != "text/markdown" || att.Size != 4 || att.AddedAt == "" {
		t.Fatalf("attachment = %+v", att)
	}
	same(t, f.topics(), TopicCardUpdated)
	attach(t, f.api, id, "empty.txt", "") // an empty file is still a file
	same(t, f.topics(), TopicCardUpdated)

	// The card, and its tile, show both.
	if detail := must(f.api.GetCard(id))(t); len(detail.Card.FileAttachments) != 2 {
		t.Fatalf("card attachments = %+v", detail.Card.FileAttachments)
	}
	view := must(f.api.GetProjectView(f.project))(t)
	if got := view.Categories[0].Cards[0].AttachmentCount; got != 2 {
		t.Fatalf("attachment_count = %d, want 2", got)
	}

	card = must(f.api.DeleteCardAttachment(id, att.ID))(t)
	if len(card.FileAttachments) != 1 || card.FileAttachments[0].Name != "empty.txt" {
		t.Fatalf("after delete = %+v", card.FileAttachments)
	}
	same(t, f.topics(), TopicCardUpdated)
	if fileExists(f.api.v.repo.AttachmentPath(id, att.ID)) {
		t.Fatal("the deleted attachment's file is still on disk")
	}
	view = must(f.api.GetProjectView(f.project))(t)
	if got := view.Categories[0].Cards[0].AttachmentCount; got != 1 {
		t.Fatalf("attachment_count = %d, want 1", got)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestCardUpdatedCarriesTheAttachmentCount(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	f.topics()
	attach(t, f.api, id, "a.txt", "one")

	ev := <-f.feed.Events
	updated, ok := ev.Payload.(CardUpdated)
	if ev.Topic != TopicCardUpdated || !ok {
		t.Fatalf("event = %+v", ev)
	}
	if updated.Summary.AttachmentCount != 1 || len(updated.Card.FileAttachments) != 1 {
		t.Fatalf("payload = %+v", updated)
	}
}

func TestAttachmentNamesAreCleaned(t *testing.T) {
	long := strings.Repeat("n", maxAttachmentName-4) + ".txt"
	cases := []struct {
		in, want string // want "" = refused
	}{
		{"notes.md", "notes.md"},
		{"  spaced out.txt  ", "spaced out.txt"},
		{"../../etc/passwd", "passwd"},
		{`..\..\windows\system32\config.sys`, "config.sys"},
		{`C:\Users\harvey\photo.png`, "photo.png"},
		{"/abs/path/doc.pdf", "doc.pdf"},
		{"mixed/sep\\file.txt", "file.txt"},
		{"line\nbreak\r.txt", "linebreak.txt"},
		{"nul\x00byte.txt", "nulbyte.txt"},
		{"bad\xffutf8.txt", "badutf8.txt"},
		{"résumé – final.pdf", "résumé – final.pdf"},
		{"..hidden", "..hidden"},
		{long, long},
		{"x" + long, ""},
		{"", ""},
		{"   ", ""},
		{".", ""},
		{"..", ""},
		{"../..", ""},
		{"folder/", ""},
		{"\x00\n", ""},
	}
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	for _, c := range cases {
		card, err := f.api.CreateCardAttachment(id, AttachmentDraft{Name: c.in, Data: b64("x")})
		if c.want == "" {
			if err == nil || core.CodeOf(err) != core.ErrInvalid {
				t.Errorf("%q: error = %v, want it refused as invalid", c.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got := card.FileAttachments[len(card.FileAttachments)-1].Name; got != c.want {
			t.Errorf("%q: stored as %q, want %q", c.in, got, c.want)
		}
	}

	// Whatever the names, every file sits directly in the card's folder.
	root := f.api.v.repo.Root
	card := must(f.api.GetCard(id))(t).Card
	entries, err := os.ReadDir(filepath.Join(root, "attachments", id))
	if err != nil || len(entries) != len(card.FileAttachments) {
		t.Fatalf("%d files for %d attachments (%v)", len(entries), len(card.FileAttachments), err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "att-") {
			t.Errorf("unexpected entry %q in the card's attachment folder", entry.Name())
		}
	}
	if stray, _ := filepath.Glob(filepath.Join(filepath.Dir(root), "*passwd*")); len(stray) != 0 {
		t.Errorf("a name escaped the vault: %v", stray)
	}
}

func TestAttachmentsRefuseWhatTheyCannotDo(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	att := attach(t, f.api, id, "a.txt", "one")
	f.topics()

	atLimit := base64.StdEncoding.EncodeToString(make([]byte, MaxAttachmentBytes))
	overLimit := base64.StdEncoding.EncodeToString(make([]byte, MaxAttachmentBytes+1))

	create := func(cardID, name, data string) error {
		_, err := f.api.CreateCardAttachment(cardID, AttachmentDraft{Name: name, Data: data})
		return err
	}
	wantCode(t, create(id, "big.bin", overLimit), core.ErrInvalid)
	wantCode(t, create(id, "big.bin", overLimit+overLimit), core.ErrInvalid)
	wantCode(t, create(id, "a.txt", "not base64!"), core.ErrInvalid)
	wantCode(t, create(id, "a.txt", "data:text/plain;base64,"+b64("x")), core.ErrInvalid)
	wantCode(t, create(noSuchCard, "a.txt", b64("x")), core.ErrNotFound)
	wantCode(t, create("../"+id, "a.txt", b64("x")), core.ErrInvalid)

	_, err := f.api.DeleteCardAttachment(id, "att-nope")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.DeleteCardAttachment(noSuchCard, att.ID)
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.GetCardAttachmentURL(id, "att-nope")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.GetCardAttachmentURL(noSuchCard, att.ID)
	wantCode(t, err, core.ErrNotFound)
	same(t, f.topics())
	if card := must(f.api.GetCard(id))(t).Card; len(card.FileAttachments) != 1 {
		t.Fatalf("attachments = %+v, want the one untouched", card.FileAttachments)
	}
	if entries, _ := os.ReadDir(filepath.Join(f.api.v.repo.Root, "attachments", id)); len(entries) != 1 {
		t.Fatalf("%d files on disk, want only the one attached", len(entries))
	}

	// Exactly the limit is fine.
	card := must(f.api.CreateCardAttachment(id, AttachmentDraft{Name: "limit.bin", Data: atLimit}))(t)
	if got := card.FileAttachments[1].Size; got != MaxAttachmentBytes {
		t.Fatalf("size = %d", got)
	}
}

func TestDeleteCardRemovesItsAttachmentFiles(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	attach(t, f.api, id, "a.txt", "one")
	dir := filepath.Join(f.api.v.repo.Root, "attachments", id)
	if !fileExists(dir) {
		t.Fatal("no attachment folder to begin with")
	}
	ok(t, f.api.DeleteCard(id))
	if fileExists(dir) {
		t.Fatal("the card's attachment files outlived it")
	}
}

func TestCopyCardCopiesAttachments(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	att := attach(t, f.api, id, "a.txt", "one")

	copied := must(f.api.CopyCard(id, f.done, ""))(t)
	if len(copied.FileAttachments) != 1 || copied.FileAttachments[0].ID == att.ID {
		t.Fatalf("copied attachments = %+v", copied.FileAttachments)
	}
	text := must(f.api.GetCardAttachmentText(copied.ID, copied.FileAttachments[0].ID))(t)
	if text.Content != "one" {
		t.Fatalf("copied content = %q", text.Content)
	}
}

func TestCardAttachmentText(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	att := attach(t, f.api, id, "notes.md", "one")
	f.topics()

	opened := must(f.api.GetCardAttachmentText(id, att.ID))(t)
	if opened.Content != "one" || opened.Stamp.Hash == "" || opened.Stamp.Size != 3 {
		t.Fatalf("opened = %+v", opened)
	}
	stamp := must(f.api.GetCardAttachmentStamp(id, att.ID))(t)
	if stamp.Hash != opened.Stamp.Hash || stamp.Size != 3 {
		t.Fatalf("stamp = %+v, want the opened one", stamp)
	}
	same(t, f.topics()) // reading publishes nothing

	saved := must(f.api.UpdateCardAttachmentText(id, att.ID, AttachmentTextEdit{Content: "one, two", ExpectedHash: opened.Stamp.Hash}))(t)
	if saved.Diverged || saved.Stamp.Size != 8 || saved.Stamp.Hash == opened.Stamp.Hash {
		t.Fatalf("saved = %+v", saved)
	}
	same(t, f.topics(), TopicCardUpdated)
	if card := must(f.api.GetCard(id))(t).Card; card.FileAttachments[0].Size != 8 {
		t.Fatalf("the record's size = %d, want 8", card.FileAttachments[0].Size)
	}
	if now := must(f.api.GetCardAttachmentStamp(id, att.ID))(t); now.Hash != saved.Stamp.Hash {
		t.Fatalf("stamp after save = %+v, want %+v", now, saved.Stamp)
	}

	// The stamp that was opened is stale now: nothing is written, nobody
	// is told.
	stale := must(f.api.UpdateCardAttachmentText(id, att.ID, AttachmentTextEdit{Content: "clobber", ExpectedHash: opened.Stamp.Hash}))(t)
	if !stale.Diverged || stale.Stamp.Hash != saved.Stamp.Hash {
		t.Fatalf("stale save = %+v", stale)
	}
	same(t, f.topics())
	if now := must(f.api.GetCardAttachmentText(id, att.ID))(t); now.Content != "one, two" {
		t.Fatalf("content = %q", now.Content)
	}

	// No expected hash overwrites.
	forced := must(f.api.UpdateCardAttachmentText(id, att.ID, AttachmentTextEdit{Content: "mine"}))(t)
	if forced.Diverged {
		t.Fatalf("forced = %+v", forced)
	}
	same(t, f.topics(), TopicCardUpdated)

	binary := must(f.api.CreateCardAttachment(id, AttachmentDraft{Name: "p.png", Data: base64.StdEncoding.EncodeToString([]byte{0x89, 0xff, 0xfe})}))(t).FileAttachments[1]
	f.topics()
	_, err := f.api.GetCardAttachmentText(id, binary.ID)
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.GetCardAttachmentStamp(id, binary.ID)
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardAttachmentText(id, binary.ID, AttachmentTextEdit{Content: "x"})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.GetCardAttachmentText(id, "att-nope")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.GetCardAttachmentStamp(noSuchCard, att.ID)
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateCardAttachmentText(id, "att-nope", AttachmentTextEdit{Content: "x"})
	wantCode(t, err, core.ErrNotFound)
	same(t, f.topics())
}

// signed is a vault with one attachment, and the parts of a URL for it.
type signed struct {
	svc                        *Service
	api                        *RepoAPI
	repo, card, att, exp, sig  string
	otherRepo, otherCard, att2 string
	now                        time.Time
}

func newSigned(t *testing.T) *signed {
	t.Helper()
	svc, _ := newService(t)
	s := &signed{svc: svc, now: time.Unix(1_800_000_000, 0)}
	svc.urls.now = func() time.Time { return s.now }

	info := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"}))(t)
	other := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "other"), Name: "Other"}))(t)
	s.repo, s.otherRepo = info.ID, other.ID
	s.api = must(svc.Repo(info.ID))(t)
	s.card = must(s.api.CreateCard(CardDraft{Title: "A"}))(t).ID
	s.otherCard = must(s.api.CreateCard(CardDraft{Title: "B"}))(t).ID
	s.att = attach(t, s.api, s.card, "notes.md", "# Hi").ID
	s.att2 = attach(t, s.api, s.card, "other.txt", "other").ID

	link := must(s.api.GetCardAttachmentURL(s.card, s.att))(t)
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/repos/" + s.repo + "/attachments/" + s.card + "/" + s.att; parsed.Path != want {
		t.Fatalf("url path = %q, want %q", parsed.Path, want)
	}
	s.exp, s.sig = parsed.Query().Get("exp"), parsed.Query().Get("sig")
	if want := strconv.FormatInt(s.now.Add(5*time.Minute).Unix(), 10); s.exp != want {
		t.Fatalf("exp = %s, want five minutes on (%s)", s.exp, want)
	}
	if len(s.sig) != 64 {
		t.Fatalf("sig = %q, want a hex SHA-256", s.sig)
	}
	return s
}

func TestSignedAttachmentURLResolvesToTheFile(t *testing.T) {
	s := newSigned(t)
	file, err := s.svc.Attachment(s.repo, s.card, s.att, s.exp, s.sig)
	if err != nil {
		t.Fatal(err)
	}
	if file.Name != "notes.md" || file.Mime != "text/markdown" || !file.Expires.Equal(s.now.Add(5*time.Minute)) {
		t.Fatalf("file = %+v", file)
	}
	if raw, err := os.ReadFile(file.Path); err != nil || string(raw) != "# Hi" {
		t.Fatalf("bytes = %q, %v", raw, err)
	}

	// Good to the second it expires, and not after.
	s.now = s.now.Add(5 * time.Minute)
	if _, err := s.svc.Attachment(s.repo, s.card, s.att, s.exp, s.sig); err != nil {
		t.Fatalf("at the expiry second: %v", err)
	}
	s.now = s.now.Add(time.Second)
	_, err = s.svc.Attachment(s.repo, s.card, s.att, s.exp, s.sig)
	wantCode(t, err, core.ErrUnauthorized)
	if !strings.Contains(err.Error(), "expired") {
		t.Fatalf("error = %v, want it to say the link expired", err)
	}
}

func TestSignedAttachmentURLRefusesTampering(t *testing.T) {
	s := newSigned(t)
	later := strconv.FormatInt(s.now.Add(time.Hour).Unix(), 10)
	flipped := s.sig[:10] + string("0123456789abcdef"[(strings.IndexByte("0123456789abcdef", s.sig[10])+1)%16]) + s.sig[11:]
	cases := []struct {
		name                      string
		repo, card, att, exp, sig string
	}{
		{"a later expiry", s.repo, s.card, s.att, later, s.sig},
		{"another attachment on the card", s.repo, s.card, s.att2, s.exp, s.sig},
		{"another card", s.repo, s.otherCard, s.att, s.exp, s.sig},
		{"another vault", s.otherRepo, s.card, s.att, s.exp, s.sig},
		{"a vault that isn't there", "nope", s.card, s.att, s.exp, s.sig},
		{"one hex digit changed", s.repo, s.card, s.att, s.exp, flipped},
		{"a shortened signature", s.repo, s.card, s.att, s.exp, s.sig[:32]},
		{"extra bytes on the signature", s.repo, s.card, s.att, s.exp, s.sig + "00"},
		{"no signature", s.repo, s.card, s.att, s.exp, ""},
		{"a signature that isn't hex", s.repo, s.card, s.att, s.exp, strings.Repeat("z", 64)},
		{"no expiry", s.repo, s.card, s.att, "", s.sig},
		{"an expiry that isn't a number", s.repo, s.card, s.att, "soon", s.sig},
		{"a traversal card id", s.repo, "../" + s.card, s.att, s.exp, s.sig},
	}
	for _, c := range cases {
		file, err := s.svc.Attachment(c.repo, c.card, c.att, c.exp, c.sig)
		if err == nil || core.CodeOf(err) != core.ErrUnauthorized || file != nil {
			t.Errorf("%s: file = %+v, error = %v, want it refused as unauthorized", c.name, file, err)
		}
	}

	// A signature made with another machine's secret is no good here.
	foreign := &urlSigner{secret: []byte(strings.Repeat("k", secretBytes)), now: s.svc.urls.now}
	parsed, _ := url.Parse(foreign.url(s.repo, s.card, s.att))
	_, err := s.svc.Attachment(s.repo, s.card, s.att, parsed.Query().Get("exp"), parsed.Query().Get("sig"))
	wantCode(t, err, core.ErrUnauthorized)
}

func TestSignedAttachmentURLForSomethingDeleted(t *testing.T) {
	s := newSigned(t)
	must(s.api.DeleteCardAttachment(s.card, s.att))(t)
	_, err := s.svc.Attachment(s.repo, s.card, s.att, s.exp, s.sig)
	wantCode(t, err, core.ErrNotFound)
}

func TestSigningSecretIsKeptAcrossRestarts(t *testing.T) {
	svc, data := newService(t)
	path := filepath.Join(data.Root(), "secret.key")
	raw, err := os.ReadFile(path)
	if err != nil || len(strings.TrimSpace(string(raw))) != 2*secretBytes {
		t.Fatalf("secret.key = %q, %v; want %d hex characters", raw, err, 2*secretBytes)
	}
	first := svc.urls.secret
	svc.Close()

	again, err := New(Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if string(again.urls.secret) != string(first) {
		t.Fatal("a restart changed the signing secret")
	}

	// A file that isn't a secret is replaced rather than trusted.
	for _, bad := range []string{"", "not hex", "abcd"} {
		if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		signer, err := loadURLSigner(data)
		if err != nil {
			t.Fatal(err)
		}
		if len(signer.secret) != secretBytes || string(signer.secret) == string(first) {
			t.Fatalf("after %q: secret of %d bytes, want a fresh one", bad, len(signer.secret))
		}
		if saved, _ := os.ReadFile(path); len(saved) != 2*secretBytes {
			t.Fatalf("after %q: the new secret wasn't saved", bad)
		}
	}
}
