package app

import (
	"context"
	"log/slog"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/capture"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
)

// Capturing a post: its address becomes a "Social Post" card holding the
// post's text, author and media, and, when asked, a slide in a deck bound
// to that card.
//
// There are two ways a post is read. The server reads it from the
// platform's public JSON (CreateCapture). When the platform refuses the
// server, the capture still lands: as a pending clip, a card holding the
// address and tagged clip-pending, with its slide already bound. It is
// completed later, by the server trying again (UpdateCaptureFromSource)
// or by the clipper extension, which reads the post in the user's own
// signed-in browser and sends what it found (UpdateCaptureFromClip). The
// extension also captures outright, with the same call the pending path
// ends in (CreateCaptureFromClip).
//
// The types here keep the camelCase names BRUV 1.0's clients sent, so
// the extension's payloads are unchanged.

// CaptureOptions say where a capture goes and what the user chose for
// it. An empty choice means what the vault's capture preferences say.
type CaptureOptions struct {
	// IncludeInDeck adds a slide for the card to the deck named by
	// DeckCardID and DeckBlockID.
	IncludeInDeck bool   `json:"includeInDeck"`
	DeckCardID    string `json:"deckCardID"`
	DeckBlockID   string `json:"deckBlockID"`
	// CategoryID files the card: "" leaves it unfiled, and "__deck__"
	// files it wherever the deck's card is filed.
	CategoryID string `json:"categoryID"`
	// Title replaces the title BRUV would give the card.
	Title string `json:"title,omitempty"`
	// VideoVariantID picks one of the video qualities a preview listed.
	VideoVariantID string `json:"videoVariantId,omitempty"`
	// VideoMode is fit, best, smallest, link or skip.
	VideoMode string `json:"videoMode,omitempty"`
	// ImageMode is all, first, link or skip.
	ImageMode string `json:"imageMode,omitempty"`
}

// CaptureResult says what a capture did.
type CaptureResult struct {
	CardID        string `json:"cardId"`
	SlideAppended bool   `json:"slideAppended"`
	Platform      string `json:"platform"`
	// Pending means the post couldn't be read: the card holds only its
	// address, and waits to be completed.
	Pending bool `json:"pending"`
	// PinFailed means the card was to be filed and wasn't: it is in the
	// vault, unfiled. PinError says why (the category takes other types,
	// or is gone).
	PinFailed bool   `json:"pinFailed,omitempty"`
	PinError  string `json:"pinError,omitempty"`
	// MediaNotes say, for the user, which media isn't stored in the card
	// and why (a video too large, kept as a link to the platform).
	MediaNotes []string `json:"mediaNotes"`
}

// ClipFile is a media file the clipper extension downloaded.
type ClipFile struct {
	Name string `json:"name"`
	// Base64 is the file's bytes.
	Base64 string                `json:"base64"`
	Kind   capture.ClipMediaKind `json:"kind"`
}

// ClipLink is media the extension kept as the platform's own link: what
// the user chose not to store, or a video it couldn't download.
type ClipLink struct {
	URL  string                `json:"url"`
	Kind capture.ClipMediaKind `json:"kind"`
}

// ClipSubmission is a post as the clipper extension read it: the clip,
// and its media already downloaded in the user's browser.
type ClipSubmission struct {
	Clip      capture.Clip `json:"clip"`
	Media     []ClipFile   `json:"media"`
	LinkMedia []ClipLink   `json:"linkMedia,omitempty"`
	// AvatarName and AvatarBase64 are the author's picture, if any.
	AvatarName   string `json:"avatarName,omitempty"`
	AvatarBase64 string `json:"avatarBase64,omitempty"`
	// JobID names this clip for the extension, which sends one again when
	// it never heard back. A new card is made once for each job id; sent
	// again, the clip is answered with what the first sending made.
	JobID string `json:"jobId,omitempty"`
}

