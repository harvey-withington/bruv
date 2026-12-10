package app

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/capture"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
	"github.com/harvey-withington/bruv/app/internal/slides"
)

// The post the capture tests read, and where the platform keeps it.
const (
	tweetURL      = "https://x.com/a/status/20"
	tweetEndpoint = "https://cdn.syndication.twimg.com/tweet-result?id=20&token=6dq1a2xwd93"
	tweetJSON     = `{"user":{"name":"A Person","screen_name":"a","profile_image_url_https":"https://pbs.twimg.com/face_normal.jpg"},
		"text":"Hello there","created_at":"2023-11-16T13:47:00.000Z",
		"mediaDetails":[{"type":"photo","media_url_https":"https://pbs.twimg.com/media/p.jpg"}]}`
)

// internet answers for the platforms, by address: no test reaches them.
// An address with no answer is refused, as a platform refuses a server.
type internet map[string]string

func (i internet) RoundTrip(req *http.Request) (*http.Response, error) {
	body, found := i[req.URL.String()]
	status := http.StatusOK
	if !found {
		status = http.StatusForbidden
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

// capturing has the vault's captures fetch from the answers given. The
// map can be added to afterwards.
func (f *fixture) capturing(answers internet) internet {
	if answers == nil {
		answers = internet{}
	}
	f.api.v.capture.client = capture.NewClientWith(&http.Client{Transport: answers})
	return answers
}

// theTweet is an internet on which the tweet can be read, with its
// picture and its author's.
func theTweet() internet {
	return internet{
		tweetEndpoint: tweetJSON,
		"https://pbs.twimg.com/media/p.jpg?name=large": "picture",
		"https://pbs.twimg.com/face_400x400.jpg":       "face",
	}
}

// deckCard is a card filed in a category, holding an empty slide deck
// with the id "deck".
func (f *fixture) deckCard(t *testing.T, categoryID string) string {
	t.Helper()
	id := f.card(t, "Show", categoryID)
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: &[]core.Block{
		{ID: "notes", Type: core.BlockText, Label: "Notes", Value: "not a deck"},
		{ID: "deck", Type: core.BlockSlideDeck, Label: "Deck", Value: map[string]any{"slides": []any{}}},
	}}))(t)
	return id
}

// deckSlides is the slides of a card's deck.
func (f *fixture) deckSlides(t *testing.T, cardID string) []map[string]any {
	t.Helper()
	card := must(f.api.GetCard(cardID))(t).Card
	for _, block := range card.Blocks {
		if block.ID != "deck" {
			continue
		}
		deck, _ := block.Value.(map[string]any)
		items, _ := deck["slides"].([]any)
		out := []map[string]any{}
		for _, item := range items {
			slide, _ := item.(map[string]any)
			out = append(out, slide)
		}
		return out
	}
	t.Fatalf("card %s has no deck", cardID)
	return nil
}

func blockOf(t *testing.T, card core.Card, key string) core.Block {
	t.Helper()
	for _, block := range card.Blocks {
		if block.Key == key {
			return block
		}
	}
	t.Fatalf("the card has no %q block: %+v", key, card.Blocks)
	return core.Block{}
}

// firstPicture is the address of the first item of a media block, "" when it has none.
func firstPicture(block core.Block) string {
	items, _ := block.Value.([]any)
	if len(items) == 0 {
		return ""
	}
	item, _ := items[0].(map[string]any)
	url, _ := item["url"].(string)
	return url
}

func attachmentNames(card core.Card) []string {
	names := []string{}
	for _, file := range card.FileAttachments {
		names = append(names, file.Name)
	}
	return names
}

