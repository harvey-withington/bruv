package capture

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// answer is what a platform says to one address.
type answer struct {
	status      int
	contentType string
	body        string
	// location sends the request on, as a share link does.
	location string
	// length is the size the server claims, when it isn't the body's.
	length int64
}

// platforms answers for the internet, by address: no test reaches it. An
// address it wasn't given is a 404.
type platforms struct {
	answers map[string]answer
	asked   []string
	agents  []string
}

func (p *platforms) RoundTrip(req *http.Request) (*http.Response, error) {
	address := req.URL.String()
	p.asked = append(p.asked, address)
	p.agents = append(p.agents, req.Header.Get("User-Agent"))
	a, ok := p.answers[address]
	if !ok {
		a = answer{status: http.StatusNotFound}
	}
	if a.status == 0 {
		a.status = http.StatusOK
	}
	header := http.Header{}
	if a.contentType != "" {
		header.Set("Content-Type", a.contentType)
	}
	if a.location != "" {
		a.status = http.StatusFound
		header.Set("Location", a.location)
	}
	length := int64(len(a.body))
	if a.length > 0 {
		length = a.length
	}
	return &http.Response{
		StatusCode:    a.status,
		Header:        header,
		Body:          io.NopCloser(strings.NewReader(a.body)),
		ContentLength: length,
		Request:       req,
	}, nil
}

// answering is a client whose requests go to the given answers.
func answering(answers map[string]answer) (*Client, *platforms) {
	p := &platforms{answers: answers}
	return NewClientWith(&http.Client{Transport: p}), p
}

func fixture(t *testing.T, name string) answer {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return answer{contentType: "application/json", body: string(raw)}
}

func TestAnAddressBelongsToItsPlatform(t *testing.T) {
	for address, want := range map[string]string{
		"https://x.com/NASA/status/20":                           "twitter",
		"https://twitter.com/NASA/status/20":                     "twitter",
		" https://mobile.twitter.com/NASA/status/20 ":            "twitter",
		"https://truthsocial.com/@someone/posts/1":               "truthsocial",
		"https://www.reddit.com/r/golang/comments/abc123/title/": "reddit",
		"https://redd.it/abc123":                                 "reddit",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":            "youtube",
		"https://youtu.be/dQw4w9WgXcQ":                           "youtube",
		"https://example.com/x.com/status/20":                    "",
		"https://notx.com/NASA/status/20":                        "",
		"not an address":                                         "",
	} {
		if got := Match(address); got != want {
			t.Errorf("Match(%q) = %q, want %q", address, got, want)
		}
	}
	// An address nobody claims is an answer, not a failure, and asks
	// nothing of the network.
	client, web := answering(nil)
	if clip, err := Resolve(context.Background(), client, "https://example.com/post/1"); clip != nil || err != nil || len(web.asked) != 0 {
		t.Errorf("an unclaimed address: %v %v, asked %v", clip, err, web.asked)
	}
}

func TestAYouTubeAddressNamesItsVideo(t *testing.T) {
	for address, want := range map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10": "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=abc":              "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/a_b-C1":            "a_b-C1",
		"https://www.youtube.com/@somechannel":             "",
		"https://x.com/NASA/status/20":                     "",
	} {
		embed := EmbedForURL(address)
		switch {
		case want == "" && embed != nil:
			t.Errorf("EmbedForURL(%q) = %v, want none", address, embed)
		case want != "" && (embed == nil || embed.Provider != "youtube" || embed.ID != want || embed.Ref() != "embed://youtube/"+want):
			t.Errorf("EmbedForURL(%q) = %v, want %s", address, embed, want)
		}
	}
}

