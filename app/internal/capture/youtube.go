package capture

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// YouTube. What is captured is a video, and its stream can't be
// downloaded, so nothing is: the clip names the video for YouTube's own
// player (EmbedVideo) and has no media at all. A thumbnail standing in
// for it would hide a broken embed, which should look like one. The
// title and channel come from oEmbed, which is public; it has no channel
// avatar, so there is none.

type youtubeResolver struct{}

func (youtubeResolver) ID() string { return "youtube" }

var youtubeURLRe = regexp.MustCompile(`^https?://([a-z0-9-]+\.)?(youtube\.com|youtu\.be)/`)

func (youtubeResolver) Matches(rawURL string) bool { return youtubeURLRe.MatchString(rawURL) }

var shortsPathRe = regexp.MustCompile(`/shorts/([a-zA-Z0-9_-]+)`)

// videoIDFromURL finds the video's id in watch?v=<id>, /shorts/<id> and
// youtu.be/<id>.
func videoIDFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	if v := u.Query().Get("v"); v != "" {
		return v
	}
	if m := shortsPathRe.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	if strings.HasSuffix(u.Hostname(), "youtu.be") {
		if id := strings.TrimPrefix(u.Path, "/"); id != "" {
			return id
		}
	}
	return ""
}

var channelHandleRe = regexp.MustCompile(`/(@[A-Za-z0-9_.-]+)`)

func (youtubeResolver) Resolve(ctx context.Context, c *Client, rawURL string) (*Clip, error) {
	id := videoIDFromURL(rawURL)
	if id == "" {
		return nil, fmt.Errorf("youtube: no video id in %s", rawURL)
	}
	canonical := "https://www.youtube.com/watch?v=" + id

	var o struct {
		Title      string `json:"title"`
		AuthorName string `json:"author_name"`
		AuthorURL  string `json:"author_url"`
	}
	endpoint := "https://www.youtube.com/oembed?url=" + url.QueryEscape(canonical) + "&format=json"
	if err := c.GetJSON(ctx, endpoint, &o); err != nil {
		return nil, fmt.Errorf("youtube oembed: %w", err)
	}

	handle := ""
	if m := channelHandleRe.FindStringSubmatch(o.AuthorURL); m != nil {
		handle = m[1]
	}

	// A clip has a post's shape: the title is its text, the channel its
	// author.
	return &Clip{
		Platform:     "youtube",
		CanonicalURL: canonical,
		Author:       o.AuthorName,
		Handle:       handle,
		Text:         o.Title,
		EmbedVideo:   &EmbedVideo{Provider: "youtube", ID: id},
		Extras:       map[string]string{"videoId": id},
	}, nil
}