func TestCapturingAPostMakesACardWithItsMediaFiledAndOnASlide(t *testing.T) {
	f := newFixture(t)
	f.capturing(theTweet())
	deck := f.deckCard(t, f.todo)

	if got := f.api.GetCapturePlatform(tweetURL); got != "twitter" {
		t.Fatalf("platform = %q", got)
	}
	result := must(f.api.CreateCapture(context.Background(), " "+tweetURL+" ", CaptureOptions{
		IncludeInDeck: true, DeckCardID: deck, DeckBlockID: "deck", CategoryID: capture.PinWithDeck,
	}))(t)
	if result.Pending || !result.SlideAppended || result.PinFailed || result.Platform != "twitter" || result.MediaNotes == nil || len(result.MediaNotes) != 0 {
		t.Fatalf("result = %+v", result)
	}

	detail := must(f.api.GetCard(result.CardID))(t)
	card := detail.Card
	if card.Title != "@a: Hello there" || !slices.Equal(card.Tags, []string{"twitter"}) || !slices.Equal(detail.CategoryIDs, []string{f.todo}) {
		t.Errorf("card %q tagged %v filed in %v", card.Title, card.Tags, detail.CategoryIDs)
	}
	same(t, attachmentNames(card), "twitter-1.jpg", "twitter-avatar.jpg")
	// The card holds its media itself: its blocks name its attachments.
	picture := slides.AttachmentRef(card.ID, card.FileAttachments[0].ID)
	if got := firstPicture(blockOf(t, card, "media")); got != picture {
		t.Errorf("media = %v, want %v", got, picture)
	}
	if got := firstPicture(blockOf(t, card, "avatar")); got != slides.AttachmentRef(card.ID, card.FileAttachments[1].ID) {
		t.Errorf("avatar = %v", got)
	}
	if blockOf(t, card, "text").Value != "Hello there" || blockOf(t, card, "date").Value != "Nov 16, 2023" || capture.SourceURL(&card) != tweetURL {
		t.Errorf("blocks = %+v", card.Blocks)
	}
	// It is a Social Post, a type the vault made for it.
	types := must(f.api.ListCardTypes())(t)
	if i := slices.IndexFunc(types, func(info core.CardTypeInfo) bool { return info.ID == card.Type }); i < 0 || types[i].Label != "Social Post" {
		t.Errorf("card type %q is not the Social Post type", card.Type)
	}

	// The slide is bound to the card, field for field.
	shown := f.deckSlides(t, deck)
	if len(shown) != 1 || shown[0]["cardId"] != card.ID || shown[0]["contentTypeId"] != "post" || shown[0]["templateId"] != "auto" || shown[0]["id"] == "" {
		t.Fatalf("slides = %v", shown)
	}
	bindings, _ := shown[0]["bindings"].(map[string]any)
	if bindings["text"] != blockOf(t, card, "text").ID || bindings["media"] != blockOf(t, card, "media").ID || len(bindings) != len(card.Blocks) {
		t.Errorf("bindings = %v", bindings)
	}
	if values, _ := shown[0]["values"].(map[string]any); values["platform"] != "twitter" {
		t.Errorf("values = %v", shown[0]["values"])
	}

	// A second capture makes a second card of the same type, not a second type.
	again := must(f.api.CreateCapture(context.Background(), tweetURL, CaptureOptions{}))(t)
	if other := must(f.api.GetCard(again.CardID))(t); other.Card.Type != card.Type || len(other.CategoryIDs) != 0 || again.SlideAppended {
		t.Errorf("a second capture: type %q filed in %v", other.Card.Type, other.CategoryIDs)
	}
}

