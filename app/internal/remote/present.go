package remote

import (
	_ "embed"
	"net/http"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// The output page of a presentation: a deck shown full screen, for a
// browser source in OBS or a second screen, following the presenter.
//
//	GET /present/{repo}/{card}?exp=&sig=[&bg=transparent]   the page
//	GET /present-data/{repo}/{card}?exp=&sig=               what it shows
//
// Neither takes a token: where the page is opened none can be sent. The
// page is the same for everyone and holds nothing; it reads its own
// address and asks for the data with the same signature, which the
// service checks (see app's present.go). It asks again every second and
// a half: it has no token to open the event stream with.

//go:embed present.html
var presentPage []byte

// mountPresent routes the output page. outputOf resolves a signed
// address to what the page shows.
func mountPresent(mux *http.ServeMux, outputOf func(repoID, cardID, exp, sig string) (*app.PresentOutput, error)) {
	mux.HandleFunc("GET /present/{repo}/{card}", func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		// YouTube's player refuses to play in a page that hides where it
		// is embedded, so this page says its origin (and no more).
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		_, _ = w.Write(presentPage)
	})
	mux.HandleFunc("GET /present-data/{repo}/{card}", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		output, err := outputOf(r.PathValue("repo"), r.PathValue("card"), query.Get("exp"), query.Get("sig"))
		if err != nil {
			writeAppError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, output)
	})
}