func TestTheSyndicationTokenIsTheBrowsers(t *testing.T) {
	// value | Node's Number.prototype.toString(36)
	for in, want := range map[float64]string{
		0.5: "0.i", 4712.382417: "3mw.drm1pml3", 3.141592653589793: "3.53i5ab8p5f", 100: "2s",
		0.037: "0.1by9sifjve3i", 0.001: "0.01anm6c3gez6", 5876.99999999: "4j8.zzzzze8d",
	} {
		if got := jsFormatRadix36(in); got != want {
			t.Errorf("jsFormatRadix36(%v) = %q, want %q", in, got, want)
		}
	}
	// id | token, from Node running the widget's own formula.
	for id, want := range map[string]string{
		"1629307668568633344": "3y6mctgwzxo", "1791559109055086992": "4ccck7xm3tn", "20": "6dq1a2xwd93",
		"1234567890123456789": "2zqic77uqyk", "1858392847561234567": "4i6ba24vz47", "999999999999999999": "2f9lc2ug9mm",
		"1500000000000000000": "3mwe49oefy", "1849999999999999999": "4hfy2jnxph",
	} {
		if got := syndicationToken(id); got != want {
			t.Errorf("syndicationToken(%s) = %q, want %q", id, got, want)
		}
	}
	if got := syndicationToken("not a number"); got != "" {
		t.Errorf("a token for no id: %q", got)
	}
}

func TestATweetIsReadWithItsMedia(t *testing.T) {
	const endpoint = "https://cdn.syndication.twimg.com/tweet-result?id=1629307668568633344&token=3y6mctgwzxo"
	client, web := answering(map[string]answer{endpoint: fixture(t, "twitter_tweet.json")})
	clip, err := Resolve(context.Background(), client, " https://twitter.com/nasa/status/1629307668568633344?s=20 ")
	if err != nil {
		t.Fatal(err)
	}
	want := &Clip{
		Platform:     "twitter",
		CanonicalURL: "https://x.com/NASA/status/1629307668568633344",
		Author:       "NASA",
		Handle:       "@NASA",
		AvatarURL:    "https://pbs.twimg.com/profile_images/123/nasa_400x400.jpg",
		Text:         "One year ago, our Artemis I Moon rocket launched.",
		PublishedAt:  "2023-11-16T13:47:00.000Z",
		Extras:       map[string]string{"statusId": "1629307668568633344"},
		Media: []ClipMedia{
			{URL: "https://pbs.twimg.com/media/AbCphoto.jpg?name=large", Kind: MediaImage},
			{
				// No duration, so no sizes: the richest counts as fitting.
				URL: "https://video.twimg.com/vid/1280x720/b.mp4", Kind: MediaVideo, PosterURL: "https://pbs.twimg.com/media/poster.jpg",
				Variants: []ClipMediaVariant{
					{ID: "640x360", Label: "640×360", URL: "https://video.twimg.com/vid/640x360/a.mp4", Bitrate: 832000},
					{ID: "1280x720", Label: "1280×720", URL: "https://video.twimg.com/vid/1280x720/b.mp4", Bitrate: 2176000},
				},
			},
		},
	}
	if !reflect.DeepEqual(clip, want) {
		t.Errorf("clip =\n%+v\nwant\n%+v", clip, want)
	}
	if len(web.asked) != 1 || !strings.HasPrefix(web.agents[0], "Mozilla/5.0") {
		t.Errorf("asked %v as %q", web.asked, web.agents)
	}
}

func TestATweetThatCannotBeReadIsAnError(t *testing.T) {
	const endpoint = "https://cdn.syndication.twimg.com/tweet-result?id=20&token=6dq1a2xwd93"
	for name, answers := range map[string]map[string]answer{
		"refused":       {endpoint: {status: http.StatusForbidden}},
		"deleted":       {endpoint: {body: `{}`}},
		"empty":         {endpoint: {body: `{"user":{"name":"A","screen_name":"a"}}`}},
		"not json":      {endpoint: {body: `<html>`}},
		"never reached": nil,
	} {
		client, _ := answering(answers)
		if clip, err := Resolve(context.Background(), client, "https://x.com/a/status/20"); err == nil {
			t.Errorf("%s: read as %+v", name, clip)
		}
	}
	client, web := answering(nil)
	if _, err := Resolve(context.Background(), client, "https://x.com/NASA"); err == nil || len(web.asked) != 0 {
		t.Errorf("an address with no tweet in it: %v, asked %v", err, web.asked)
	}
}

