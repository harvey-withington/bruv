package capture

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// Twitter/X, read from the syndication endpoint the embedded-tweet widget
// uses (cdn.syndication.twimg.com). It is unofficial and the most likely
// of the four to refuse; a refusal is an honest error, and the post waits
// as a pending clip.

type twitterResolver struct{}

func (twitterResolver) ID() string { return "twitter" }

var twitterURLRe = regexp.MustCompile(`^https?://(mobile\.)?(twitter|x)\.com/`)

func (twitterResolver) Matches(rawURL string) bool { return twitterURLRe.MatchString(rawURL) }

var statusIDRe = regexp.MustCompile(`/status(?:es)?/(\d+)`)

func tweetIDFromURL(rawURL string) string {
	if m := statusIDRe.FindStringSubmatch(rawURL); m != nil {
		return m[1]
	}
	return ""
}

// The syndication answer: only the fields read.

type syndicationUser struct {
	Name       string `json:"name"`
	ScreenName string `json:"screen_name"`
	AvatarURL  string `json:"profile_image_url_https"`
}

type syndicationVariant struct {
	ContentType string `json:"content_type"`
	Bitrate     int64  `json:"bitrate"`
	URL         string `json:"url"`
}

type syndicationMedia struct {
	Type     string `json:"type"` // "photo" | "video" | "animated_gif"
	MediaURL string `json:"media_url_https"`
	Video    *struct {
		Variants []syndicationVariant `json:"variants"`
		// The duration is what makes a variant's size knowable.
		DurationMS int64 `json:"duration_millis"`
	} `json:"video_info"`
}

type syndicationTweet struct {
	User      *syndicationUser   `json:"user"`
	Text      string             `json:"text"`
	CreatedAt string             `json:"created_at"`
	Media     []syndicationMedia `json:"mediaDetails"`
	Photos    []struct {
		URL string `json:"url"`
	} `json:"photos"`
}

func (twitterResolver) Resolve(ctx context.Context, c *Client, rawURL string) (*Clip, error) {
	id := tweetIDFromURL(rawURL)
	if id == "" {
		return nil, fmt.Errorf("twitter: no status id in %s", rawURL)
	}
	var tweet syndicationTweet
	endpoint := fmt.Sprintf("https://cdn.syndication.twimg.com/tweet-result?id=%s&token=%s",
		url.QueryEscape(id), url.QueryEscape(syndicationToken(id)))
	if err := c.GetJSON(ctx, endpoint, &tweet); err != nil {
		return nil, fmt.Errorf("twitter syndication: %w", err)
	}
	// A deleted or protected tweet answers 200 with no user in it.
	if tweet.User == nil {
		return nil, fmt.Errorf("twitter syndication: tweet %s unavailable", id)
	}

	clip := &Clip{
		Platform:     "twitter",
		CanonicalURL: fmt.Sprintf("https://x.com/%s/status/%s", tweet.User.ScreenName, id),
		Author:       tweet.User.Name,
		Handle:       "@" + tweet.User.ScreenName,
		// The answer has the 48px avatar; the 400px one is beside it.
		AvatarURL:   strings.Replace(tweet.User.AvatarURL, "_normal.", "_400x400.", 1),
		Text:        tweet.Text,
		PublishedAt: tweet.CreatedAt,
		Extras:      map[string]string{"statusId": id},
	}
	for _, m := range tweet.Media {
		switch m.Type {
		case "photo":
			clip.Media = append(clip.Media, ClipMedia{URL: largePhotoURL(m.MediaURL), Kind: MediaImage})
		case "video", "animated_gif":
			if video, ok := twitterVideo(m); ok {
				clip.Media = append(clip.Media, video)
			} else if m.MediaURL != "" {
				// No mp4 at all (HLS only): the poster is what there is.
				clip.Media = append(clip.Media, ClipMedia{URL: m.MediaURL, Kind: MediaImage})
			}
		}
	}
	// Older answers list photos only here.
	if len(clip.Media) == 0 {
		for _, p := range tweet.Photos {
			if p.URL != "" {
				clip.Media = append(clip.Media, ClipMedia{URL: largePhotoURL(p.URL), Kind: MediaImage})
			}
		}
	}
	if clip.Text == "" && len(clip.Media) == 0 {
		return nil, fmt.Errorf("twitter syndication: tweet %s resolved empty", id)
	}
	return clip, nil
}

// twitterVideo is a tweet's video with every mp4 the platform offers.
// The variant it points at is the one a fresh vault's preferences would
// take; the vault's own are applied afterwards (Apply). ok is false when
// there is no mp4.
func twitterVideo(m syndicationMedia) (ClipMedia, bool) {
	if m.Video == nil {
		return ClipMedia{}, false
	}
	variants := videoVariants(m.Video.Variants, m.Video.DurationMS)
	if len(variants) == 0 {
		return ClipMedia{}, false
	}
	video := ClipMedia{Kind: MediaVideo, PosterURL: m.MediaURL, Variants: variants}
	return pickVariant(video, "", repo.DefaultCapturePrefs()), true
}

// videoVariants is every mp4 the platform offers, cheapest first, with
// its size where bitrate and duration are both known.
func videoVariants(offered []syndicationVariant, durationMS int64) []ClipMediaVariant {
	var out []ClipMediaVariant
	for _, v := range offered {
		if v.ContentType != "video/mp4" || v.URL == "" {
			continue
		}
		out = append(out, ClipMediaVariant{
			ID:       variantID(v.URL),
			Label:    variantLabel(v.URL),
			URL:      v.URL,
			Bitrate:  v.Bitrate,
			EstBytes: estimateBytes(v.Bitrate, durationMS),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Bitrate < out[j].Bitrate })
	return out
}

// estimateBytes is a video's size from its bitrate and duration; 0 when
// either is unknown.
func estimateBytes(bitrate, durationMS int64) int64 {
	if bitrate <= 0 || durationMS <= 0 {
		return 0
	}
	return bitrate / 8 * durationMS / 1000
}

// A variant's address holds its resolution (…/vid/avc1/1280x720/Abc.mp4),
// the most telling name it has.
var variantDimsRe = regexp.MustCompile(`/(\d+)x(\d+)/`)

func variantLabel(u string) string {
	if m := variantDimsRe.FindStringSubmatch(u); m != nil {
		return m[1] + "×" + m[2]
	}
	return "Video"
}

func variantID(u string) string {
	if m := variantDimsRe.FindStringSubmatch(u); m != nil {
		return m[1] + "x" + m[2]
	}
	if i := strings.LastIndex(u, "/"); i >= 0 && i+1 < len(u) {
		return u[i+1:] // the file's name
	}
	return u
}

// largePhotoURL asks pbs.twimg.com for the large size of a photo.
func largePhotoURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || !strings.Contains(u.Host, "twimg.com") {
		return raw
	}
	q := u.Query()
	q.Set("name", "large")
	u.RawQuery = q.Encode()
	return u.String()
}
