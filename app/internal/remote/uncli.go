package remote

import (
	"net/http"
	"strings"
)

// uncliPrefix is where BRUV's UNCLI is served (internal/uncliengine,
// decision 0011).
const uncliPrefix = "/uncli"

// uncliMethods are those UNCLI's routes are registered for, one by one:
// a pattern with no method would clash with the catch-all preflight.
var uncliMethods = []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions}

// mountUncli serves UNCLI under /uncli/, behind a paired device's token,
// except what UNCLI guards itself: preflights, which it answers for the
// origins it admits, and its signed links (/uncli/l/), which open in a
// tab that can't send a header. Everything else is someone using BRUV.
func mountUncli(mux *http.ServeMux, auth Authenticator, used func(http.Handler) http.Handler, core http.Handler) {
	inner := http.StripPrefix(uncliPrefix, core)
	guarded := authenticated(auth, used(inner))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || strings.HasPrefix(r.URL.Path, uncliPrefix+"/l/") {
			inner.ServeHTTP(w, r)
			return
		}
		guarded.ServeHTTP(w, r)
	})
	for _, method := range uncliMethods {
		mux.Handle(method+" "+uncliPrefix+"/", handler)
	}
}
