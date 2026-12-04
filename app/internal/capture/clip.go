// Package capture turns the address of a post on a social platform into
// a card: it reads the post from the platform's public JSON (a Clip),
// fetches its media, and lays the result out as a card's blocks.
//
// Exactly one thing knows a platform: its resolver. Everything after it
// works from the Clip and is the same for all of them. The clipper
// extension produces the same Clip from a page in the user's browser, so
// what it sends goes through the same second half.
//
// A resolver that can't read a post says so with an error. The caller
// then keeps the address as a pending clip, to be completed later from a
// real browser; nothing here pretends a post was read when it wasn't.
package capture

// ClipMediaKind says whether a media item is a picture or a video.
type ClipMediaKind string

const (
	MediaImage ClipMediaKind = "image"
	MediaVideo ClipMediaKind = "video"
)

// ClipMedia is one picture or video of a clip. The names here and in Clip
// are the clipper extension's (camelCase), so what it posts decodes
// straight into them.
type ClipMedia struct {
	URL  string        `json:"url"`
	Kind ClipMediaKind `json:"kind"`
	// PosterURL is a video's still frame.
	PosterURL string `json:"posterUrl,omitempty"`
	// LinkOnly marks media to keep as a link to the platform rather than
	// store in the card: too big for the user's budget, or their choice.
	// It plays for as long as the platform keeps it.
	LinkOnly bool `json:"linkOnly,omitempty"`
	// Note says, in words for the user, why the media isn't stored.
	Note string `json:"note,omitempty"`
	// Variants is every quality the platform offers of a video, cheapest
	// first. The resolver reports what exists; the user's preferences and
	// choices decide which to take.
	Variants []ClipMediaVariant `json:"variants,omitempty"`
	// EstBytes is the estimated size of URL; 0 when it can't be known.
	EstBytes int64 `json:"estBytes,omitempty"`
}

// ClipMediaVariant is one quality of a video.
type ClipMediaVariant struct {
	// ID names the variant within one clip, so a choice can be sent back.
	ID string `json:"id"`
	// Label is what the user reads: "1280×720".
	Label   string `json:"label"`
	URL     string `json:"url"`
	Bitrate int64  `json:"bitrate,omitempty"`
	// EstBytes is bitrate × duration where the platform reports both.
	EstBytes int64 `json:"estBytes,omitempty"`
}

// EmbedVideo names a video that plays only in its platform's own player
// (YouTube). It is never downloaded; a card holds it as
// "embed://<provider>/<id>".
type EmbedVideo struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// Ref is the value a card's video block holds for the embed.
func (e EmbedVideo) Ref() string { return "embed://" + e.Provider + "/" + e.ID }

// Clip is a post as read from its platform.
type Clip struct {
	// Platform is the resolver's id ("twitter"). It becomes a tag on the
	// card and picks nothing else.
	Platform string `json:"platform"`
	// CanonicalURL is the post's own address (a reply's, not its
	// thread's).
	CanonicalURL string      `json:"canonicalUrl"`
	Author       string      `json:"author"`
	Handle       string      `json:"handle,omitempty"`
	AvatarURL    string      `json:"avatarUrl,omitempty"`
	Text         string      `json:"text"`
	Media        []ClipMedia `json:"media"`
	PublishedAt  string      `json:"publishedAt,omitempty"`
	EmbedVideo   *EmbedVideo `json:"embedVideo,omitempty"`
	// Extras are a platform's own details, kept but never read.
	Extras map[string]string `json:"extras,omitempty"`
}
