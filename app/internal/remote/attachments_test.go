package remote

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// attachmentServer is a server over a vault holding one card.
type attachmentServer struct {
	url        string
	api        *app.RepoAPI
	repo, card string
	root       string // the vault's folder
	secret     []byte
}

func newAttachmentServer(t *testing.T) *attachmentServer {
	t.Helper()
	data := datadir.At(t.TempDir())
	svc, err := app.New(app.Options{Data: data})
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
	card, err := api.CreateCard(app.CardDraft{Title: "A"})
	if err != nil {
		t.Fatal(err)
	}
	keyHex, err := os.ReadFile(filepath.Join(data.Root(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	secret, err := hex.DecodeString(string(keyHex))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(svc, Options{Auth: StaticToken("secret"), Origins: []string{"http://wails.localhost"}}))
	t.Cleanup(srv.Close)
	return &attachmentServer{url: srv.URL, api: api, repo: info.ID, card: card.ID, root: info.Path, secret: secret}
}

// attach adds a file to the card and returns its id and a signed URL
// for it, as a client gets one.
func (s *attachmentServer) attach(t *testing.T, name string, content []byte) (id, link string) {
	t.Helper()
	card, err := s.api.CreateCardAttachment(s.card, app.AttachmentDraft{Name: name, Data: base64.StdEncoding.EncodeToString(content)})
	if err != nil {
		t.Fatal(err)
	}
	id = card.FileAttachments[len(card.FileAttachments)-1].ID
	link, err = s.api.GetCardAttachmentURL(s.card, id)
	if err != nil {
		t.Fatal(err)
	}
	return id, s.url + link
}

// sign builds a URL the way the server documents it, with the server's
// own secret: what a client could do only if it had the secret.
func (s *attachmentServer) sign(card, attachment string, exp int64) string {
	mac := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(mac, "%s|%s|%s|%d", s.repo, card, attachment, exp)
	return fmt.Sprintf("%s/repos/%s/attachments/%s/%s?exp=%d&sig=%s", s.url, s.repo, url.PathEscape(card), url.PathEscape(attachment), exp, hex.EncodeToString(mac.Sum(nil)))
}

func TestAttachmentIsServedByItsSignedURL(t *testing.T) {
	s := newAttachmentServer(t)
	_, link := s.attach(t, "notes.md", []byte("# Hi — there"))

	// No token and no origin: the signature is the whole authority.
	resp, body := do(t, "GET", link, "", "", "")
	if resp.StatusCode != http.StatusOK || body != "# Hi — there" {
		t.Fatalf("status %d, body %q", resp.StatusCode, body)
	}
	for header, want := range map[string]string{
		"Content-Type":            "text/markdown; charset=utf-8",
		"Content-Length":          strconv.Itoa(len("# Hi — there")),
		"X-Content-Type-Options":  "nosniff",
		"Content-Disposition":     "inline; filename=notes.md",
		"Content-Security-Policy": "",
	} {
		if got := resp.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	cache := regexp.MustCompile(`^private, max-age=(\d+)$`).FindStringSubmatch(resp.Header.Get("Cache-Control"))
	if cache == nil {
		t.Fatalf("Cache-Control = %q", resp.Header.Get("Cache-Control"))
	}
	if age, _ := strconv.Atoi(cache[1]); age < 290 || age > 300 {
		t.Errorf("max-age = %d, want what is left of five minutes", age)
	}

	// HEAD: the same headers, no body.
	resp, body = do(t, "HEAD", link, "", "", "")
	if resp.StatusCode != http.StatusOK || body != "" || resp.Header.Get("Content-Type") != "text/markdown; charset=utf-8" || resp.Header.Get("Content-Length") != strconv.Itoa(len("# Hi — there")) {
		t.Errorf("HEAD: status %d, body %q, headers %v", resp.StatusCode, body, resp.Header)
	}

	// A range, as a video player asks for one.
	req, _ := http.NewRequest("GET", link, nil)
	req.Header.Set("Range", "bytes=2-3")
	ranged, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer ranged.Body.Close()
	part := make([]byte, 8)
	n, _ := ranged.Body.Read(part)
	if ranged.StatusCode != http.StatusPartialContent || string(part[:n]) != "Hi" {
		t.Errorf("range: status %d, body %q", ranged.StatusCode, part[:n])
	}

	// The desktop window's origin may read it; the route takes no writes.
	resp, _ = do(t, "GET", link, "", "http://wails.localhost", "")
	if resp.Header.Get("Access-Control-Allow-Origin") != "http://wails.localhost" {
		t.Errorf("known origin: headers %v", resp.Header)
	}
	if resp, _ = do(t, "POST", link, "secret", "", "x"); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", resp.StatusCode)
	}
}

func TestAttachmentHeadersByType(t *testing.T) {
	const sandbox = "sandbox allow-scripts"
	cases := []struct {
		name, contentType, csp string
	}{
		{"page.html", "text/html; charset=utf-8", sandbox},
		{"logo.svg", "image/svg+xml", sandbox},
		{"feed.xml", "application/xml; charset=utf-8", sandbox},
		{"notes.txt", "text/plain; charset=utf-8", ""},
		{"data.json", "application/json; charset=utf-8", ""},
		{"conf.yaml", "application/yaml; charset=utf-8", ""},
		{"data.csv", "text/csv; charset=utf-8", ""},
		{"shot.png", "image/png", ""},
		{"doc.pdf", "application/pdf", ""},
		{"clip.mp4", "video/mp4", ""},
		{"blob.bin", "application/octet-stream", ""},
		{"no extension", "application/octet-stream", ""},
	}
	s := newAttachmentServer(t)
	for _, c := range cases {
		// The bytes say "HTML" whatever the name: the type must come from
		// the name alone, never from sniffing.
		_, link := s.attach(t, c.name, []byte("<html><script>alert(1)</script></html>"))
		resp, _ := do(t, "GET", link, "", "", "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", c.name, resp.StatusCode)
			continue
		}
		if got := resp.Header.Get("Content-Type"); got != c.contentType {
			t.Errorf("%s: Content-Type = %q, want %q", c.name, got, c.contentType)
		}
		if got := resp.Header.Get("Content-Security-Policy"); got != c.csp {
			t.Errorf("%s: Content-Security-Policy = %q, want %q", c.name, got, c.csp)
		}
		if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", c.name, got)
		}
	}
}

