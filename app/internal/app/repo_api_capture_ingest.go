package app

import (
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/capture"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/slides"
)

// ingest is a clip on its way into the vault, whoever read it.
type ingest struct {
	// cardID is the pending clip to complete; "" makes a new card.
	cardID string
	clip   *capture.Clip
	media  []capture.File
	avatar *capture.File
	// options are read for a new card only: a card being completed was
	// filed, and given its slide, when it was captured.
	options CaptureOptions
	// pending keeps only the address: the post couldn't be read.
	pending bool
}

// submitted is what the clipper extension sent, checked and decoded.
func submitted(submission ClipSubmission) (ingest, error) {
	clip := submission.Clip
	if strings.TrimSpace(clip.Platform) == "" {
		return ingest{}, core.Errorf(core.ErrInvalid, "a clip needs its platform")
	}
	in := ingest{clip: &clip}
	for _, file := range submission.Media {
		if file.Name == "" || file.Base64 == "" {
			continue
		}
		decoded, err := clipFile(file.Name, file.Base64, file.Kind)
		if err != nil {
			return ingest{}, err
		}
		in.media = append(in.media, decoded)
	}
	// Linked media goes after the stored: a choice covers every item of
	// a kind, so a gallery is never interleaved.
	for _, link := range submission.LinkMedia {
		if !isWebURL(link.URL) {
			continue
		}
		in.media = append(in.media, capture.File{Kind: mediaKind(link.Kind), Link: link.URL})
	}
	if submission.AvatarName != "" && submission.AvatarBase64 != "" {
		avatar, err := clipFile(submission.AvatarName, submission.AvatarBase64, capture.MediaImage)
		if err != nil {
			return ingest{}, err
		}
		in.avatar = &avatar
	}
	return in, nil
}

// mediaKind is a kind as sent, with anything that isn't a video taken
// for a picture.
func mediaKind(kind capture.ClipMediaKind) capture.ClipMediaKind {
	if kind == capture.MediaVideo {
		return capture.MediaVideo
	}
	return capture.MediaImage
}

func isWebURL(address string) bool {
	return strings.HasPrefix(address, "https://") || strings.HasPrefix(address, "http://")
}

// clipFile decodes one file the extension sent, refusing one over what a
// capture stores before decoding it.
func clipFile(name, encoded string, kind capture.ClipMediaKind) (capture.File, error) {
	name, err := attachmentName(name)
	if err != nil {
		return capture.File{}, err
	}
	tooLarge := core.Errorf(core.ErrInvalid, "a captured file can be at most %d MB", capture.MaxMediaBytes>>20)
	if base64.StdEncoding.DecodedLen(len(encoded)) > capture.MaxMediaBytes+2 { // +2: padding
		return capture.File{}, tooLarge
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return capture.File{}, core.Errorf(core.ErrInvalid, "the captured file %s isn't valid base64", name)
	}
	if len(data) > capture.MaxMediaBytes {
		return capture.File{}, tooLarge
	}
	return capture.File{Kind: mediaKind(kind), Name: name, Data: data}, nil
}

// ingestClip writes a clip into the vault: the card (a new one, or the
// pending clip being completed), its media as attachments, its blocks
// and tags, then, for a new card, where it is filed and its slide.
func (a *RepoAPI) ingestClip(in ingest) (*CaptureResult, *core.Card, error) {
	completing := in.cardID != ""
	cardID := in.cardID
	if !completing {
		title := strings.TrimSpace(in.options.Title)
		if title == "" {
			title = capture.Title(in.clip)
		}
		created, err := a.v.repo.CreateCard(a.socialPostType(), title)
		if err != nil {
			return nil, nil, err
		}
		cardID = created.ID
	}

	stored, notes := a.storeMedia(cardID, in)

	// One write of the card as it is now: storing the media can take a
	// while, and an edit saved meanwhile must survive.
	var before core.Card
	var bindings map[string]string
	card, err := a.v.repo.MutateCard(cardID, func(card *core.Card) error {
		before = *card
		before.Blocks = append([]core.Block(nil), card.Blocks...)
		bindings = capture.Fill(card, in.clip, stored, in.pending, completing)
		return nil
	})
	if err != nil {
		if !completing {
			// A card with nothing in it is no use to anyone.
			_ = a.v.repo.DeleteCard(cardID)
		}
		return nil, nil, err
	}

	result := &CaptureResult{CardID: cardID, Platform: in.clip.Platform, Pending: in.pending, MediaNotes: notes}
	if completing {
		a.logEdit(&before, card)
	} else {
		result.PinFailed, result.PinError = a.fileCapture(cardID, in.options)
		a.logActivity(core.ActivityCreated, "", card.ID, card.Title, "")
	}
	a.shareTags(card)
	if err := a.cardWritten(card); err != nil {
		return nil, nil, err
	}

	if !completing && in.options.IncludeInDeck && in.options.DeckCardID != "" && in.options.DeckBlockID != "" {
		slide := capture.SlideFor(cardID, in.clip, bindings)
		if _, err := a.CreateDeckSlide(in.options.DeckCardID, in.options.DeckBlockID, slide); err != nil {
			// The card is in the vault. Failing the capture now would have
			// the user capture it again, and get a second card; the result
			// says the slide wasn't added instead.
			slog.Warn("capture: couldn't add the slide", "card", cardID, "deck", in.options.DeckCardID, "err", err)
		} else {
			result.SlideAppended = true
		}
	}
	return result, card, nil
}

