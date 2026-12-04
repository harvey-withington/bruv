package slides

import (
	"reflect"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestAContentTypeHasItsFields(t *testing.T) {
	if got, want := Fields("quote"), []string{"quote", "author"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a quote's fields = %v", got)
	}
	if got := Fields(PostContentType); len(got) != 9 || got[0] != "author" || got[8] != "platform" {
		t.Errorf("a post's fields = %v", got)
	}
	if Fields("hologram") != nil {
		t.Error("a content type nobody knows has fields")
	}
	if fieldType("post", "avatar") != FieldImage || fieldType("post", "video") != FieldVideo || fieldType("post", "nope") != FieldText || fieldType("hologram", "x") != FieldText {
		t.Error("the types of a post's fields")
	}
}

func TestASlideIsAddedAtTheEndOfItsDeck(t *testing.T) {
	deck := map[string]any{
		"theme":  map[string]any{"font": "serif"},
		"slides": []any{map[string]any{"id": "s1", "contentTypeId": "title"}},
		"junk":   true,
	}
	next := Append(deck, Slide{
		ContentTypeID: "post", TemplateID: "auto", CardID: "c1", DurationSec: 30, Notes: "say hi",
		Values: map[string]string{"platform": "twitter"}, Bindings: map[string]string{"text": "blk-1"},
	})
	want := map[string]any{
		"theme": map[string]any{"font": "serif"},
		"slides": []any{
			map[string]any{"id": "s1", "contentTypeId": "title"},
			map[string]any{
				"contentTypeId": "post", "templateId": "auto", "cardId": "c1", "durationSec": float64(30), "notes": "say hi",
				"values": map[string]any{"platform": "twitter"}, "bindings": map[string]any{"text": "blk-1"},
			},
		},
	}
	if !reflect.DeepEqual(next, want) {
		t.Errorf("deck =\n%v\nwant\n%v", next, want)
	}
	// The deck it was added to is left as it was.
	if len(deck["slides"].([]any)) != 1 {
		t.Error("the old deck's slides changed")
	}
	// A block with no deck in it yet gets one.
	first := Append(nil, Slide{ContentTypeID: "title"})
	if slides := first["slides"].([]any); len(slides) != 1 || len(first) != 1 || !reflect.DeepEqual(slides[0], map[string]any{"contentTypeId": "title", "values": map[string]any{}}) {
		t.Errorf("a first slide = %v", first)
	}
}

func TestALiveStateIsCheckedAndHeldInMemory(t *testing.T) {
	for name, bad := range map[string]DeckLiveState{
		"before the first slide": {CurrentIndex: -1},
		"a made-up video action": {VideoAction: "rewind"},
		"a scroll of two":        {ScrollDir: 2},
		"a carousel of minus 2":  {CarouselDir: -2},
	} {
		if err := bad.Validate(); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	state := DeckLiveState{CurrentIndex: 2, VideoSeq: 3, VideoAction: "play", ScrollDir: -1, CarouselDir: 1}
	if err := state.Validate(); err != nil {
		t.Fatal(err)
	}

	var stage Stage
	if _, ok := stage.Live("c1", "b1"); ok {
		t.Error("a deck nobody presented has a live state")
	}
	stage.SetLive("c1", "b1", state)
	stage.SetLive("c1", "b2", DeckLiveState{CurrentIndex: 1})
	stage.SetLive("c2", "b1", DeckLiveState{CurrentIndex: 5})
	if got, ok := stage.Live("c1", "b1"); !ok || got != state {
		t.Errorf("live = %+v %v", got, ok)
	}

	if stage.Presenting("c1") || len(stage.PresentingCards()) != 0 {
		t.Error("something is presenting before anyone said so")
	}
	if !stage.SetPresenting("c2", true) || !stage.SetPresenting("c1", true) || stage.SetPresenting("c1", true) || stage.SetPresenting("c3", false) {
		t.Error("what switching an output on and off changed")
	}
	if got := stage.PresentingCards(); !reflect.DeepEqual(got, []string{"c1", "c2"}) || !stage.Presenting("c1") {
		t.Errorf("presenting = %v", got)
	}
	if !stage.SetPresenting("c2", false) || stage.Presenting("c2") {
		t.Error("an output didn't switch off")
	}

	// A card that is gone takes its decks and its output with it.
	if !stage.Forget("c1") || stage.Forget("c3") {
		t.Error("whether a forgotten card was presenting")
	}
	if _, ok := stage.Live("c1", "b2"); ok || stage.Presenting("c1") {
		t.Error("a forgotten card is still held")
	}
	if got, ok := stage.Live("c2", "b1"); !ok || got.CurrentIndex != 5 {
		t.Error("forgetting one card dropped another's deck")
	}
}

func TestABlocksValueIsReadAsASlideFieldShowsIt(t *testing.T) {
	gallery := []any{map[string]any{"id": "m1", "url": "a.jpg"}, map[string]any{"id": "m2"}, map[string]any{"id": "m3", "url": "b.jpg"}}
	for name, c := range map[string]struct {
		value any
		typ   FieldType
		want  string
	}{
		"text":                 {"hello", FieldText, "hello"},
		"nothing":              {nil, FieldLongText, ""},
		"a number":             {float64(12.5), FieldText, "12.5"},
		"a whole number":       {float64(3), FieldText, "3"},
		"a ticked box":         {true, FieldText, "Yes"},
		"an unticked box":      {false, FieldText, "No"},
		"a checklist":          {[]any{map[string]any{"text": "one"}, map[string]any{"text": ""}, map[string]any{"text": "two"}}, FieldLongText, "one\ntwo"},
		"a link as text":       {map[string]any{"url": "https://e.com"}, FieldText, "https://e.com"},
		"an image":             {map[string]any{"url": "a.jpg"}, FieldImage, "a.jpg"},
		"an image by address":  {"a.jpg", FieldImage, "a.jpg"},
		"a gallery":            {gallery, FieldImage, "a.jpg\nb.jpg"},
		"a video is its first": {gallery, FieldVideo, "a.jpg"},
		"an empty gallery":     {[]any{}, FieldImage, ""},
		"no image at all":      {float64(3), FieldImage, ""},
	} {
		if got := BlockValueForField(c.value, c.typ); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestADeckIsMadeReadyForTheOutputPage(t *testing.T) {
	bound := &core.Card{ID: "post-1", Blocks: []core.Block{
		{ID: "b-text", Type: core.BlockText, Value: "The card's text"},
		{ID: "b-empty", Type: core.BlockText, Value: ""},
		{ID: "b-media", Type: core.BlockMedia, Value: []any{
			map[string]any{"id": "m1", "url": AttachmentRef("post-1", "att-1")},
			map[string]any{"id": "m2", "url": "https://cdn.example.com/2.jpg"},
		}},
	}}
	deck := map[string]any{
		"theme": map[string]any{"font": "serif"},
		"slides": []any{
			map[string]any{
				"id": "s1", "contentTypeId": "post", "cardId": "post-1",
				"values":   map[string]any{"text": "stale", "author": "kept", "platform": "twitter", "avatar": AttachmentRef("post-1", "gone"), "url": "attachment:post-1/att-1"},
				"bindings": map[string]any{"text": "b-text", "author": "b-empty", "media": "b-media", "date": "b-missing"},
			},
			map[string]any{"id": "s2", "contentTypeId": "title", "cardId": "nobody", "bindings": map[string]any{"title": "b-text"}},
			"not a slide",
		},
	}
	card := &core.Card{ID: "deck-card", Title: "Secret plans", Blocks: []core.Block{
		{ID: "notes", Type: core.BlockText, Value: "not for the audience"},
		{ID: "deck-1", Type: core.BlockSlideDeck, Value: deck},
		{ID: "deck-2", Type: core.BlockSlideDeck, Value: map[string]any{"slides": []any{}}},
		{ID: "deck-3", Type: core.BlockSlideDeck, Value: "broken"},
	}}
	src := Source{
		Card: func(id string) (*core.Card, bool) { return bound, id == "post-1" },
		Live: func(blockID string) (DeckLiveState, bool) {
			return DeckLiveState{CurrentIndex: 1, VideoSeq: 4, VideoAction: "pause", ImageFull: true}, blockID == "deck-1"
		},
		AttachmentURL: func(cardID, attachmentID string) (string, bool) {
			return "/signed/" + cardID + "/" + attachmentID, attachmentID != "gone"
		},
	}

	out := Output(card, src)
	if len(out) != 2 || out[0].ID != "deck-1" || out[0].Type != core.BlockSlideDeck || out[1].ID != "deck-2" {
		t.Fatalf("decks = %+v", out)
	}
	first := out[0].Value
	wantValues := map[string]any{
		// A bound field follows its card; an empty one keeps the slide's own.
		"text": "The card's text", "author": "kept", "platform": "twitter",
		// An attachment is a link the page can fetch; one it can't have is left.
		"media": "/signed/post-1/att-1\nhttps://cdn.example.com/2.jpg", "avatar": "attachment:post-1/gone",
		// A reference in a field that isn't media is only text.
		"url": "attachment:post-1/att-1",
	}
	slides := first["slides"].([]any)
	if got := slides[0].(map[string]any)["values"]; !reflect.DeepEqual(got, wantValues) {
		t.Errorf("values =\n%v\nwant\n%v", got, wantValues)
	}
	if got := slides[1].(map[string]any)["values"]; !reflect.DeepEqual(got, map[string]any{}) {
		t.Errorf("a slide bound to a card that is gone = %v", got)
	}
	// The live state is laid over the deck; what it doesn't say is left out.
	if first["currentIndex"] != 1 || first["videoSeq"] != 4 || first["videoAction"] != "pause" || first["imageFull"] != true {
		t.Errorf("live = %v", first)
	}
	if _, has := first["scrollSeq"]; has {
		t.Error("a command nobody gave is in the output")
	}
	if _, has := out[1].Value["currentIndex"]; has {
		t.Error("a deck nobody is presenting has a current slide")
	}
	// The card itself was not written to.
	if deck["slides"].([]any)[0].(map[string]any)["values"].(map[string]any)["text"] != "stale" || deck["currentIndex"] != nil {
		t.Error("making a deck ready changed the card")
	}
}
