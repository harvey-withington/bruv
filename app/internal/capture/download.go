package capture

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
)

// File is one media item of a clip, as it goes into a card: bytes to
// store as an attachment, or a link to keep in their place.
type File struct {
	Kind ClipMediaKind
	// Name and Data are the file to store.
	Name string
	Data []byte
	// Link is set instead when the media is kept as the platform's own
	// link: it plays now and may rot later, which is why it comes with a
	// Note the user is shown.
	Link string
	Note string
}

// Download fetches the clip's media and its author's avatar, so the card
// holds them itself: a platform's links rot. One item failing never
// fails the clip. A video that can't be fetched is kept as a link, with
// a note; a picture that can't is left out.
func Download(ctx context.Context, c *Client, clip *Clip) (media []File, avatar *File) {
	stored := 0
	for _, m := range clip.Media {
		if m.URL == "" {
			continue
		}
		if m.LinkOnly {
			media = append(media, File{Kind: m.Kind, Link: m.URL, Note: m.Note})
			continue
		}
		data, mime, err := c.Download(ctx, m.URL)
		if err != nil {
			slog.Warn("capture: couldn't fetch media", "url", m.URL, "err", err)
			if m.Kind == MediaVideo {
				media = append(media, File{Kind: m.Kind, Link: m.URL, Note: noteVideoNotStored})
			}
			continue
		}
		stored++
		media = append(media, File{
			Kind: m.Kind,
			Name: fmt.Sprintf("%s-%d.%s", clip.Platform, stored, extensionFor(mime, m.Kind)),
			Data: data,
		})
	}
	if clip.AvatarURL != "" {
		// An avatar is decoration: without it the clip is still whole.
		if data, mime, err := c.Download(ctx, clip.AvatarURL); err == nil {
			avatar = &File{
				Kind: MediaImage,
				Name: fmt.Sprintf("%s-avatar.%s", clip.Platform, extensionFor(mime, MediaImage)),
				Data: data,
			}
		}
	}
	return media, avatar
}

// extensionFor is the file extension for a content type; a video's or a
// picture's usual one when the type doesn't say.
func extensionFor(mime string, kind ClipMediaKind) string {
	for _, ext := range []string{"png", "gif", "webp", "mp4", "webm"} {
		if strings.Contains(mime, ext) {
			return ext
		}
	}
	if kind == MediaVideo {
		return "mp4"
	}
	return "jpg"
}