// socialPostType is the id of the card type captured cards get, made on
// first use. A capture never fails over it: without the type the card is
// untyped.
func (a *RepoAPI) socialPostType() string {
	cardType, template := capture.SocialPostType()
	id, err := a.v.types.FindOrCreateType(cardType, template)
	if err != nil {
		slog.Warn("capture: couldn't make the Social Post card type; the card is left untyped", "err", err)
		return ""
	}
	return id
}

// storeMedia attaches the clip's files to the card and returns what its
// blocks should point at, with the notes about media that isn't stored.
// A file that can't be attached is left out; the clip still lands.
func (a *RepoAPI) storeMedia(cardID string, in ingest) (capture.Stored, []string) {
	var stored capture.Stored
	notes := []string{}
	for _, file := range in.media {
		ref := file.Link
		if ref == "" {
			ref = a.attachClipFile(cardID, file)
		}
		if ref == "" {
			continue
		}
		if file.Note != "" {
			notes = append(notes, file.Note)
		}
		if file.Kind != capture.MediaVideo {
			stored.Images = append(stored.Images, ref)
		} else if stored.Video == "" {
			stored.Video = ref // a card shows one video
		}
	}
	if in.avatar != nil {
		stored.Avatar = a.attachClipFile(cardID, *in.avatar)
	}
	return stored, notes
}

// attachClipFile stores one file as an attachment of the card and
// returns the reference a block holds for it, or "" if it couldn't be
// stored. These bytes didn't arrive as an upload, so the upload's size
// limit isn't theirs: capture has its own (capture.MaxMediaBytes).
func (a *RepoAPI) attachClipFile(cardID string, file capture.File) string {
	card, err := a.v.repo.CreateCardAttachment(cardID, file.Name, file.Data)
	if err != nil || len(card.FileAttachments) == 0 {
		slog.Warn("capture: couldn't store a file", "card", cardID, "name", file.Name, "err", err)
		return ""
	}
	// The repo adds an attachment at the end of the card's list.
	return slides.AttachmentRef(cardID, card.FileAttachments[len(card.FileAttachments)-1].ID)
}

// fileCapture files a new capture where its options say, and reports a
// card that was to be filed and wasn't. That never fails the capture:
// the card is in the vault, unfiled, where it can be found. But it is
// said, because the user chose where it should go.
func (a *RepoAPI) fileCapture(cardID string, options CaptureOptions) (failed bool, reason string) {
	var targets []string
	switch {
	case options.CategoryID == "":
		return false, ""
	case options.CategoryID != capture.PinWithDeck:
		targets = []string{options.CategoryID}
	case options.DeckCardID == "":
		return false, "" // nothing to follow: unfiled, as asked
	default:
		pins, err := a.v.repo.ListCardPins(options.DeckCardID)
		if err != nil {
			return true, userMessage(err)
		}
		targets = categoryIDs(pins)
		if len(targets) == 0 {
			return true, "the deck's card isn't filed anywhere"
		}
	}
	a.v.write.Lock()
	defer a.v.write.Unlock()
	landed := false
	for _, categoryID := range targets {
		if err := a.place(cardID, "", categoryID, ""); err != nil {
			slog.Warn("capture: couldn't file the card", "card", cardID, "category", categoryID, "err", err)
			if reason == "" {
				reason = userMessage(err)
			}
			continue
		}
		landed = true
	}
	if landed {
		return false, ""
	}
	return true, reason
}

// userMessage is an error as the user may be told it: its own words when
// it was written for them, and no more than that otherwise.
func userMessage(err error) string {
	var forUser *core.Error
	if errors.As(err, &forUser) {
		return forUser.Message
	}
	return "BRUV hit a problem filing the card"
}