// PendingCapture is a clip waiting to be completed.
type PendingCapture struct {
	CardID string `json:"cardId"`
	Title  string `json:"title"`
	// URL is the post's address; "" for a card that has lost its Source
	// block, which can't be completed.
	URL string `json:"url"`
	// Platform is "" when no platform claims the address any more.
	Platform string `json:"platform"`
}

// GetCapturePlatform returns the id of the platform a URL belongs to
// ("twitter", "reddit", "truthsocial", "youtube"), or "" when BRUV can't
// capture it. It asks nothing of the network.
func (a *RepoAPI) GetCapturePlatform(url string) string {
	return capture.Match(url)
}

// GetCapturePreview says what capturing a URL would do: the post's media
// with the video qualities on offer and their sizes, and whether the
// vault's preferences want the user asked first. It writes nothing.
func (a *RepoAPI) GetCapturePreview(ctx context.Context, url string) (*capture.CapturePreview, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, core.Errorf(core.ErrInvalid, "a capture needs a URL")
	}
	ctx, cancel := context.WithTimeout(ctx, capture.Timeout)
	defer cancel()
	clip, err := capture.Resolve(ctx, a.v.capture.fetcher(), url)
	return capture.NewPreview(url, clip, err, a.capturePrefs()), nil
}

// CreateCapture captures the post at a URL as a card, and as a slide if
// the options name a deck. A post the platform won't let the server read
// is kept as a pending clip rather than refused.
func (a *RepoAPI) CreateCapture(ctx context.Context, url string, options CaptureOptions) (*CaptureResult, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, core.Errorf(core.ErrInvalid, "a capture needs a URL")
	}
	platform := capture.Match(url)
	if platform == "" {
		return nil, core.Errorf(core.ErrInvalid, "BRUV can't capture posts from %s", url)
	}
	ctx, cancel := captureContext(ctx)
	defer cancel()

	clip, err := capture.Resolve(ctx, a.v.capture.fetcher(), url)
	if err != nil {
		slog.Warn("capture: couldn't read the post; keeping it as a pending clip", "platform", platform, "url", url, "err", err)
		pending := &capture.Clip{Platform: platform, CanonicalURL: url, EmbedVideo: capture.EmbedForURL(url)}
		result, card, err := a.ingestClip(ingest{clip: pending, options: options, pending: true})
		if err != nil {
			return nil, err
		}
		a.notifyPendingClip(card)
		return result, nil
	}
	// The choices are applied before anything is downloaded.
	capture.Apply(clip, choicesOf(options), a.capturePrefs())
	media, avatar := capture.Download(ctx, a.v.capture.fetcher(), clip)
	result, _, err := a.ingestClip(ingest{clip: clip, media: media, avatar: avatar, options: options})
	return result, err
}

// CreateCaptureFromClip captures a post the clipper extension read: the
// same card and slide as CreateCapture, from the clip and media it
// sends. The extension has applied the user's choices already, so the
// options' video and image modes are not read.
func (a *RepoAPI) CreateCaptureFromClip(submission ClipSubmission, options CaptureOptions) (*CaptureResult, error) {
	in, err := submitted(submission)
	if err != nil {
		return nil, err
	}
	in.options = options
	create := func() (*CaptureResult, error) {
		result, _, err := a.ingestClip(in)
		return result, err
	}
	if job := strings.TrimSpace(submission.JobID); job != "" {
		return a.v.capture.perJob(job, create)
	}
	return create()
}

