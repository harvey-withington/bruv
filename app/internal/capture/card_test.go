package capture

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
	"github.com/harvey-withington/bruv/app/internal/slides"
)

const mb = 1 << 20

// post is a clip with three pictures and a video offered at 10, 40 and
// 200 MB.
func post() *Clip {
	return &Clip{
		Platform:     "twitter",
		CanonicalURL: "https://x.com/a/status/20",
		Author:       "A Person",
		Handle:       "@a",
		Text:         "Hello   there,\nworld",
		PublishedAt:  "2023-11-16T13:47:00.000Z",
		Media: []ClipMedia{
			{URL: "https://cdn.example.com/1.jpg", Kind: MediaImage},
			{
				URL: "https://cdn.example.com/40.mp4", Kind: MediaVideo, EstBytes: 40 * mb,
				Variants: []ClipMediaVariant{
					{ID: "low", URL: "https://cdn.example.com/10.mp4", EstBytes: 10 * mb},
					{ID: "mid", URL: "https://cdn.example.com/40.mp4", EstBytes: 40 * mb},
					{ID: "high", URL: "https://cdn.example.com/200.mp4", EstBytes: 200 * mb},
				},
			},
			{URL: "https://cdn.example.com/2.jpg", Kind: MediaImage},
			{URL: "https://cdn.example.com/3.jpg", Kind: MediaImage},
		},
	}
}

// taken is a clip's media as "kind address", with "(link)" on what is
// linked rather than stored.
func taken(clip *Clip) []string {
	out := []string{}
	for _, m := range clip.Media {
		line := string(m.Kind) + " " + strings.TrimPrefix(m.URL, "https://cdn.example.com/")
		if m.LinkOnly {
			line += " (link)"
		}
		out = append(out, line)
	}
	return out
}

func TestTheUsersChoicesDecideWhatIsTaken(t *testing.T) {
	prefs := func(change func(*repo.CapturePrefs)) repo.CapturePrefs {
		p := repo.DefaultCapturePrefs()
		if change != nil {
			change(&p)
		}
		return p
	}
	for name, c := range map[string]struct {
		choices Choices
		prefs   repo.CapturePrefs
		want    []string
	}{
		"a fresh vault takes the richest video in its budget": {
			prefs: prefs(nil), want: []string{"image 1.jpg", "video 40.mp4", "image 2.jpg", "image 3.jpg"}},
		"best": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.VideoMode = repo.VideoModeBest }),
			want:  []string{"image 1.jpg", "video 200.mp4", "image 2.jpg", "image 3.jpg"}},
		"smallest": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.VideoMode = repo.VideoModeSmallest }),
			want:  []string{"image 1.jpg", "video 10.mp4", "image 2.jpg", "image 3.jpg"}},
		"nothing fits the budget, so the smallest is linked": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.VideoBudgetMB = 5 }),
			want:  []string{"image 1.jpg", "video 10.mp4 (link)", "image 2.jpg", "image 3.jpg"}},
		"linked by preference": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.VideoMode = repo.VideoModeLink }),
			want:  []string{"image 1.jpg", "video 40.mp4 (link)", "image 2.jpg", "image 3.jpg"}},
		"no video, first picture only": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.VideoMode, p.ImageMode = repo.VideoModeSkip, repo.ImageModeFirst }),
			want:  []string{"image 1.jpg"}},
		"pictures linked": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.ImageMode = repo.ImageModeLink }),
			want:  []string{"image 1.jpg (link)", "video 40.mp4", "image 2.jpg (link)", "image 3.jpg (link)"}},
		"no pictures": {
			prefs: prefs(func(p *repo.CapturePrefs) { p.ImageMode = repo.ImageModeSkip }), want: []string{"video 40.mp4"}},
		"this capture's own mode beats the vault's": {
			choices: Choices{VideoMode: repo.VideoModeBest, ImageMode: repo.ImageModeSkip},
			prefs:   prefs(func(p *repo.CapturePrefs) { p.VideoMode = repo.VideoModeSkip }),
			want:    []string{"video 200.mp4"}},
		"a variant asked for is stored, whatever its size and the vault's mode": {
			choices: Choices{VideoVariantID: "high"},
			prefs:   prefs(func(p *repo.CapturePrefs) { p.VideoMode, p.VideoBudgetMB = repo.VideoModeLink, 5 }),
			want:    []string{"image 1.jpg", "video 200.mp4", "image 2.jpg", "image 3.jpg"}},
		"a variant that isn't there falls back to the vault's": {
			choices: Choices{VideoVariantID: "8k"}, prefs: prefs(nil),
			want: []string{"image 1.jpg", "video 40.mp4", "image 2.jpg", "image 3.jpg"}},
	} {
		clip := post()
		Apply(clip, c.choices, c.prefs)
		if got := taken(clip); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, c.want)
		}
	}

	// What isn't stored says why, in the user's own numbers.
	over := post()
	Apply(over, Choices{}, prefs(func(p *repo.CapturePrefs) { p.VideoBudgetMB = 5 }))
	if note := over.Media[1].Note; !strings.Contains(note, "~10 MB") || !strings.Contains(note, "your 5 MB capture budget") {
		t.Errorf("note = %q", note)
	}
	linked := post()
	Apply(linked, Choices{VideoMode: repo.VideoModeLink}, prefs(nil))
	if linked.Media[1].Note != noteVideoLinkedByChoice {
		t.Errorf("note = %q", linked.Media[1].Note)
	}
	// A video the platform offers one way is taken as it is.
	plain := &Clip{Media: []ClipMedia{{URL: "https://cdn.example.com/v.mp4", Kind: MediaVideo}}}
	Apply(plain, Choices{}, prefs(func(p *repo.CapturePrefs) { p.VideoBudgetMB = 1 }))
	if got := taken(plain); !reflect.DeepEqual(got, []string{"video v.mp4"}) {
		t.Errorf("a video with no variants: %v", got)
	}
	// A size nobody knows counts as fitting.
	unknown := ClipMedia{Kind: MediaVideo, Variants: []ClipMediaVariant{{ID: "a", EstBytes: 10 * mb}, {ID: "b"}}}
	if got := DefaultVariantID(unknown, prefs(func(p *repo.CapturePrefs) { p.VideoBudgetMB = 1 })); got != "b" {
		t.Errorf("default variant = %q", got)
	}
	if got := DefaultVariantID(ClipMedia{Kind: MediaVideo}, prefs(nil)); got != "" {
		t.Errorf("default variant of none = %q", got)
	}
}