func TestAttachmentURLIsRefusedWithoutAGoodSignature(t *testing.T) {
	s := newAttachmentServer(t)
	id, link := s.attach(t, "a.txt", []byte("one"))
	other, _ := s.attach(t, "b.txt", []byte("two"))
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	exp, sig := parsed.Query().Get("exp"), parsed.Query().Get("sig")
	base := s.url + "/repos/" + s.repo + "/attachments/" + s.card + "/"
	future := time.Now().Add(time.Hour).Unix()
	past := time.Now().Add(-time.Second).Unix()

	// The test's own signing matches the server's, so the expired case
	// below fails for its date and nothing else.
	if resp, body := do(t, "GET", s.sign(s.card, id, future), "", "", ""); resp.StatusCode != http.StatusOK || body != "one" {
		t.Fatalf("a URL signed to the documented format: status %d, body %q", resp.StatusCode, body)
	}

	cases := []struct {
		name, url string
		status    int
	}{
		{"no query", base + id, http.StatusUnauthorized},
		{"no signature", base + id + "?exp=" + exp, http.StatusUnauthorized},
		{"no expiry", base + id + "?sig=" + sig, http.StatusUnauthorized},
		{"a later expiry", fmt.Sprintf("%s%s?exp=%d&sig=%s", base, id, future, sig), http.StatusUnauthorized},
		{"another attachment", base + other + "?exp=" + exp + "&sig=" + sig, http.StatusUnauthorized},
		{"a signature that isn't hex", base + id + "?exp=" + exp + "&sig=" + strings.Repeat("z", 64), http.StatusUnauthorized},
		{"a zeroed signature", base + id + "?exp=" + exp + "&sig=" + strings.Repeat("0", 64), http.StatusUnauthorized},
		{"another vault", strings.Replace(link, s.repo, "another-vault", 1), http.StatusUnauthorized},
		{"expired", s.sign(s.card, id, past), http.StatusUnauthorized},
		{"expired long ago", s.sign(s.card, id, 1), http.StatusUnauthorized},
		{"signed, but no such attachment", s.sign(s.card, "att-nope", future), http.StatusNotFound},
		{"signed, but no such card", s.sign("no-such-card", id, future), http.StatusNotFound},
		{"signed, but ids that climb out of the vault", s.sign("../../cards", "../"+s.card+".json", future), http.StatusNotFound},
	}
	for _, c := range cases {
		// A token doesn't help: this route never looks at one.
		resp, body := do(t, "GET", c.url, "secret", "", "")
		if resp.StatusCode != c.status {
			t.Errorf("%s: status %d, want %d", c.name, resp.StatusCode, c.status)
		}
		if body == "one" || strings.Contains(body, `"title"`) {
			t.Errorf("%s: the bytes were served", c.name)
		}
		if resp.Header.Get("Cache-Control") != "" {
			t.Errorf("%s: a refusal must not be cached (%q)", c.name, resp.Header.Get("Cache-Control"))
		}
	}
}

