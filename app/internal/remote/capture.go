package remote

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// A capture from the clipper extension: a post it read in the user's
// browser, with the media it downloaded there.
//
//	POST /repos/{repo}/capture
//	{cardId?, clip, media, linkMedia?, avatarName?, avatarBase64?, options?}
//	-> the capture's result (app.CaptureResult)
//
// With a cardId it completes that pending clip; without one it makes a
// new card, filed and added to a deck as the options say. It is the same
// call as RepoAPI.UpdateCaptureFromClip and CreateCaptureFromClip. It has
// a route of its own because of its size: the media travels inside the
// JSON, and a video doesn't fit in what the RPC route takes.

const (
	// maxCaptureBody caps a capture: one video of the size a capture
	// stores (capture.MaxMediaBytes), base64-encoded, and the rest of a
	// post beside it.
	maxCaptureBody = 96 << 20
	// captureBodyTime is the longest a capture's body may take to
	// arrive: a video sent over a slow link.
	captureBodyTime = 10 * time.Minute
)

// captureRequest is the body of a capture.
type captureRequest struct {
	// CardID is the pending clip to complete; empty makes a new card.
	CardID string `json:"cardId"`
	app.ClipSubmission
	// Options are for a new card: where it is filed, and its deck.
	Options app.CaptureOptions `json:"options"`
}

// mountCapture routes captures. apiOf finds the vault's API.
func mountCapture(mux *http.ServeMux, guard func(http.Handler) http.Handler, apiOf func(repoID string) (*app.RepoAPI, error)) {
	mux.Handle("POST /repos/{repo}/capture", guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// As for every plain route: a page on another site can't send
		// JSON here without a preflight, which cors refuses.
		if media, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); !strings.EqualFold(strings.TrimSpace(media), "application/json") {
			writeError(w, http.StatusUnsupportedMediaType, errNotJSON.Error())
			return
		}
		api, err := apiOf(r.PathValue("repo"))
		if err != nil {
			writeAppError(w, err)
			return
		}
		var req captureRequest
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(captureBodyTime))
		err = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCaptureBody)).Decode(&req)
		_ = rc.SetReadDeadline(time.Time{})
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeError(w, http.StatusRequestEntityTooLarge, "the capture is too large to send in one piece")
				return
			}
			writeError(w, http.StatusBadRequest, "the capture isn't valid JSON")
			return
		}
		var result *app.CaptureResult
		if req.CardID != "" {
			result, err = api.UpdateCaptureFromClip(req.CardID, req.ClipSubmission)
		} else {
			result, err = api.CreateCaptureFromClip(req.ClipSubmission, req.Options)
		}
		if err != nil {
			writeAppError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})))
}

// writeAppError answers a plain route with an app error: its message and
// kind as JSON, under the status the kind maps to. Anything unexpected
// is logged and kept from the client.
func writeAppError(w http.ResponseWriter, err error) {
	code := core.CodeOf(err)
	status := http.StatusInternalServerError
	switch code {
	case core.ErrNotFound:
		status = http.StatusNotFound
	case core.ErrInvalid:
		status = http.StatusBadRequest
	case core.ErrConflict:
		status = http.StatusConflict
	case core.ErrUnauthorized:
		status = http.StatusUnauthorized
	case core.ErrUnavailable:
		status = http.StatusServiceUnavailable
	}
	message := err.Error()
	if status == http.StatusInternalServerError {
		slog.Error("remote: request failed", "err", err)
		message = "BRUV hit a problem"
	}
	writeJSON(w, status, map[string]string{"error": message, "code": string(code)})
}
