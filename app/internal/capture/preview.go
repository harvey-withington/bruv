package capture

import "github.com/harvey-withington/bruv-2.0/app/internal/repo"

// A preview says what capturing an address would do, and writes nothing.
// It reports facts (this video is 85 MB at its smallest, 3.5 GB at its
// best) and the vault's own defaults, so a capture dialog can put the
// decision to the user.

// CaptureMediaPreview is one media item as a capture dialog shows it.
type CaptureMediaPreview struct {
	Kind      ClipMediaKind      `json:"kind"`
	URL       string             `json:"url"`
	PosterURL string             `json:"posterUrl,omitempty"`
	EstBytes  int64              `json:"estBytes,omitempty"`
	Variants  []ClipMediaVariant `json:"variants,omitempty"`
	// DefaultVariantID is the variant the vault's preferences would take,
	// for the dialog to have selected; "" when they would store none.
	DefaultVariantID string `json:"defaultVariantId,omitempty"`
	// Note says what the defaults would do short of storing it.
	Note string `json:"note,omitempty"`
}

// The reasons a preview gives for asking the user (Preview.AskReasons).
const (
	AskUnsupported  = "unsupported"
	AskBlocked      = "blocked"
	AskVideoLarge   = "video_large"
	AskGalleryLarge = "gallery_large"
)

// CapturePreview is what a capture would do.
type CapturePreview struct {
	URL string `json:"url"`
	// Platform is "" when no platform claims the address.
	Platform  string `json:"platform"`
	Supported bool   `json:"supported"`
	// Blocked means the platform refused the server: capturing would
	// leave a pending clip for the clipper extension to complete.
	Blocked      bool   `json:"blocked"`
	BlockedError string `json:"blockedError,omitempty"`

	Title       string `json:"title"`
	Author      string `json:"author,omitempty"`
	Handle      string `json:"handle,omitempty"`
	Text        string `json:"text,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`

	Media []CaptureMediaPreview `json:"media"`

	// Prefs are the vault's capture preferences, for the dialog to start
	// from.
	Prefs repo.CapturePrefs `json:"prefs"`
	// ShouldAsk is the vault's own answer to "does this need a decision?",
	// from the user's triggers; AskReasons names the ones that fired.
	ShouldAsk  bool     `json:"shouldAsk"`
	AskReasons []string `json:"askReasons"`
}

// NewPreview describes capturing rawURL, given what resolving it came
// to: the clip, or the error, or neither when no platform claims it.
func NewPreview(rawURL string, clip *Clip, resolveErr error, prefs repo.CapturePrefs) *CapturePreview {
	p := &CapturePreview{URL: rawURL, Platform: Match(rawURL), Title: rawURL, Media: []CaptureMediaPreview{}, Prefs: prefs}
	p.Supported = p.Platform != ""
	switch {
	case !p.Supported:
	case resolveErr != nil || clip == nil:
		p.Blocked = true
		if resolveErr != nil {
			p.BlockedError = resolveErr.Error()
		}
	default:
		p.Title = Title(clip)
		p.Author, p.Handle, p.Text, p.PublishedAt = clip.Author, clip.Handle, clip.Text, clip.PublishedAt
		for _, m := range clip.Media {
			p.Media = append(p.Media, previewOf(m, prefs))
		}
	}
	p.ShouldAsk, p.AskReasons = shouldAsk(p, prefs)
	return p
}

// previewOf is a media item with what the preferences would do to it.
func previewOf(m ClipMedia, prefs repo.CapturePrefs) CaptureMediaPreview {
	out := CaptureMediaPreview{Kind: m.Kind, URL: m.URL, PosterURL: m.PosterURL, EstBytes: m.EstBytes, Variants: m.Variants, Note: m.Note}
	if m.Kind != MediaVideo || len(m.Variants) == 0 {
		return out
	}
	out.DefaultVariantID = DefaultVariantID(m, prefs)
	// What the vault would take, not what the resolver pointed at.
	clip := Clip{Media: []ClipMedia{m}}
	Apply(&clip, Choices{}, prefs)
	out.Note = ""
	if len(clip.Media) == 1 {
		out.URL, out.EstBytes, out.Note = clip.Media[0].URL, clip.Media[0].EstBytes, clip.Media[0].Note
	}
	return out
}

// shouldAsk reports whether a capture dialog should be shown, by the
// user's own triggers alone, and which of them fired.
func shouldAsk(p *CapturePreview, prefs repo.CapturePrefs) (bool, []string) {
	reasons := []string{}
	switch prefs.AskMode {
	case repo.AskAlways:
		return true, reasons
	case repo.AskNever:
		return false, reasons
	}
	triggers := prefs.Triggers
	if triggers.UnsupportedURL && !p.Supported {
		reasons = append(reasons, AskUnsupported)
	}
	if triggers.Blocked && p.Blocked {
		reasons = append(reasons, AskBlocked)
	}
	images, videoLarge := 0, false
	for _, m := range p.Media {
		if m.Kind == MediaImage {
			images++
			continue
		}
		if triggers.VideoOverMB > 0 && storedSize(m) > int64(triggers.VideoOverMB)<<20 {
			videoLarge = true
		}
	}
	if videoLarge {
		reasons = append(reasons, AskVideoLarge)
	}
	if triggers.GalleryOverCount > 0 && images > triggers.GalleryOverCount {
		reasons = append(reasons, AskGalleryLarge)
	}
	return len(reasons) > 0, reasons
}

// storedSize is the size a video would be stored at: the default
// variant's, or the item's own estimate when it has no variants.
func storedSize(m CaptureMediaPreview) int64 {
	for _, v := range m.Variants {
		if v.ID == m.DefaultVariantID {
			return v.EstBytes
		}
	}
	return m.EstBytes
}