func TestAttachmentURLAfterTheFileIsGone(t *testing.T) {
	s := newAttachmentServer(t)
	id, link := s.attach(t, "a.txt", []byte("one"))
	kept, keptLink := s.attach(t, "b.txt", []byte("two"))

	// The record is there but its bytes are not (a sync still in flight).
	if err := os.Remove(filepath.Join(s.root, "attachments", s.card, kept)); err != nil {
		t.Fatal(err)
	}
	if resp, _ := do(t, "GET", keptLink, "", "", ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing bytes: status %d, want 404", resp.StatusCode)
	}

	// The attachment was deleted after its URL was handed out.
	if _, err := s.api.DeleteCardAttachment(s.card, id); err != nil {
		t.Fatal(err)
	}
	if resp, _ := do(t, "GET", link, "", "", ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("deleted attachment: status %d, want 404", resp.StatusCode)
	}
}

func TestWithCharset(t *testing.T) {
	cases := map[string]string{
		"text/plain":               "text/plain; charset=utf-8",
		"text/markdown":            "text/markdown; charset=utf-8",
		"text/html":                "text/html; charset=utf-8",
		"Text/CSV":                 "Text/CSV; charset=utf-8",
		"application/json":         "application/json; charset=utf-8",
		"application/xml":          "application/xml; charset=utf-8",
		"application/yaml":         "application/yaml; charset=utf-8",
		"application/javascript":   "application/javascript; charset=utf-8",
		"text/plain; charset=utf8": "text/plain; charset=utf8", // already says
		"image/png":                "image/png",
		"image/svg+xml":            "image/svg+xml",
		"application/pdf":          "application/pdf",
		"application/octet-stream": "application/octet-stream",
		"":                         "application/octet-stream",
	}
	for in, want := range cases {
		if got := withCharset(in); got != want {
			t.Errorf("withCharset(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsActiveContent(t *testing.T) {
	cases := map[string]bool{
		"text/html":                     true,
		"TEXT/HTML; charset=utf-8":      true,
		"application/xhtml+xml":         true,
		"image/svg+xml":                 true,
		"text/xml":                      true,
		"application/xml":               true,
		"application/atom+xml":          true,
		"application/rss+xml":           true,
		"application/vnd.ms-excel+xml":  false, // an office file, not a page
		"application/pdf":               false, // the sandbox breaks Chrome's viewer
		"image/png":                     false,
		"text/plain":                    false,
		"text/markdown":                 false,
		"application/json":              false,
		"video/mp4":                     false,
		"application/octet-stream":      false,
		"":                              false,
		"application/vnd.mozilla.xul+x": false,
	}
	for in, want := range cases {
		if got := isActiveContent(in); got != want {
			t.Errorf("isActiveContent(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestInlineDisposition(t *testing.T) {
	cases := map[string]string{
		"notes.md":             "inline; filename=notes.md",
		"my notes.md":          `inline; filename="my notes.md"`,
		`say "hi".txt`:         `inline; filename="say \"hi\".txt"`,
		"résumé.pdf":           "inline; filename*=utf-8''r%C3%A9sum%C3%A9.pdf",
		"../../etc/passwd":     "inline; filename=passwd",
		`C:\Users\x\photo.png`: "inline; filename=photo.png",
		"a\r\nSet-Cookie: x=1": `inline; filename*=utf-8''a%0D%0ASet-Cookie%3A%20x%3D1`,
		"":                     "inline",
		"folder/":              "inline",
	}
	for in, want := range cases {
		got := inlineDisposition(in)
		if got != want {
			t.Errorf("inlineDisposition(%q) = %q, want %q", in, got, want)
		}
		if strings.ContainsAny(got, "\r\n") {
			t.Errorf("inlineDisposition(%q) = %q: a header value must stay on one line", in, got)
		}
	}
}
