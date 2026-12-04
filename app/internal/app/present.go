package app

// The output page of a presentation.
//
// The page is opened where no token can be sent (a browser source in
// OBS), so, like an attachment, its data is fetched with a signed URL:
//
//	/present/<repo>/<card>?exp=<unix>&sig=<hex>        the page
//	/present-data/<repo>/<card>?exp=<unix>&sig=<hex>   what it shows
//	sig = HMAC-SHA256(secret, "present|<repo>|<card>|<exp>")
//
// The page itself is the same for everyone and says nothing; the data is
// what the signature guards. The link is long-lived because it sits in a
// scene's settings for a whole show, so it is not the only guard: the
// data is served only while the presenter has the card's output switched
// on (RepoAPI.UpdatePresenting).

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
	"github.com/harvey-withington/bruv-2.0/app/internal/slides"
)

// presentURLLife is how long an output page's link works: a show's
// length and then some. The links to attachments in what it shows last
// as long, so a video doesn't stop mid-show.
const presentURLLife = 12 * time.Hour

func (u *urlSigner) presentMAC(repoID, cardID string, exp int64) []byte {
	mac := hmac.New(sha256.New, u.secret)
	fmt.Fprintf(mac, "present|%s|%s|%d", repoID, cardID, exp)
	return mac.Sum(nil)
}

// presentURL is a server-relative URL for the card's output page, good
// for presentURLLife.
func (u *urlSigner) presentURL(repoID, cardID string) string {
	exp := u.now().Add(presentURLLife).Unix()
	return fmt.Sprintf("/present/%s/%s?exp=%d&sig=%s",
		url.PathEscape(repoID), url.PathEscape(cardID), exp, hex.EncodeToString(u.presentMAC(repoID, cardID, exp)))
}

// checkPresent refuses an output page's link that this server didn't
// sign, or that has run out.
func (u *urlSigner) checkPresent(repoID, cardID, exp, sig string) error {
	invalid := core.Errorf(core.ErrUnauthorized, "this presentation link isn't valid")
	until, err := strconv.ParseInt(exp, 10, 64)
	if err != nil {
		return invalid
	}
	given, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(given, u.presentMAC(repoID, cardID, until)) {
		return invalid
	}
	if u.now().After(time.Unix(until, 0)) {
		return core.Errorf(core.ErrUnauthorized, "this presentation link has expired")
	}
	return nil
}

// PresentOutput is what an output page shows.
type PresentOutput struct {
	// Presenting is false while the card's output is switched off; the
	// page then waits, and nothing else is sent.
	Presenting bool `json:"presenting"`
	// Blocks are the card's slide decks, ready to show: bound fields
	// read from their cards, attachments as links, and the live state
	// laid over each deck's value.
	Blocks []slides.OutputDeck `json:"blocks,omitempty"`
	// TemplatePrefs are the vault's, so the page picks the templates the
	// app would.
	TemplatePrefs *repo.TemplatePrefs `json:"templatePrefs,omitempty"`
}

// PresentOutput resolves the parts of a signed output page URL to what
// the page shows. The signature is the caller's whole authority: a
// transport serves this without asking for a token.
func (s *Service) PresentOutput(repoID, cardID, exp, sig string) (*PresentOutput, error) {
	if err := s.urls.checkPresent(repoID, cardID, exp, sig); err != nil {
		return nil, err
	}
	v, err := s.vault(repoID)
	if err != nil {
		return nil, err
	}
	// Before the card is looked for: with the output off, a link says
	// the same whether or not its card still exists.
	if !v.stage.Presenting(cardID) {
		return &PresentOutput{}, nil
	}
	card, err := v.repo.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	out := &PresentOutput{Presenting: true}
	out.Blocks = slides.Output(card, slides.Source{
		Card: func(id string) (*core.Card, bool) {
			bound, err := v.repo.GetCard(id)
			return bound, err == nil
		},
		Live: func(blockID string) (slides.DeckLiveState, bool) { return v.stage.Live(cardID, blockID) },
		AttachmentURL: func(ownerID, attachmentID string) (string, bool) {
			if _, err := v.repo.GetCardAttachment(ownerID, attachmentID); err != nil {
				return "", false
			}
			return s.urls.urlLasting(repoID, ownerID, attachmentID, presentURLLife), true
		},
	})
	if prefs, err := v.repo.GetTemplatePrefs(); err == nil {
		out.TemplatePrefs = &prefs
	}
	return out, nil
}