func TestATweetsVideoHasItsSizesWhenTheLengthIsKnown(t *testing.T) {
	const endpoint = "https://cdn.syndication.twimg.com/tweet-result?id=20&token=6dq1a2xwd93"
	body := `{"user":{"name":"A","screen_name":"a"},"text":"t","mediaDetails":[
		{"type":"video","media_url_https":"https://pbs.twimg.com/p.jpg","video_info":{"duration_millis":100000,"variants":[
			{"content_type":"video/mp4","bitrate":8000000,"url":"https://video.twimg.com/vid/1920x1080/c.mp4"},
			{"content_type":"video/mp4","bitrate":800000,"url":"https://video.twimg.com/vid/640x360/a.mp4"}]}},
		{"type":"animated_gif","media_url_https":"https://pbs.twimg.com/gif.jpg","video_info":{"variants":[
			{"content_type":"application/x-mpegURL","url":"https://video.twimg.com/pl.m3u8"}]}}]}`
	client, _ := answering(map[string]answer{endpoint: {body: body}})
	clip, err := Resolve(context.Background(), client, "https://x.com/a/status/20")
	if err != nil {
		t.Fatal(err)
	}
	if len(clip.Media) != 2 {
		t.Fatalf("media = %+v", clip.Media)
	}
	// 100 s at 8 Mbit/s is 100 MB, over a fresh vault's 50 MB: the 10 MB
	// one is what it would take.
	video := clip.Media[0]
	if video.URL != "https://video.twimg.com/vid/640x360/a.mp4" || video.EstBytes != 10_000_000 || video.LinkOnly ||
		len(video.Variants) != 2 || video.Variants[1].EstBytes != 100_000_000 {
		t.Errorf("video = %+v", video)
	}
	// A video with no mp4 is its poster.
	if still := clip.Media[1]; still.Kind != MediaImage || still.URL != "https://pbs.twimg.com/gif.jpg" {
		t.Errorf("a video with no mp4 = %+v", still)
	}
}

func TestAYouTubeVideoIsAnEmbedWithNoMedia(t *testing.T) {
	const endpoint = "https://www.youtube.com/oembed?url=https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DdQw4w9WgXcQ&format=json"
	client, _ := answering(map[string]answer{endpoint: fixture(t, "youtube_oembed.json")})
	clip, err := Resolve(context.Background(), client, "https://youtu.be/dQw4w9WgXcQ")
	if err != nil {
		t.Fatal(err)
	}
	want := &Clip{
		Platform:     "youtube",
		CanonicalURL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Author:       "Some Channel",
		Handle:       "@somechannel",
		Text:         "A Video Title",
		EmbedVideo:   &EmbedVideo{Provider: "youtube", ID: "dQw4w9WgXcQ"},
		Extras:       map[string]string{"videoId": "dQw4w9WgXcQ"},
	}
	if !reflect.DeepEqual(clip, want) {
		t.Errorf("clip =\n%+v\nwant\n%+v", clip, want)
	}
	if _, err := Resolve(context.Background(), client, "https://www.youtube.com/@somechannel"); err == nil {
		t.Error("a channel's address was read as a video")
	}
}

func TestARedditPostIsReadFromItsPermalink(t *testing.T) {
	const endpoint = "https://www.reddit.com/r/golang/comments/abc123/some_title.json?raw_json=1"
	client, web := answering(map[string]answer{
		endpoint:                 fixture(t, "reddit_post.json"),
		"https://redd.it/abc123": {location: "https://www.reddit.com/r/golang/comments/abc123/some_title/?share_id=1"},
		"https://www.reddit.com/r/golang/comments/abc123/some_title/?share_id=1": {contentType: "text/html", body: "<html>"},
	})
	want := &Clip{
		Platform:     "reddit",
		CanonicalURL: "https://www.reddit.com/r/golang/comments/abc123/some_title/",
		Author:       "u/gopher",
		Handle:       "r/golang",
		Text:         "A post title\n\nSome body text",
		PublishedAt:  time.Unix(1785412800, 0).UTC().Format(time.RFC3339),
		Extras:       map[string]string{"permalink": "/r/golang/comments/abc123/some_title/"},
		Media:        []ClipMedia{{URL: "https://preview.redd.it/img1.jpg", Kind: MediaImage}},
	}
	for _, address := range []string{"https://www.reddit.com/r/golang/comments/abc123/some_title/", "https://redd.it/abc123"} {
		clip, err := Resolve(context.Background(), client, address)
		if err != nil {
			t.Fatalf("%s: %v", address, err)
		}
		if !reflect.DeepEqual(clip, want) {
			t.Errorf("%s: clip =\n%+v\nwant\n%+v", address, clip, want)
		}
	}
	// The share link was followed to the post before the post was asked for.
	if got := web.asked[1:]; !reflect.DeepEqual(got, []string{"https://redd.it/abc123", "https://www.reddit.com/r/golang/comments/abc123/some_title/?share_id=1", endpoint}) {
		t.Errorf("a share link asked %v", got)
	}
	if !redditIsOpaque("https://www.reddit.com/r/golang/s/AbCdEf") || redditIsOpaque("https://www.reddit.com/r/golang/comments/abc123/x/") {
		t.Error("which reddit addresses are share links")
	}
}