func TestMediaIsFetchedIntoFilesAndWhatFailsIsLinkedOrLeftOut(t *testing.T) {
	client, _ := answering(map[string]answer{
		"https://cdn.example.com/1.png":      {contentType: "image/png", body: "one"},
		"https://cdn.example.com/3.jpg":      {body: "three"},
		"https://cdn.example.com/ok.mp4":     {contentType: "video/webm", body: "film"},
		"https://cdn.example.com/broken.mp4": {status: http.StatusForbidden},
		"https://cdn.example.com/avatar":     {contentType: "image/webp", body: "face"},
	})
	clip := &Clip{
		Platform:  "reddit",
		AvatarURL: "https://cdn.example.com/avatar",
		Media: []ClipMedia{
			{URL: "https://cdn.example.com/1.png", Kind: MediaImage},
			{URL: "https://cdn.example.com/gone.jpg", Kind: MediaImage},
			{URL: "", Kind: MediaImage},
			{URL: "https://cdn.example.com/3.jpg", Kind: MediaImage},
			{URL: "https://cdn.example.com/ok.mp4", Kind: MediaVideo},
			{URL: "https://cdn.example.com/broken.mp4", Kind: MediaVideo},
			{URL: "https://cdn.example.com/huge.mp4", Kind: MediaVideo, LinkOnly: true, Note: "too big"},
		},
	}
	media, avatar := Download(context.Background(), client, clip)
	want := []File{
		{Kind: MediaImage, Name: "reddit-1.png", Data: []byte("one")},
		{Kind: MediaImage, Name: "reddit-2.jpg", Data: []byte("three")},
		{Kind: MediaVideo, Name: "reddit-3.webm", Data: []byte("film")},
		{Kind: MediaVideo, Link: "https://cdn.example.com/broken.mp4", Note: noteVideoNotStored},
		{Kind: MediaVideo, Link: "https://cdn.example.com/huge.mp4", Note: "too big"},
	}
	if !reflect.DeepEqual(media, want) {
		t.Errorf("media =\n%+v\nwant\n%+v", media, want)
	}
	if avatar == nil || avatar.Name != "reddit-avatar.webp" || string(avatar.Data) != "face" {
		t.Errorf("avatar = %+v", avatar)
	}
	// An avatar that can't be fetched is done without.
	clip.AvatarURL = "https://cdn.example.com/no-face"
	if _, avatar := Download(context.Background(), client, &Clip{Platform: "reddit", AvatarURL: clip.AvatarURL}); avatar != nil {
		t.Errorf("a missing avatar = %+v", avatar)
	}
	if got := extensionFor("", MediaVideo); got != "mp4" {
		t.Errorf("a video of no type = %q", got)
	}
}

