package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MaxAttachmentBytes caps one downloaded attachment: what the vault
// takes for an attachment added by hand (app.MaxAttachmentBytes; a test
// there holds the two together).
const MaxAttachmentBytes = 10 << 20

// maxListBytes caps Trello's answer when asked for a card's attachments.
const maxListBytes = 1 << 20

// trelloAPIHost is the only host a request is ever sent to.
const trelloAPIHost = "api.trello.com"

// Doer sends an HTTP request: an *http.Client, or a stand-in for one.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Access is how Trello is reached for what an export only links to: the
// user's API key and token, and the client to ask with. Without both a
// key and a token nothing is asked of Trello, which answers no one else,
// and every upload is kept as a link.
type Access struct {
	APIKey   string
	APIToken string
	// Client sends the requests; nil means NewClient's.
	Client Doer
}

func (a Access) authorised() bool { return a.APIKey != "" && a.APIToken != "" }

// NewClient is the client Trello is asked with: patient enough for a
// large file, and following a redirect only over https (Trello's API
// answers a download with one, to wherever the file is kept). Go drops
// the Authorization header when a redirect leaves Trello's domain, so
// the key and token go to Trello alone.
func NewClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Minute, CheckRedirect: httpsOnly}
}

func httpsOnly(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "https" {
		return errors.New("redirected away from https")
	}
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	return nil
}

// get asks Trello's API for a URL, signed with the user's key and token.
// A URL anywhere else, or not over https, is refused before anything is
// sent: an export is a file from anywhere, and what it links to must not
// be handed the user's credentials, nor fetched by the server at all.
func (a Access) get(rawURL string) (*http.Response, error) {
	if !a.authorised() {
		return nil, errors.New("no Trello API key and token")
	}
	target, err := url.Parse(rawURL)
	if err != nil || target.Scheme != "https" || !strings.EqualFold(target.Host, trelloAPIHost) {
		return nil, errors.New("not on Trello's API")
	}
	req, err := http.NewRequest(http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	// The download endpoint takes the key and token in this header only,
	// not in the query.
	req.Header.Set("Authorization", fmt.Sprintf(`OAuth oauth_consumer_key="%s", oauth_token="%s"`, a.APIKey, a.APIToken))
	client := a.Client
	if client == nil {
		client = NewClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("Trello answered %d", resp.StatusCode)
	}
	return resp, nil
}

// errTooLarge is a download over MaxAttachmentBytes.
var errTooLarge = fmt.Errorf("larger than %d MB", MaxAttachmentBytes>>20)

// downloaded is an upload's bytes, and the type Trello served them as.
type downloaded struct {
	data []byte
	mime string
}

// download fetches an upload from Trello. It fails, sending nothing,
// for a URL that isn't one of Trello's uploads.
func (a Access) download(att Attachment, trelloCardID string) (*downloaded, error) {
	target := downloadURL(att, trelloCardID)
	if target == "" {
		return nil, errors.New("not a file kept by Trello")
	}
	resp, err := a.get(target)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.ContentLength > MaxAttachmentBytes {
		return nil, errTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxAttachmentBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxAttachmentBytes {
		return nil, errTooLarge
	}
	mime, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";")
	return &downloaded{data: data, mime: strings.TrimSpace(mime)}, nil
}

// listAttachments asks Trello for a card's attachments: more than a card
// export's history tells (one carried over from a copied card is in no
// action).
func (a Access) listAttachments(trelloCardID string) ([]Attachment, error) {
	resp, err := a.get("https://" + trelloAPIHost + "/1/cards/" + url.PathEscape(trelloCardID) + "/attachments?fields=id,name,url,mimeType,isUpload")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var list []Attachment
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxListBytes)).Decode(&list); err != nil {
		return nil, fmt.Errorf("read Trello's list of attachments: %w", err)
	}
	return list, nil
}

// The hosts an upload's URL is on: Trello's site and API (as
// /1/cards/<card>/attachments/<attachment>/download/<name>), and the
// bucket older exports point straight into.
const (
	trelloSiteHost   = "trello.com"
	trelloBucketHost = "trello-attachments.s3.amazonaws.com"
)

// isUploadURL reports whether a URL is a file kept by Trello rather than
// a link to somewhere else.
func isUploadURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case trelloSiteHost, trelloAPIHost:
		return strings.HasPrefix(u.Path, "/1/cards/") && strings.Contains(u.Path, "/attachments/")
	case trelloBucketHost:
		return true
	}
	return false
}

// downloadURL is where on Trello's API an upload is fetched from, or ""
// for a URL that isn't one of Trello's uploads. The API's download
// endpoint is the one place that answers a key and token: the site's
// links answer only a signed-in browser, and the bucket's have expired.
func downloadURL(att Attachment, trelloCardID string) string {
	u, err := url.Parse(att.URL)
	if err != nil || !isUploadURL(att.URL) {
		return ""
	}
	if strings.EqualFold(u.Hostname(), trelloBucketHost) {
		if trelloCardID == "" || att.ID == "" {
			return ""
		}
		return fmt.Sprintf("https://%s/1/cards/%s/attachments/%s/download/%s",
			trelloAPIHost, url.PathEscape(trelloCardID), url.PathEscape(att.ID), url.PathEscape(att.Name))
	}
	return (&url.URL{Scheme: "https", Host: trelloAPIHost, Path: u.Path}).String()
}