func TestARedditGalleryKeepsItsAuthorsOrder(t *testing.T) {
	const endpoint = "https://www.reddit.com/r/pics/comments/xyz789/gallery_title.json?raw_json=1"
	client, _ := answering(map[string]answer{endpoint: fixture(t, "reddit_gallery.json")})
	clip, err := Resolve(context.Background(), client, "https://www.reddit.com/r/pics/comments/xyz789/gallery_title/")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range clip.Media {
		got = append(got, string(m.Kind)+" "+m.URL)
	}
	if want := []string{"image https://i.redd.it/img-b.jpg", "image https://i.redd.it/img-a.jpg", "image https://i.redd.it/img-c.jpg"}; !reflect.DeepEqual(got, want) {
		t.Errorf("gallery = %v, want %v", got, want)
	}
	if clip.Text != "Gallery title" {
		t.Errorf("text = %q", clip.Text)
	}
}

func TestARedditVideoAndALongPost(t *testing.T) {
	const endpoint = "https://www.reddit.com/r/v/comments/v1/clip.json?raw_json=1"
	body := `[{"data":{"children":[{"data":{"title":"T","selftext":"` + strings.Repeat("é", 400) + `","author":"a","permalink":"/r/v/comments/v1/clip/",
		"preview":{"images":[{"source":{"url":"https://preview.redd.it/poster.jpg"}}]},
		"secure_media":{"reddit_video":{"fallback_url":"https://v.redd.it/v1/DASH_720.mp4"}}}}]}}]`
	client, _ := answering(map[string]answer{endpoint: {body: body}, "https://www.reddit.com/r/v/comments/none.json?raw_json=1": {body: `[]`}})
	clip, err := Resolve(context.Background(), client, "https://www.reddit.com/r/v/comments/v1/clip/")
	if err != nil {
		t.Fatal(err)
	}
	if want := []ClipMedia{{URL: "https://v.redd.it/v1/DASH_720.mp4", Kind: MediaVideo, PosterURL: "https://preview.redd.it/poster.jpg"}}; !reflect.DeepEqual(clip.Media, want) {
		t.Errorf("media = %+v", clip.Media)
	}
	// A long body is cut to its start, on a whole character.
	if want := "T\n\n" + strings.Repeat("é", 250) + "…"; clip.Text != want {
		t.Errorf("text is %d bytes, want %d", len(clip.Text), len(want))
	}
	if clip.PublishedAt != "" {
		t.Errorf("a post with no time was dated %q", clip.PublishedAt)
	}
	if _, err := Resolve(context.Background(), client, "https://www.reddit.com/r/v/comments/none/"); err == nil {
		t.Error("an answer with no post in it was read")
	}
}