// laid is a card's blocks as "key type", in order.
func laid(card *core.Card) []string {
	out := []string{}
	for _, block := range card.Blocks {
		out = append(out, block.Key+" "+block.Type)
	}
	return out
}

func value(t *testing.T, card *core.Card, key string) any {
	t.Helper()
	for _, block := range card.Blocks {
		if block.Key == key {
			return block.Value
		}
	}
	t.Fatalf("the card has no %q block", key)
	return nil
}

func TestAClipIsLaidOutAsACardsBlocks(t *testing.T) {
	card := &core.Card{Title: "x", Tags: []string{"mine"}, Blocks: []core.Block{{ID: "old", Type: core.BlockText, Value: "gone"}}}
	stored := Stored{Images: []string{"attachment://1"}, Video: "attachment://v", Avatar: "attachment://a"}
	bindings := Fill(card, post(), stored, false, false)

	want := []string{"author text", "handle text", "avatar media", "text text", "media media", "video media", "date text", "url url"}
	if got := laid(card); !reflect.DeepEqual(got, want) {
		t.Fatalf("blocks = %v, want %v", got, want)
	}
	for _, block := range card.Blocks {
		if bindings[block.Key] != block.ID || !strings.HasPrefix(block.ID, "blk-") {
			t.Errorf("%s is bound to %q, its block is %q", block.Key, bindings[block.Key], block.ID)
		}
	}
	if got := value(t, card, "date"); got != "Nov 16, 2023" {
		t.Errorf("date = %v", got)
	}
	// One picture is a media block with one item, as a gallery is with several.
	if items, _ := value(t, card, "media").([]any); len(items) != 1 || items[0].(map[string]any)["url"] != "attachment://1" {
		t.Errorf("media = %v", items)
	}
	video, _ := value(t, card, "video").([]any)
	if item, _ := video[0].(map[string]any); len(video) != 1 || item["url"] != "attachment://v" || item["mime"] != "video/mp4" || item["id"] == "" {
		t.Errorf("video = %v", video)
	}
	if !reflect.DeepEqual(card.Tags, []string{"mine", "twitter"}) || IsPending(card) || SourceURL(card) != "https://x.com/a/status/20" {
		t.Errorf("tags %v, source %q", card.Tags, SourceURL(card))
	}

	// Several pictures are one gallery; an embed plays with nothing stored;
	// what the post doesn't have gets no block.
	gallery := &core.Card{}
	Fill(gallery, &Clip{Platform: "youtube", CanonicalURL: "https://www.youtube.com/watch?v=abc", Text: "T", EmbedVideo: &EmbedVideo{Provider: "youtube", ID: "abc"}},
		Stored{Images: []string{"attachment://1", "attachment://2"}}, false, false)
	if got, want := laid(gallery), []string{"text text", "media media", "video media", "url url"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("blocks = %v, want %v", got, want)
	}
	if items, _ := value(t, gallery, "media").([]any); len(items) != 2 {
		t.Errorf("gallery = %v", items)
	}
	if items, _ := value(t, gallery, "video").([]any); items[0].(map[string]any)["url"] != "embed://youtube/abc" {
		t.Errorf("embed = %v", items)
	}
}

