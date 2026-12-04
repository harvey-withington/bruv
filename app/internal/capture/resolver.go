package capture

import (
	"context"
	"strings"
)

// Resolver reads one platform's posts, from public JSON endpoints only:
// no scraping of pages (they render nothing without a browser) and no
// sign-in (that stays in the user's browser, which is what the clipper
// extension is for).
type Resolver interface {
	// ID is the platform's id: the card's tag, and what a slide template
	// is matched by.
	ID() string
	// Matches reports whether the address is one of this platform's.
	Matches(rawURL string) bool
	// Resolve reads the post. It may make do without a part of it (a
	// video it can't get becomes its poster), but a post it can't read
	// at all is an error.
	Resolve(ctx context.Context, c *Client, rawURL string) (*Clip, error)
}

// resolvers, in the order they are asked.
var resolvers = []Resolver{
	twitterResolver{},
	truthsocialResolver{},
	redditResolver{},
	youtubeResolver{},
}

func resolverFor(rawURL string) Resolver {
	rawURL = strings.TrimSpace(rawURL)
	for _, r := range resolvers {
		if r.Matches(rawURL) {
			return r
		}
	}
	return nil
}

// Match is the id of the platform the address belongs to, or "" when
// none of them claims it. It asks nothing of the network.
func Match(rawURL string) string {
	if r := resolverFor(rawURL); r != nil {
		return r.ID()
	}
	return ""
}

// Resolve reads the post at the address. It returns nil and no error
// when no platform claims it: that is an answer, not a failure.
func Resolve(ctx context.Context, c *Client, rawURL string) (*Clip, error) {
	r := resolverFor(rawURL)
	if r == nil {
		return nil, nil
	}
	return r.Resolve(ctx, c, strings.TrimSpace(rawURL))
}

// EmbedForURL is the embed an address names by itself, without asking
// the network: a YouTube link holds its video's id. It lets a clip that
// couldn't be read still play.
func EmbedForURL(rawURL string) *EmbedVideo {
	if !(youtubeResolver{}).Matches(rawURL) {
		return nil
	}
	if id := videoIDFromURL(rawURL); id != "" {
		return &EmbedVideo{Provider: "youtube", ID: id}
	}
	return nil
}
