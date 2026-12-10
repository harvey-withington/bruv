package capture

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/slides"
)

// A clip becomes a card of the "Social Post" type: one block per field
// of the post, each with the key the post slide's field has, so a slide
// binds to the card field for field. This file is the layout; writing it
// to the vault is the service's.

const (
	// PendingTag marks a card whose post couldn't be read yet: it holds
	// the address, and waits to be completed. It is an ordinary tag, so
	// it shows as a chip and can be searched for.
	PendingTag = "clip-pending"
	// PinWithDeck, as a capture's category, files the card wherever the
	// deck's card is filed.
	PinWithDeck = "__deck__"
)

// The keys of a captured card's blocks.
const (
	keyAuthor = "author"
	keyHandle = "handle"
	keyAvatar = "avatar"
	keyText   = "text"
	keyMedia  = "media"
	keyVideo  = "video"
	keyDate   = "date"
	keyURL    = "url"
)

// field is one block of a captured card.
type field struct {
	key, blockType, label string
	value                 any
}

func urlValue(url string) map[string]any { return map[string]any{"url": url} }

// pictures is a media block's value holding these addresses, in order.
func pictures(refs ...string) []any {
	items := make([]any, 0, len(refs))
	for _, ref := range refs {
		if ref != "" {
			items = append(items, map[string]any{"id": shortID("m"), "url": ref})
		}
	}
	return items
}

// emptyFields is every block a captured card can have, with nothing in
// it: the Social Post type's template, and (with the address) what a
// pending clip starts as.
func emptyFields() []field {
	return []field{
		{keyAuthor, core.BlockText, "Author", ""},
		{keyHandle, core.BlockText, "Handle", ""},
		{keyAvatar, core.BlockMedia, "Avatar", []any{}},
		{keyText, core.BlockText, "Text", ""},
		{keyMedia, core.BlockMedia, "Media", []any{}},
		{keyVideo, core.BlockMedia, "Video", []any{}},
		{keyDate, core.BlockText, "Date", ""},
		{keyURL, core.BlockURL, "Source", urlValue("")},
	}
}

// SocialPostType is the card type captured cards get, and the blocks of
// its template. The vault makes it the first time it is wanted.
func SocialPostType() (core.UserCardType, []core.Block) {
	fields := emptyFields()
	blocks := make([]core.Block, len(fields))
	for i, f := range fields {
		blocks[i] = core.Block{ID: "tpl-" + f.key, Type: f.blockType, Label: f.label, Key: f.key, Value: f.value}
	}
	return core.UserCardType{
		Label:       "Social Post",
		Color:       "#1d9bf0",
		Description: "A captured social post (web clipper)",
	}, blocks
}

// Stored is where a clip's media ended up: each a reference to an
// attachment of the card, or the platform's own link for media that is
// linked rather than stored.
type Stored struct {
	Images []string
	Video  string
	Avatar string
}

// fieldsOf is the blocks a card gets for a clip. A pending clip gets
// every block, empty but for the address: a slide can then bind to
// blocks that will still be there, under the same ids, once the post has
// been read.
func fieldsOf(clip *Clip, stored Stored, pending bool) []field {
	if pending {
		fields := emptyFields()
		for i := range fields {
			switch fields[i].key {
			case keyDate:
				fields[i].value = displayDate(clip.PublishedAt)
			case keyURL:
				fields[i].value = urlValue(clip.CanonicalURL)
			}
		}
		return fields
	}
	var fields []field
	add := func(key, blockType, label string, value any) {
		fields = append(fields, field{key, blockType, label, value})
	}
	if clip.Author != "" {
		add(keyAuthor, core.BlockText, "Author", clip.Author)
	}
	if clip.Handle != "" {
		add(keyHandle, core.BlockText, "Handle", clip.Handle)
	}
	if stored.Avatar != "" {
		add(keyAvatar, core.BlockMedia, "Avatar", pictures(stored.Avatar))
	}
	if clip.Text != "" {
		add(keyText, core.BlockText, "Text", clip.Text)
	}
	if len(stored.Images) > 0 {
		// One block holding them all; a gallery shows as a carousel.
		add(keyMedia, core.BlockMedia, "Media", pictures(stored.Images...))
	}
	switch {
	case stored.Video != "":
		add(keyVideo, core.BlockMedia, "Video", []any{map[string]any{"id": shortID("m"), "url": stored.Video, "mime": "video/mp4"}})
	case clip.EmbedVideo != nil:
		add(keyVideo, core.BlockMedia, "Video", []any{map[string]any{"id": shortID("m"), "url": clip.EmbedVideo.Ref()}})
	}
	if date := displayDate(clip.PublishedAt); date != "" {
		add(keyDate, core.BlockText, "Date", date)
	}
	add(keyURL, core.BlockURL, "Source", urlValue(clip.CanonicalURL))
	return fields
}