func TestATruthSocialPostIsReadAsText(t *testing.T) {
	const endpoint = "https://truthsocial.com/api/v1/statuses/112233445566778899"
	client, _ := answering(map[string]answer{endpoint: fixture(t, "truthsocial_status.json")})
	clip, err := Resolve(context.Background(), client, "https://truthsocial.com/@someone/posts/112233445566778899")
	if err != nil {
		t.Fatal(err)
	}
	want := &Clip{
		Platform:     "truthsocial",
		CanonicalURL: "https://truthsocial.com/@someone/posts/112233445566778899",
		Author:       "Some One",
		Handle:       "@someone",
		AvatarURL:    "https://static-assets-1.truthsocial.com/avatars/a.jpg",
		Text:         "Hello & welcome.\n\nSecond paragraph.",
		PublishedAt:  "2026-07-29T10:00:00.000Z",
		Extras:       map[string]string{"statusId": "112233445566778899"},
		Media: []ClipMedia{
			{URL: "https://media.truthsocial.com/img1.jpg", Kind: MediaImage},
			{URL: "https://media.truthsocial.com/vid1.mp4", Kind: MediaVideo, PosterURL: "https://media.truthsocial.com/vid1-poster.jpg"},
		},
	}
	if !reflect.DeepEqual(clip, want) {
		t.Errorf("clip =\n%+v\nwant\n%+v", clip, want)
	}
	if got := mastodonHTMLToText(`<p>One<br/>two &#8212; <a href="https://e.com">three</a> &lt;3 &quot;x&quot;</p>`); got != "One\ntwo — three <3 \"x\"" {
		t.Errorf("text = %q", got)
	}
	// Cloudflare turning the server away is the usual case.
	blocked, _ := answering(map[string]answer{endpoint: {status: http.StatusForbidden}})
	if _, err := Resolve(context.Background(), blocked, "https://truthsocial.com/@someone/posts/112233445566778899"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("a refusal: %v", err)
	}
	if _, err := Resolve(context.Background(), client, "https://truthsocial.com/@someone"); err == nil {
		t.Error("a profile's address was read as a post")
	}
}

func TestOnlyWebAddressesAreFetchedAndOnlySoMuchIsStored(t *testing.T) {
	client, web := answering(map[string]answer{
		"https://cdn.example.com/huge.mp4":  {contentType: "video/mp4", body: "x", length: MaxMediaBytes + 1},
		"https://cdn.example.com/small.png": {contentType: "image/png", body: "png bytes"},
	})
	for _, bad := range []string{"file:///etc/passwd", "ftp://example.com/a.jpg", "https:///a.jpg", "://"} {
		if _, _, err := client.Download(context.Background(), bad); err == nil {
			t.Errorf("fetched %q", bad)
		}
	}
	if len(web.asked) != 0 {
		t.Errorf("a refused address was asked for: %v", web.asked)
	}
	if _, _, err := client.Download(context.Background(), "https://cdn.example.com/huge.mp4"); err == nil || !strings.Contains(err.Error(), "64 MB") {
		t.Errorf("a file over the cap: %v", err)
	}
	data, mime, err := client.Download(context.Background(), "https://cdn.example.com/small.png")
	if err != nil || string(data) != "png bytes" || mime != "image/png" {
		t.Errorf("a small file: %q %q %v", data, mime, err)
	}
	if _, _, err := client.Download(context.Background(), "https://cdn.example.com/gone.png"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a missing file: %v", err)
	}
}

func TestOnlyThePublicInternetIsReached(t *testing.T) {
	for address, want := range map[string]bool{
		"93.184.216.34": true, "2606:2800:220:1:248:1893:25c8:1946": true,
		"127.0.0.1": false, "10.0.0.5": false, "192.168.1.1": false, "172.16.0.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "100.100.100.100": false, "0.0.0.0": false, "198.18.0.1": false, "240.0.0.1": false,
		"::1": false, "fe80::1": false, "fc00::1": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
		"64:ff9b::7f00:1": false, "2002:7f00:1::": false, "ff02::1": false,
	} {
		if got := isPublic(netip.MustParseAddr(address)); got != want {
			t.Errorf("isPublic(%s) = %v, want %v", address, got, want)
		}
	}
	// The real client refuses a server on this machine by the address it
	// dials, whatever name it was asked for.
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"secret":true}`)) }))
	defer local.Close()
	var got map[string]any
	if err := NewClient().GetJSON(context.Background(), local.URL, &got); err == nil || !strings.Contains(err.Error(), errNotPublic.Error()) || got != nil {
		t.Errorf("fetching this machine: %v %v", got, err)
	}
}