func TestACaptureFollowsTheVaultsPreferencesAndItsOwnChoices(t *testing.T) {
	f := newFixture(t)
	f.capturing(theTweet())
	f.topics()

	prefs := must(f.api.GetCapturePrefs())(t)
	if prefs != repo.DefaultCapturePrefs() {
		t.Fatalf("a new vault's preferences = %+v", prefs)
	}
	prefs.ImageMode, prefs.VideoBudgetMB = repo.ImageModeSkip, 0
	saved := must(f.api.UpdateCapturePrefs(prefs))(t)
	if saved.ImageMode != repo.ImageModeSkip || saved.VideoBudgetMB != 50 || must(f.api.GetCapturePrefs())(t) != saved {
		t.Errorf("saved = %+v", saved)
	}
	same(t, f.topics(), TopicRepoPrefsChanged)

	skipped := must(f.api.CreateCapture(context.Background(), tweetURL, CaptureOptions{}))(t)
	same(t, attachmentNames(must(f.api.GetCard(skipped.CardID))(t).Card), "twitter-avatar.jpg")
	// This capture's own choice beats the vault's; a picture that is only
	// linked is not stored.
	linked := must(f.api.CreateCapture(context.Background(), tweetURL, CaptureOptions{ImageMode: repo.ImageModeLink, Title: "  Mine  "}))(t)
	card := must(f.api.GetCard(linked.CardID))(t).Card
	same(t, attachmentNames(card), "twitter-avatar.jpg")
	if got := firstPicture(blockOf(t, card, "media")); got != "https://pbs.twimg.com/media/p.jpg?name=large" || card.Title != "Mine" {
		t.Errorf("media = %v, title = %q", got, card.Title)
	}

	for name, bad := range map[string]repo.CapturePrefs{
		"a made-up video mode": {VideoMode: "biggest"},
		"a made-up image mode": {ImageMode: "some"},
		"a made-up ask mode":   {AskMode: "sometimes"},
		"a negative budget":    {VideoBudgetMB: -1},
		"an absurd threshold":  {Triggers: repo.CaptureTriggers{VideoOverMB: maxCaptureMB + 1}},
		"a negative gallery":   {Triggers: repo.CaptureTriggers{GalleryOverCount: -1}},
	} {
		if _, err := f.api.UpdateCapturePrefs(bad); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	if must(f.api.GetCapturePrefs())(t) != saved {
		t.Error("a refused change was saved")
	}
}

func TestAPostThePlatformRefusesWaitsAsAPendingClip(t *testing.T) {
	f := newFixture(t)
	web := f.capturing(nil)
	deck := f.deckCard(t, f.todo)

	preview := must(f.api.GetCapturePreview(context.Background(), tweetURL))(t)
	if !preview.Supported || !preview.Blocked || !preview.ShouldAsk || !slices.Equal(preview.AskReasons, []string{capture.AskBlocked}) {
		t.Errorf("preview = %+v", preview)
	}
	if pending := must(f.api.ListPendingCaptures())(t); pending == nil || len(pending) != 0 {
		t.Fatalf("a preview wrote something: %#v", pending)
	}

	result := must(f.api.CreateCapture(context.Background(), tweetURL, CaptureOptions{
		IncludeInDeck: true, DeckCardID: deck, DeckBlockID: "deck", CategoryID: f.done,
	}))(t)
	if !result.Pending || !result.SlideAppended || result.PinFailed {
		t.Fatalf("result = %+v", result)
	}
	detail := must(f.api.GetCard(result.CardID))(t)
	if detail.Card.Title != "twitter: "+tweetURL || !slices.Equal(detail.Card.Tags, []string{"twitter", capture.PendingTag}) || !slices.Equal(detail.CategoryIDs, []string{f.done}) {
		t.Errorf("pending card %q tagged %v in %v", detail.Card.Title, detail.Card.Tags, detail.CategoryIDs)
	}
	pending := must(f.api.ListPendingCaptures())(t)
	if len(pending) != 1 || pending[0] != (PendingCapture{CardID: result.CardID, Title: detail.Card.Title, URL: tweetURL, Platform: "twitter"}) {
		t.Errorf("pending = %+v", pending)
	}
	// The user is told a clip is waiting.
	notes := must(f.svc.Server().ListNotifications())(t)
	if len(notes) != 1 || notes[0].Source != sourceCapture || notes[0].CardID != result.CardID || notes[0].RepoID != f.repoID {
		t.Errorf("notifications = %+v", notes)
	}
	slide := f.deckSlides(t, deck)[0]
	textBlock := blockOf(t, detail.Card, "text").ID
	if slide["bindings"].(map[string]any)["text"] != textBlock {
		t.Errorf("the pending clip's slide isn't bound to its card: %v", slide)
	}

	// Trying again while the platform still refuses leaves it as it was.
	_, err := f.api.UpdateCaptureFromSource(context.Background(), result.CardID)
	wantCode(t, err, core.ErrUnavailable)
	if !capture.IsPending(&must(f.api.GetCard(result.CardID))(t).Card) {
		t.Fatal("a failed retry completed the clip")
	}

	// Once the platform answers, the same card is filled in place.
	for address, body := range theTweet() {
		web[address] = body
	}
	done := must(f.api.UpdateCaptureFromSource(context.Background(), result.CardID))(t)
	if done.Pending || done.CardID != result.CardID || done.SlideAppended {
		t.Errorf("completed = %+v", done)
	}
	card := must(f.api.GetCard(result.CardID))(t).Card
	if card.Title != "@a: Hello there" || !slices.Equal(card.Tags, []string{"twitter"}) || blockOf(t, card, "text").ID != textBlock || blockOf(t, card, "text").Value != "Hello there" {
		t.Errorf("completed card %q tagged %v", card.Title, card.Tags)
	}
	same(t, attachmentNames(card), "twitter-1.jpg", "twitter-avatar.jpg")
	if len(f.deckSlides(t, deck)) != 1 || len(must(f.api.ListPendingCaptures())(t)) != 0 {
		t.Error("completing a clip added a slide, or left it pending")
	}
	// Only a clip still pending can be completed.
	_, err = f.api.UpdateCaptureFromSource(context.Background(), result.CardID)
	wantCode(t, err, core.ErrConflict)
	_, err = f.api.UpdateCaptureFromClip(result.CardID, ClipSubmission{Clip: capture.Clip{Platform: "twitter"}})
	wantCode(t, err, core.ErrConflict)
}

func TestAYouTubeLinkThatCannotBeReadStillPlays(t *testing.T) {
	f := newFixture(t)
	f.capturing(nil)
	result := must(f.api.CreateCapture(context.Background(), "https://youtu.be/dQw4w9WgXcQ", CaptureOptions{}))(t)
	card := must(f.api.GetCard(result.CardID))(t).Card
	if !result.Pending || !capture.IsPending(&card) {
		t.Fatalf("result = %+v", result)
	}
	deck := f.deckCard(t, f.todo)
	must(f.api.CreateDeckSlide(deck, "deck", capture.SlideFor(card.ID, &capture.Clip{Platform: "youtube", EmbedVideo: capture.EmbedForURL("https://youtu.be/dQw4w9WgXcQ")}, nil)))(t)
	if values := f.deckSlides(t, deck)[0]["values"].(map[string]any); values["video"] != "embed://youtube/dQw4w9WgXcQ" {
		t.Errorf("values = %v", values)
	}
}

func TestTheClipperExtensionCapturesAndCompletesWithWhatItRead(t *testing.T) {
	f := newFixture(t)
	f.capturing(nil)
	submission := ClipSubmission{
		Clip: capture.Clip{Platform: "reddit", CanonicalURL: "https://www.reddit.com/r/pics/comments/x/y/", Author: "u/snapper", Handle: "r/pics", Text: "Two pictures"},
		Media: []ClipFile{
			{Name: "C:\\Users\\me\\one.png", Base64: b64("one"), Kind: capture.MediaImage},
			{Name: "two.png", Base64: b64("two"), Kind: "sticker"},
			{Name: "", Base64: b64("nameless")},
		},
		LinkMedia: []ClipLink{
			{URL: "https://v.redd.it/x/DASH_720.mp4", Kind: capture.MediaVideo},
			{URL: "javascript:alert(1)", Kind: capture.MediaImage},
		},
		AvatarName: "face.jpg", AvatarBase64: b64("face"),
	}
	result := must(f.api.CreateCaptureFromClip(submission, CaptureOptions{CategoryID: f.done}))(t)
	detail := must(f.api.GetCard(result.CardID))(t)
	card := detail.Card
	if result.Pending || result.Platform != "reddit" || card.Title != "r/pics: Two pictures" || !slices.Equal(detail.CategoryIDs, []string{f.done}) {
		t.Fatalf("result = %+v, card %q in %v", result, card.Title, detail.CategoryIDs)
	}
	same(t, attachmentNames(card), "one.png", "two.png", "face.jpg")
	if gallery, _ := blockOf(t, card, "media").Value.([]any); len(gallery) != 2 || blockOf(t, card, "media").Type != core.BlockMedia {
		t.Errorf("media = %v", blockOf(t, card, "media").Value)
	}
	if video, _ := blockOf(t, card, "video").Value.([]any); len(video) != 1 || video[0].(map[string]any)["url"] != "https://v.redd.it/x/DASH_720.mp4" {
		t.Errorf("video = %v", blockOf(t, card, "video").Value)
	}

	// The same clip sent again under its job id (the answer was lost on
	// the way) is the same card, not another.
	named := submission
	named.JobID = "job-1"
	first := must(f.api.CreateCaptureFromClip(named, CaptureOptions{}))(t)
	again := must(f.api.CreateCaptureFromClip(named, CaptureOptions{}))(t)
	named.JobID = "job-2"
	other := must(f.api.CreateCaptureFromClip(named, CaptureOptions{}))(t)
	if again.CardID != first.CardID || other.CardID == first.CardID {
		t.Errorf("sent again: %s then %s; another job: %s", first.CardID, again.CardID, other.CardID)
	}
	// One that failed is forgotten, so sending it again tries again.
	bad := ClipSubmission{JobID: "job-3"}
	if _, err := f.api.CreateCaptureFromClip(bad, CaptureOptions{}); err == nil {
		t.Error("a clip with no platform was taken")
	}
	bad.Clip = submission.Clip
	if retried := must(f.api.CreateCaptureFromClip(bad, CaptureOptions{}))(t); retried.CardID == "" {
		t.Error("a job that failed couldn't be sent again")
	}

	// A category that takes other types leaves the card unfiled, and says so.
	must(f.api.UpdateCategory(f.todo, CategoryEdit{AcceptedTypes: ptr([]string{"task"})}))(t)
	bounced := must(f.api.CreateCaptureFromClip(submission, CaptureOptions{CategoryID: f.todo}))(t)
	if !bounced.PinFailed || bounced.PinError == "" || len(must(f.api.GetCard(bounced.CardID))(t).CategoryIDs) != 0 {
		t.Errorf("bounced = %+v", bounced)
	}
	gone := must(f.api.CreateCaptureFromClip(submission, CaptureOptions{CategoryID: "no-such-category"}))(t)
	if !gone.PinFailed || gone.CardID == "" {
		t.Errorf("a category that is gone: %+v", gone)
	}

	// The extension completes a clip the server couldn't read.
	waiting := must(f.api.CreateCapture(context.Background(), "https://www.reddit.com/r/pics/comments/x/y/", CaptureOptions{}))(t)
	own := must(f.api.UpdateCard(waiting.CardID, core.CardEdit{Title: ptr("Look at these")}))(t)
	if !capture.IsPending(own) {
		t.Fatal("the capture wasn't left pending")
	}
	done := must(f.api.UpdateCaptureFromClip(waiting.CardID, submission))(t)
	completed := must(f.api.GetCard(waiting.CardID))(t).Card
	// A title the user gave the card is theirs to keep.
	if done.Pending || completed.Title != "Look at these" || capture.IsPending(&completed) || blockOf(t, completed, "author").Value != "u/snapper" {
		t.Errorf("completed = %+v, card %q tagged %v", done, completed.Title, completed.Tags)
	}
	same(t, attachmentNames(completed), "one.png", "two.png", "face.jpg")

	for name, bad := range map[string]ClipSubmission{
		"no platform":   {Clip: capture.Clip{Text: "x"}},
		"broken base64": {Clip: capture.Clip{Platform: "reddit"}, Media: []ClipFile{{Name: "a.png", Base64: "!!!"}}},
		"broken avatar": {Clip: capture.Clip{Platform: "reddit"}, AvatarName: "a.png", AvatarBase64: "!!!"},
	} {
		if _, err := f.api.CreateCaptureFromClip(bad, CaptureOptions{}); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestACaptureRefusesWhatItCannotDo(t *testing.T) {
	f := newFixture(t)
	f.capturing(nil)
	_, err := f.api.CreateCapture(context.Background(), "  ", CaptureOptions{})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateCapture(context.Background(), "https://example.com/post/1", CaptureOptions{})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.GetCapturePreview(context.Background(), "")
	wantCode(t, err, core.ErrInvalid)
	if p := must(f.api.GetCapturePreview(context.Background(), "https://example.com/post/1"))(t); p.Supported || !slices.Equal(p.AskReasons, []string{capture.AskUnsupported}) {
		t.Errorf("an address nobody captures: %+v", p)
	}
	if f.api.GetCapturePlatform("https://example.com/post/1") != "" {
		t.Error("an address nobody captures has a platform")
	}

	_, err = f.api.UpdateCaptureFromSource(context.Background(), "")
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCaptureFromSource(context.Background(), "no-such-card")
	wantCode(t, err, core.ErrNotFound)
	plain := f.card(t, "Not a clip", f.todo)
	_, err = f.api.UpdateCaptureFromSource(context.Background(), plain)
	wantCode(t, err, core.ErrConflict)
	// A clip that has lost its address can't be read again.
	lost := must(f.api.UpdateCard(f.card(t, "Lost", ""), core.CardEdit{Tags: &[]string{capture.PendingTag}}))(t)
	_, err = f.api.UpdateCaptureFromSource(context.Background(), lost.ID)
	wantCode(t, err, core.ErrInvalid)
	if pending := must(f.api.ListPendingCaptures())(t); len(pending) != 1 || pending[0].URL != "" || pending[0].Platform != "" {
		t.Errorf("pending = %+v", pending)
	}
	// One clip is completed by one caller at a time.
	release, claimed := f.api.v.capture.claim(lost.ID)
	if !claimed {
		t.Fatal("a free clip couldn't be claimed")
	}
	_, err = f.api.UpdateCaptureFromClip(lost.ID, ClipSubmission{Clip: capture.Clip{Platform: "reddit"}})
	wantCode(t, err, core.ErrConflict)
	release()
	must(f.api.UpdateCaptureFromClip(lost.ID, ClipSubmission{Clip: capture.Clip{Platform: "reddit", Text: "Found"}}))(t)
}

func TestSlideTemplatePreferencesAreTheVaults(t *testing.T) {
	f := newFixture(t)
	f.topics()
	if prefs := must(f.api.GetSlideTemplatePrefs())(t); len(prefs.Order) != 0 || len(prefs.URLOverrides) != 0 {
		t.Fatalf("a new vault's preferences = %+v", prefs)
	}
	want := repo.TemplatePrefs{Order: []string{"post-x", "post-plain"}, URLOverrides: map[string]string{"post-x": `^https://x\.com/`}}
	must(f.api.UpdateSlideTemplatePrefs(want))(t)
	same(t, f.topics(), TopicRepoPrefsChanged)
	if got := must(f.api.GetSlideTemplatePrefs())(t); !slices.Equal(got.Order, want.Order) || got.URLOverrides["post-x"] != want.URLOverrides["post-x"] {
		t.Errorf("saved = %+v", got)
	}
	for name, bad := range map[string]repo.TemplatePrefs{
		"a blank template":       {Order: []string{" "}},
		"a pattern for no one":   {URLOverrides: map[string]string{"": "x"}},
		"a pattern without end":  {URLOverrides: map[string]string{"post-x": strings.Repeat("x", maxURLHintLength+1)}},
		"more than a vault has":  {Order: slices.Repeat([]string{"t"}, maxSlideTemplatePrefs+1)},
		"a name without an end":  {Order: []string{strings.Repeat("t", maxTemplateIDLength+1)}},
		"a long name's override": {URLOverrides: map[string]string{strings.Repeat("t", maxTemplateIDLength+1): "x"}},
	} {
		if _, err := f.api.UpdateSlideTemplatePrefs(bad); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestASlideIsAddedToADeckWithoutSendingTheDeck(t *testing.T) {
	f := newFixture(t)
	deck := f.deckCard(t, f.todo)
	f.topics()

	must(f.api.CreateDeckSlide(deck, "deck", slides.Slide{ContentTypeID: "quote", Values: map[string]string{"quote": "Hello", "author": "Me", "colour": "red"}}))(t)
	card := must(f.api.CreateDeckSlide(deck, "deck", slides.Slide{ContentTypeID: "title", Values: map[string]string{"title": "Second"}}))(t)
	if !slices.Contains(f.topics(), TopicCardUpdated) || card.ID != deck {
		t.Error("adding a slide didn't say the card changed")
	}
	shown := f.deckSlides(t, deck)
	if len(shown) != 2 || shown[0]["id"] == "" || shown[0]["id"] == shown[1]["id"] || shown[1]["contentTypeId"] != "title" {
		t.Fatalf("slides = %v", shown)
	}
	// Only the fields a quote has are kept.
	if values := shown[0]["values"].(map[string]any); values["quote"] != "Hello" || values["author"] != "Me" || values["colour"] != nil {
		t.Errorf("values = %v", values)
	}
	if got := f.latest(t); got.Action != string(core.ActivityUpdatedField) || got.Field != "Deck" {
		t.Errorf("activity = %+v", got)
	}

	_, err := f.api.CreateDeckSlide(deck, "notes", slides.Slide{ContentTypeID: "title"})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateDeckSlide(deck, "no-such-block", slides.Slide{ContentTypeID: "title"})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateDeckSlide("no-such-card", "deck", slides.Slide{ContentTypeID: "title"})
	wantCode(t, err, core.ErrNotFound)
}

func TestPresentingIsHeldInMemoryAndToldToEveryone(t *testing.T) {
	f := newFixture(t)
	deck := f.deckCard(t, f.todo)
	f.topics()

	if state := must(f.api.GetDeckLiveState(deck, "deck"))(t); state != (slides.DeckLiveState{}) {
		t.Errorf("a deck nobody presented is at %+v", state)
	}
	state := slides.DeckLiveState{CurrentIndex: 2, VideoSeq: 1, VideoAction: "play"}
	ok(t, f.api.UpdateDeckLiveState(deck, "deck", state))
	evs := f.events()
	if len(evs) != 1 || evs[0].Topic != TopicDeckLive || evs[0].Payload != (DeckLive{CardID: deck, BlockID: "deck", State: state}) {
		t.Errorf("events = %+v", evs)
	}
	if got := must(f.api.GetDeckLiveState(deck, "deck"))(t); got != state {
		t.Errorf("live = %+v", got)
	}
	// Moving to another slide is not an edit of the card.
	if slidesNow := f.deckSlides(t, deck); len(slidesNow) != 0 {
		t.Errorf("the card changed: %v", slidesNow)
	}
	wantCode(t, f.api.UpdateDeckLiveState(deck, "deck", slides.DeckLiveState{CurrentIndex: -1}), core.ErrInvalid)
	wantCode(t, f.api.UpdateDeckLiveState(deck, "notes", state), core.ErrInvalid)
	wantCode(t, f.api.UpdateDeckLiveState("no-such-card", "deck", state), core.ErrNotFound)
	_, err := f.api.GetDeckLiveState(deck, "no-such-block")
	wantCode(t, err, core.ErrNotFound)
	same(t, f.topics())

	if list := must(f.api.ListPresentingCards())(t); list == nil || len(list) != 0 {
		t.Fatalf("presenting = %#v, want an empty list, not null", list)
	}
	ok(t, f.api.UpdatePresenting(deck, true))
	ok(t, f.api.UpdatePresenting(deck, true))
	evs = f.events()
	if len(evs) != 1 || evs[0].Topic != TopicPresentingChanged || evs[0].Payload != (PresentingChanged{CardID: deck, Active: true}) {
		t.Errorf("events = %+v", evs)
	}
	same(t, must(f.api.ListPresentingCards())(t), deck)
	wantCode(t, f.api.UpdatePresenting("no-such-card", true), core.ErrNotFound)
	ok(t, f.api.UpdatePresenting("no-such-card", false))

	// A card deleted while presenting is forgotten the next time anyone asks.
	ok(t, f.api.DeleteCard(deck))
	f.topics()
	same(t, must(f.api.ListPresentingCards())(t))
	evs = f.events()
	if len(evs) != 1 || evs[0].Payload != (PresentingChanged{CardID: deck, Active: false}) {
		t.Errorf("events = %+v", evs)
	}
}

func TestTheOutputPageShowsADeckOnlyWhileItIsPresented(t *testing.T) {
	f := newFixture(t)
	now := time.Unix(1_800_000_000, 0)
	f.svc.urls.now = func() time.Time { return now }
	f.capturing(theTweet())
	deck := f.deckCard(t, f.todo)
	captured := must(f.api.CreateCapture(context.Background(), tweetURL, CaptureOptions{IncludeInDeck: true, DeckCardID: deck, DeckBlockID: "deck"}))(t)
	must(f.api.UpdateSlideTemplatePrefs(repo.TemplatePrefs{Order: []string{"post-x"}}))(t)

	link := must(f.api.GetPresentURL(deck))(t)
	parsed, err := url.Parse(link)
	if err != nil || parsed.Path != "/present/"+f.repoID+"/"+deck {
		t.Fatalf("link = %q (%v)", link, err)
	}
	exp, sig := parsed.Query().Get("exp"), parsed.Query().Get("sig")
	_, err = f.api.GetPresentURL("no-such-card")
	wantCode(t, err, core.ErrNotFound)

	// With the output off the page waits, and is told nothing.
	waiting := must(f.svc.PresentOutput(f.repoID, deck, exp, sig))(t)
	if waiting.Presenting || waiting.Blocks != nil || waiting.TemplatePrefs != nil {
		t.Fatalf("an output that is off = %+v", waiting)
	}

	ok(t, f.api.UpdateDeckLiveState(deck, "deck", slides.DeckLiveState{CurrentIndex: 0, ImageFull: true}))
	ok(t, f.api.UpdatePresenting(deck, true))
	out := must(f.svc.PresentOutput(f.repoID, deck, exp, sig))(t)
	if !out.Presenting || len(out.Blocks) != 1 || out.Blocks[0].ID != "deck" || out.TemplatePrefs == nil || !slices.Equal(out.TemplatePrefs.Order, []string{"post-x"}) {
		t.Fatalf("output = %+v", out)
	}
	value := out.Blocks[0].Value
	if value["currentIndex"] != 0 || value["imageFull"] != true {
		t.Errorf("live = %v", value)
	}
	values := value["slides"].([]any)[0].(map[string]any)["values"].(map[string]any)
	if values["text"] != "Hello there" || values["author"] != "A Person" || values["platform"] != "twitter" {
		t.Errorf("values = %v", values)
	}
	// The picture is a link the page can fetch without a token, for as
	// long as the page's own link works.
	media, err := url.Parse(values["media"].(string))
	card := must(f.api.GetCard(captured.CardID))(t).Card
	if err != nil || media.Path != "/repos/"+f.repoID+"/attachments/"+card.ID+"/"+card.FileAttachments[0].ID {
		t.Fatalf("media = %v", values["media"])
	}
	now = now.Add(presentURLLife - time.Minute)
	file, err := f.svc.Attachment(f.repoID, card.ID, card.FileAttachments[0].ID, media.Query().Get("exp"), media.Query().Get("sig"))
	if err != nil || file == nil {
		t.Errorf("the picture's link stopped working before the page's: %v", err)
	}

	// A link this server didn't sign, or one that ran out, shows nothing.
	other := f.card(t, "Other", f.todo)
	for name, try := range map[string][4]string{
		"another card":   {f.repoID, other, exp, sig},
		"another vault":  {"other-vault", deck, exp, sig},
		"a later expiry": {f.repoID, deck, "9999999999", sig},
		"no expiry":      {f.repoID, deck, "", sig},
		"a bad sig":      {f.repoID, deck, exp, strings.Repeat("0", 64)},
		"not hex":        {f.repoID, deck, exp, "zz"},
	} {
		if _, err := f.svc.PresentOutput(try[0], try[1], try[2], try[3]); core.CodeOf(err) != core.ErrUnauthorized {
			t.Errorf("%s: %v", name, err)
		}
	}
	now = now.Add(2 * time.Minute)
	_, err = f.svc.PresentOutput(f.repoID, deck, exp, sig)
	wantCode(t, err, core.ErrUnauthorized)
}