func TestAPendingClipIsCompletedInPlace(t *testing.T) {
	waiting := &Clip{Platform: "twitter", CanonicalURL: "https://x.com/a/status/20"}
	card := &core.Card{Title: Title(waiting)}
	first := Fill(card, waiting, Stored{}, true, false)

	// Every block is there from the start, empty but for the address.
	want := []string{"author text", "handle text", "avatar media", "text text", "media media", "video media", "date text", "url url"}
	if got := laid(card); !reflect.DeepEqual(got, want) {
		t.Fatalf("blocks = %v, want %v", got, want)
	}
	if card.Title != "twitter: https://x.com/a/status/20" || !IsPending(card) || SourceURL(card) != "https://x.com/a/status/20" || value(t, card, "text") != "" {
		t.Errorf("pending card: %q %v", card.Title, card.Tags)
	}

	card.Blocks = append(card.Blocks, core.Block{ID: "own", Type: core.BlockText, Label: "My note", Value: "keep"})
	second := Fill(card, post(), Stored{Images: []string{"attachment://1", "attachment://2"}}, false, true)

	// The same blocks under the same ids, so a slide bound to them holds.
	if !reflect.DeepEqual(first, map[string]string{
		"author": second["author"], "handle": second["handle"], "avatar": first["avatar"], "text": second["text"],
		"media": second["media"], "video": first["video"], "date": second["date"], "url": second["url"],
	}) {
		t.Errorf("the blocks moved: %v then %v", first, second)
	}
	if card.Title != "@a: Hello there, world" || IsPending(card) || !reflect.DeepEqual(card.Tags, []string{"twitter"}) {
		t.Errorf("completed card: %q %v", card.Title, card.Tags)
	}
	if value(t, card, "author") != "A Person" || len(card.Blocks) != 9 || card.Blocks[8].Value != "keep" {
		t.Errorf("blocks = %+v", card.Blocks)
	}
	if items, _ := value(t, card, "media").([]any); len(items) != 2 {
		t.Errorf("media = %v", value(t, card, "media"))
	}

	// A title the user gave it is theirs.
	renamed := &core.Card{Title: "Read this later", Tags: []string{PendingTag}}
	Fill(renamed, post(), Stored{}, false, true)
	if renamed.Title != "Read this later" || IsPending(renamed) {
		t.Errorf("renamed card: %q %v", renamed.Title, renamed.Tags)
	}
}

func TestACardsTitleSaysWhoAndHowItStarts(t *testing.T) {
	long := strings.Repeat("é", 70)
	for want, clip := range map[string]*Clip{
		"@a: Hello there, world":                    post(),
		"A Person: Hi":                              {Author: "A Person", Text: "Hi"},
		"reddit: https://redd.it/abc":               {Platform: "reddit", CanonicalURL: "https://redd.it/abc"},
		"reddit":                                    {Platform: "reddit"},
		"@a: " + strings.Repeat("é", 60) + "…":      {Handle: "@a", Text: long},
		"@a: one two":                               {Handle: "@a", Text: " one\n\n two "},
		"youtube: https://www.youtube.com/watch?v=": {Platform: "youtube", CanonicalURL: "https://www.youtube.com/watch?v="},
	} {
		if got := Title(clip); got != want {
			t.Errorf("Title = %q, want %q", got, want)
		}
	}
	if SourceURL(&core.Card{Blocks: []core.Block{{Key: "url", Value: " https://e.com/a "}}}) != "https://e.com/a" || SourceURL(&core.Card{}) != "" {
		t.Error("a card's source address")
	}
	if displayDate("yesterday") != "" || displayDate("") != "" {
		t.Error("something that isn't a time was shown as a date")
	}
}

func TestACapturedCardGetsItsTypeAndItsSlide(t *testing.T) {
	cardType, blocks := SocialPostType()
	if cardType.Label != "Social Post" || len(blocks) != 8 || blocks[0].ID != "tpl-author" || blocks[7].Key != "url" {
		t.Errorf("type %+v with %d blocks", cardType, len(blocks))
	}
	bindings := map[string]string{"text": "blk-1"}
	slide := SlideFor("card-1", &Clip{Platform: "youtube", EmbedVideo: &EmbedVideo{Provider: "youtube", ID: "abc"}}, bindings)
	want := slides.Slide{
		ContentTypeID: slides.PostContentType, TemplateID: "auto", CardID: "card-1",
		Values: map[string]string{"platform": "youtube", "video": "embed://youtube/abc"}, Bindings: bindings,
	}
	if !reflect.DeepEqual(slide, want) {
		t.Errorf("slide = %+v", slide)
	}
	if plain := SlideFor("card-1", post(), nil); !reflect.DeepEqual(plain.Values, map[string]string{"platform": "twitter"}) {
		t.Errorf("values = %v", plain.Values)
	}
}

