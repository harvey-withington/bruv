package remote

import (
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// An attachment's bytes, fetched with a signed URL instead of a token
// (see app's attachment_url.go for the URL and why): the signature in
// the query is checked by the service, and nothing is served without it.

// attachmentHandler serves the file that resolve finds for the request.
func attachmentHandler(resolve func(*http.Request) (*app.AttachmentFile, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := resolve(r)
		if err != nil {
			httpError(w, err)
			return
		}
		f, err := os.Open(file.Path)
		if err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "this attachment's file is missing from the vault", http.StatusNotFound)
				return
			}
			slog.Error("attachments: opening the file", "err", err)
			http.Error(w, "BRUV couldn't read this attachment", http.StatusInternalServerError)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.Error(w, "BRUV couldn't read this attachment", http.StatusInternalServerError)
			return
		}

		h := w.Header()
		h.Set("Content-Type", withCharset(file.Mime))
		// Attachments come from captures, imports and AI tools, and are
		// served from the origin a browser client keeps its token on.
		// Never let the browser sniff a type up to HTML, and run the
		// document types that can execute script in an opaque-origin
		// sandbox: they still render, but can't read the app's storage
		// or call its API as the user.
		h.Set("X-Content-Type-Options", "nosniff")
		if isActiveContent(file.Mime) {
			h.Set("Content-Security-Policy", "sandbox allow-scripts")
		}
		// Inline: most attachments are images the UI shows in place. A
		// download still gets its name from the link's download attribute.
		h.Set("Content-Disposition", inlineDisposition(file.Name))
		// The URL stops working when it expires, so a cached copy need
		// not outlive it.
		if ttl := int64(time.Until(file.Expires).Seconds()); ttl > 0 {
			h.Set("Cache-Control", fmt.Sprintf("private, max-age=%d", ttl))
		}
		// ServeContent answers HEAD and Range (a video seeks with it).
		http.ServeContent(w, r, "", info.ModTime(), f)
	})
}

// httpError answers with an app error's message and the status its kind
// maps to; anything unexpected is logged and kept from the client.
func httpError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch core.CodeOf(err) {
	case core.ErrNotFound:
		status = http.StatusNotFound
	case core.ErrUnauthorized:
		status = http.StatusUnauthorized
	case core.ErrInvalid:
		status = http.StatusBadRequest
	case core.ErrUnavailable:
		status = http.StatusServiceUnavailable
	}
	if status == http.StatusInternalServerError {
		slog.Error("attachments: request failed", "err", err)
		http.Error(w, "BRUV hit a problem", status)
		return
	}
	http.Error(w, err.Error(), status)
}

// baseType is a media type without its parameters, lower-cased.
func baseType(mimeType string) string {
	base, _, _ := strings.Cut(mimeType, ";")
	return strings.ToLower(strings.TrimSpace(base))
}

// isActiveContent reports whether a browser would run script from a
// document of this type when it is opened directly. Images, PDFs, audio
// and video aren't (and a sandbox header would break Chrome's PDF
// viewer), so only these get the sandbox.
func isActiveContent(mimeType string) bool {
	base := baseType(mimeType)
	switch base {
	case "text/html", "application/xhtml+xml", "image/svg+xml", "text/xml", "application/xml":
		return true
	}
	return strings.HasSuffix(base, "+xml") && !strings.HasPrefix(base, "application/vnd.")
}

// withCharset stamps text-shaped types as UTF-8. Attachment bytes are
// stored as uploaded (BRUV's own writers are UTF-8), and a browser shown
// text/markdown with no charset falls back to Latin-1, turning every em
// dash into mojibake.
func withCharset(mimeType string) string {
	if mimeType == "" {
		return "application/octet-stream"
	}
	if strings.Contains(mimeType, ";") {
		return mimeType
	}
	switch base := baseType(mimeType); {
	case strings.HasPrefix(base, "text/"),
		base == "application/json",
		base == "application/xml",
		base == "application/yaml",
		base == "application/javascript":
		return mimeType + "; charset=utf-8"
	}
	return mimeType
}

// inlineDisposition is a Content-Disposition that shows the file in place
// and names it for a save. The name is cut to its last path part (a card
// written by an older BRUV may hold a path), and encoded per RFC 2231
// when it isn't plain ASCII.
func inlineDisposition(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	if name == "" {
		return "inline"
	}
	if value := mime.FormatMediaType("inline", map[string]string{"filename": name}); value != "" {
		return value
	}
	return "inline"
}