// UpdateCaptureFromSource completes a pending clip by reading its post
// again from the server. It fails when the platform still refuses: the
// card is left pending, as it was.
func (a *RepoAPI) UpdateCaptureFromSource(ctx context.Context, cardID string) (*CaptureResult, error) {
	card, release, err := a.claimPendingClip(cardID)
	if err != nil {
		return nil, err
	}
	defer release()
	url := capture.SourceURL(card)
	if url == "" {
		return nil, core.Errorf(core.ErrInvalid, "this card has no Source address to capture from")
	}
	ctx, cancel := captureContext(ctx)
	defer cancel()
	clip, err := capture.Resolve(ctx, a.v.capture.fetcher(), url)
	if err != nil {
		slog.Warn("capture: couldn't read the post again", "url", url, "err", err)
		return nil, core.Errorf(core.ErrUnavailable, "the platform still won't let BRUV read this post: %v", err)
	}
	if clip == nil {
		return nil, core.Errorf(core.ErrInvalid, "BRUV can't capture posts from %s", url)
	}
	// Nobody is asked this time: the vault's preferences decide.
	capture.Apply(clip, capture.Choices{}, a.capturePrefs())
	media, avatar := capture.Download(ctx, a.v.capture.fetcher(), clip)
	result, _, err := a.ingestClip(ingest{cardID: cardID, clip: clip, media: media, avatar: avatar})
	return result, err
}

// UpdateCaptureFromClip completes a pending clip with what the clipper
// extension read. The card's blocks are filled in place, so the slide
// bound to them shows the post without being added again.
func (a *RepoAPI) UpdateCaptureFromClip(cardID string, submission ClipSubmission) (*CaptureResult, error) {
	in, err := submitted(submission)
	if err != nil {
		return nil, err
	}
	_, release, err := a.claimPendingClip(cardID)
	if err != nil {
		return nil, err
	}
	defer release()
	in.cardID = cardID
	result, _, err := a.ingestClip(in)
	return result, err
}

// ListPendingCaptures returns the clips waiting to be completed, the
// most recently changed first.
func (a *RepoAPI) ListPendingCaptures() ([]PendingCapture, error) {
	ids, err := a.v.index.ListCardIDsByTag(capture.PendingTag)
	if err != nil {
		return nil, err
	}
	pending := make([]PendingCapture, 0, len(ids))
	for _, id := range ids {
		card, err := a.v.repo.GetCard(id)
		if err != nil || !capture.IsPending(card) {
			continue // the index is ahead of a sync, or behind an edit
		}
		url := capture.SourceURL(card)
		pending = append(pending, PendingCapture{CardID: card.ID, Title: card.Title, URL: url, Platform: capture.Match(url)})
	}
	return pending, nil
}

// claimPendingClip is the pending clip with this id, held so nothing
// else fills it meanwhile. Only a clip still pending can be completed,
// and only once at a time: otherwise the extension in two browsers, or a
// second click, would store its media twice.
func (a *RepoAPI) claimPendingClip(cardID string) (*core.Card, func(), error) {
	if cardID == "" {
		return nil, nil, core.Errorf(core.ErrInvalid, "which clip to complete wasn't said")
	}
	release, ok := a.v.capture.claim(cardID)
	if !ok {
		return nil, nil, core.Errorf(core.ErrConflict, "this clip is already being completed")
	}
	card, err := a.v.repo.GetCard(cardID)
	if err != nil {
		release()
		return nil, nil, err
	}
	if !capture.IsPending(card) {
		release()
		return nil, nil, core.Errorf(core.ErrConflict, "this clip was already completed")
	}
	return card, release, nil
}

// captureContext is the time one capture has. It is the capture's own:
// a client that hangs up doesn't leave a card half made.
func captureContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), capture.Timeout)
}

func choicesOf(options CaptureOptions) capture.Choices {
	return capture.Choices{VideoVariantID: options.VideoVariantID, VideoMode: options.VideoMode, ImageMode: options.ImageMode}
}

// notifyPendingClip tells the user a clip is waiting for the extension.
func (a *RepoAPI) notifyPendingClip(card *core.Card) {
	if a.v.capture.notify == nil {
		return
	}
	a.v.capture.notify(notify.Request{
		Title:     "Clip waiting for desktop capture",
		Body:      card.Title,
		Source:    sourceCapture,
		RepoID:    a.v.repo.Manifest.ID,
		CardID:    card.ID,
		CardTitle: card.Title,
		Channels:  []notify.Channel{notify.ChannelInApp},
	})
}
