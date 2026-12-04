package app

// Signed attachment URLs.
//
// An <img src> carries no Authorization header, and a device's token is
// too long-lived to put in a URL (URLs get logged, screenshotted and
// pasted). So an attachment's bytes are fetched with a URL that names
// when it expires and carries an HMAC over what it points at:
//
//	/repos/<repo>/attachments/<card>/<attachment>?exp=<unix>&sig=<hex>
//	sig = HMAC-SHA256(secret, "<repo>|<card>|<attachment>|<exp>")
//
// The server's clock decides expiry. The secret is the machine's own,
// shared by every vault it serves, which is why the vault is signed too.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// attachmentURLLife bounds how long a leaked URL stays usable. Clients
// ask for a fresh one whenever they show an attachment.
const attachmentURLLife = 5 * time.Minute

// secretBytes is the size of the signing secret.
const secretBytes = 32

// urlSigner signs attachment URLs and checks them.
type urlSigner struct {
	secret []byte
	now    func() time.Time
}

// loadURLSigner reads the machine's signing secret (secret.key in the
// data folder's server zone, hex), making one on first use. Replacing
// the file only invalidates URLs already handed out.
func loadURLSigner(data datadir.Dir) (*urlSigner, error) {
	path, err := data.Server("secret.key")
	if err != nil {
		return nil, err
	}
	if raw, err := os.ReadFile(path); err == nil {
		if secret, err := hex.DecodeString(strings.TrimSpace(string(raw))); err == nil && len(secret) >= secretBytes {
			return &urlSigner{secret: secret, now: time.Now}, nil
		}
	}
	secret := make([]byte, secretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	if err := fsutil.WriteFileAtomic(path, []byte(hex.EncodeToString(secret)), 0o600); err != nil {
		return nil, err
	}
	return &urlSigner{secret: secret, now: time.Now}, nil
}

func (u *urlSigner) mac(repoID, cardID, attachmentID string, exp int64) []byte {
	mac := hmac.New(sha256.New, u.secret)
	fmt.Fprintf(mac, "%s|%s|%s|%d", repoID, cardID, attachmentID, exp)
	return mac.Sum(nil)
}

// url is a server-relative URL for the attachment, good for
// attachmentURLLife.
func (u *urlSigner) url(repoID, cardID, attachmentID string) string {
	return u.urlLasting(repoID, cardID, attachmentID, attachmentURLLife)
}

// urlLasting is url with a life of the caller's choosing.
func (u *urlSigner) urlLasting(repoID, cardID, attachmentID string, life time.Duration) string {
	exp := u.now().Add(life).Unix()
	return fmt.Sprintf("/repos/%s/attachments/%s/%s?exp=%d&sig=%s",
		url.PathEscape(repoID), url.PathEscape(cardID), url.PathEscape(attachmentID),
		exp, hex.EncodeToString(u.mac(repoID, cardID, attachmentID, exp)))
}

// check says when a URL's signature runs out, or refuses it. The
// signature is checked before the date, so only a URL this server signed
// learns that it has expired.
func (u *urlSigner) check(repoID, cardID, attachmentID, exp, sig string) (time.Time, error) {
	invalid := core.Errorf(core.ErrUnauthorized, "this attachment link isn't valid")
	until, err := strconv.ParseInt(exp, 10, 64)
	if err != nil {
		return time.Time{}, invalid
	}
	given, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(given, u.mac(repoID, cardID, attachmentID, until)) {
		return time.Time{}, invalid
	}
	expires := time.Unix(until, 0)
	if u.now().After(expires) {
		return time.Time{}, core.Errorf(core.ErrUnauthorized, "this attachment link has expired")
	}
	return expires, nil
}

// AttachmentFile is an attachment as a transport serves it.
type AttachmentFile struct {
	Path string // where the bytes are on this machine
	Name string
	Mime string
	// Expires is when the URL that asked for it stops working.
	Expires time.Time
}

// Attachment resolves the parts of a signed attachment URL to the file it
// points at. The signature is the caller's whole authority: a transport
// serves this without asking for a token.
func (s *Service) Attachment(repoID, cardID, attachmentID, exp, sig string) (*AttachmentFile, error) {
	expires, err := s.urls.check(repoID, cardID, attachmentID, exp, sig)
	if err != nil {
		return nil, err
	}
	v, err := s.vault(repoID)
	if err != nil {
		return nil, err
	}
	att, err := v.repo.GetCardAttachment(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	return &AttachmentFile{
		Path:    v.repo.AttachmentPath(cardID, attachmentID),
		Name:    att.Name,
		Mime:    repo.ServedMime(att),
		Expires: expires,
	}, nil
}