func TestAPreviewSaysWhatACaptureWouldDoAndWhetherToAsk(t *testing.T) {
	prefs := repo.DefaultCapturePrefs()

	quiet := NewPreview("https://x.com/a/status/20", post(), nil, prefs)
	if !quiet.Supported || quiet.Blocked || quiet.ShouldAsk || len(quiet.AskReasons) != 0 || quiet.Platform != "twitter" ||
		quiet.Title != "@a: Hello there, world" || quiet.Author != "A Person" || len(quiet.Media) != 4 {
		t.Errorf("preview = %+v", quiet)
	}
	if video := quiet.Media[1]; video.DefaultVariantID != "mid" || video.URL != "https://cdn.example.com/40.mp4" || video.EstBytes != 40*mb || video.Note != "" || len(video.Variants) != 3 {
		t.Errorf("video = %+v", video)
	}

	// A video the vault would store at over the user's threshold asks.
	rich := prefs
	rich.VideoMode = repo.VideoModeBest
	if p := NewPreview("https://x.com/a/status/20", post(), nil, rich); !p.ShouldAsk || !reflect.DeepEqual(p.AskReasons, []string{AskVideoLarge}) || p.Media[1].DefaultVariantID != "high" {
		t.Errorf("a large video: %v %v", p.ShouldAsk, p.AskReasons)
	}
	// One it would only link says so, and asks nothing.
	tight := prefs
	tight.VideoBudgetMB = 5
	if p := NewPreview("https://x.com/a/status/20", post(), nil, tight); p.Media[1].DefaultVariantID != "" || !strings.Contains(p.Media[1].Note, "5 MB") || p.Media[1].URL != "https://cdn.example.com/10.mp4" {
		t.Errorf("a video over budget: %+v", p.Media[1])
	}

	album := &Clip{Platform: "reddit", Text: "T"}
	for range 9 {
		album.Media = append(album.Media, ClipMedia{URL: "https://cdn.example.com/i.jpg", Kind: MediaImage})
	}
	if p := NewPreview("https://redd.it/abc", album, nil, prefs); !reflect.DeepEqual(p.AskReasons, []string{AskGalleryLarge}) {
		t.Errorf("a large gallery: %v", p.AskReasons)
	}

	blocked := NewPreview("https://x.com/a/status/20", nil, errors.New("HTTP 403"), prefs)
	if !blocked.Supported || !blocked.Blocked || blocked.BlockedError != "HTTP 403" || blocked.Title != "https://x.com/a/status/20" ||
		!reflect.DeepEqual(blocked.AskReasons, []string{AskBlocked}) || blocked.Media == nil {
		t.Errorf("blocked = %+v", blocked)
	}
	unknown := NewPreview("https://example.com/post", nil, nil, prefs)
	if unknown.Supported || unknown.Blocked || !unknown.ShouldAsk || !reflect.DeepEqual(unknown.AskReasons, []string{AskUnsupported}) {
		t.Errorf("unsupported = %+v", unknown)
	}

	// The user's own setting is the last word.
	always, never, off := prefs, prefs, prefs
	always.AskMode, never.AskMode, off.Triggers = repo.AskAlways, repo.AskNever, repo.CaptureTriggers{}
	if p := NewPreview("https://x.com/a/status/20", post(), nil, always); !p.ShouldAsk || len(p.AskReasons) != 0 {
		t.Errorf("always: %v %v", p.ShouldAsk, p.AskReasons)
	}
	if p := NewPreview("https://example.com/post", nil, nil, never); p.ShouldAsk {
		t.Error("never asked anyway")
	}
	if p := NewPreview("https://example.com/post", nil, nil, off); p.ShouldAsk {
		t.Error("a trigger that is off fired")
	}
}