// Fill writes a clip onto its card and returns, by key, the id of the
// block each field is in: what a slide binds to.
//
// A new card's blocks are replaced by the clip's. A card being completed
// is filled in place, by key: a block that is there keeps its id (slides
// are bound to it), one that is missing is added, and anything else on
// the card, the user's own blocks included, is left as it is. Its title
// is replaced only while it is still the one BRUV gave the pending clip.
func Fill(card *core.Card, clip *Clip, stored Stored, pending, completing bool) map[string]string {
	fields := fieldsOf(clip, stored, pending)
	bindings := make(map[string]string, len(fields))
	if !completing {
		card.Blocks = make([]core.Block, 0, len(fields))
	}
	byKey := map[string]int{}
	for i, block := range card.Blocks {
		if block.Key != "" {
			byKey[block.Key] = i
		}
	}
	for _, f := range fields {
		if i, ok := byKey[f.key]; ok {
			block := &card.Blocks[i]
			block.Type, block.Label, block.Value = f.blockType, f.label, f.value
			bindings[f.key] = block.ID
			continue
		}
		id := shortID("blk")
		card.Blocks = append(card.Blocks, core.Block{ID: id, Type: f.blockType, Label: f.label, Key: f.key, Value: f.value})
		bindings[f.key] = id
	}
	if completing && clip.Text != "" && isPendingTitle(card.Title, clip.Platform) {
		card.Title = Title(clip)
	}
	card.Tags = tagsFor(card.Tags, clip.Platform, pending)
	return bindings
}

// tagsFor is a card's tags with the platform's added, and the pending
// tag there only while the clip is pending.
func tagsFor(tags []string, platform string, pending bool) []string {
	out := make([]string, 0, len(tags)+2)
	for _, tag := range tags {
		if tag != PendingTag {
			out = append(out, tag)
		}
	}
	if platform != "" && !slices.Contains(out, platform) {
		out = append(out, platform)
	}
	if pending {
		out = append(out, PendingTag)
	}
	return out
}

// maxTitleText is how much of a post's text a card's title takes, in
// characters.
const maxTitleText = 60

// Title is the title a clip's card gets: who posted it and how it
// starts. A clip with no text yet (a pending one) is titled by its
// address.
func Title(clip *Clip) string {
	who := clip.Handle
	if who == "" {
		who = clip.Author
	}
	if who == "" {
		who = clip.Platform
	}
	text := strings.Join(strings.Fields(clip.Text), " ")
	if text == "" {
		text = clip.CanonicalURL
	}
	if text == "" {
		return who
	}
	if runes := []rune(text); len(runes) > maxTitleText {
		text = string(runes[:maxTitleText]) + "…"
	}
	return who + ": " + text
}

// isPendingTitle reports whether a title is still the one a pending clip
// was given ("<platform>: http…"), and not the user's own.
func isPendingTitle(title, platform string) bool {
	return strings.HasPrefix(title, platform+": http")
}

// IsPending reports whether a card is a clip still waiting to be read.
func IsPending(card *core.Card) bool { return slices.Contains(card.Tags, PendingTag) }

// SourceURL is the address a captured card was made from, or "".
func SourceURL(card *core.Card) string {
	for _, block := range card.Blocks {
		if block.Key != keyURL {
			continue
		}
		switch value := block.Value.(type) {
		case map[string]any:
			if address, ok := value["url"].(string); ok {
				return strings.TrimSpace(address)
			}
		case string: // a url block written by an older client
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// SlideFor is the slide a captured card gets in a deck: every field
// bound to the card, so the slide follows it. The platform is the one
// value the slide holds itself (the card has no block for it), and an
// embed's reference, so it plays before the card can be read. The
// template is left to the renderer, which picks by the post's address.
func SlideFor(cardID string, clip *Clip, bindings map[string]string) slides.Slide {
	values := map[string]string{"platform": clip.Platform}
	if clip.EmbedVideo != nil {
		values[keyVideo] = clip.EmbedVideo.Ref()
	}
	return slides.Slide{
		ContentTypeID: slides.PostContentType,
		TemplateID:    "auto",
		CardID:        cardID,
		Values:        values,
		Bindings:      bindings,
	}
}

// displayDate is a timestamp as a card shows it ("Jan 2, 2026"); "" for
// one that isn't a timestamp.
func displayDate(iso string) string {
	if iso == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return ""
	}
	return t.Format("Jan 2, 2006")
}

func shortID(prefix string) string { return prefix + "-" + uuid.NewString()[:8] }
