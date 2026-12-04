package remote

import (
	"net/http"
	"runtime"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// GET /version needs no token: a client reads it before it pairs and
// each time it connects, to learn what it is talking to.

// Protocol is the version of the API as a client sees it. It changes
// when a call or an event changes in a way an older client would
// misread; a client on another protocol says so rather than guessing.
const Protocol = 1

// Capabilities are what this server can do that a client might have to
// check for rather than assume.
var Capabilities = []string{"events-resume", "server-events", "pair-code", "pair-enrol", "pair-local", "signed-attachments"}

// versionInfo is what /version says: the build (1.0's fields, which its
// clients compare to notice a server older than they are), and the
// protocol.
type versionInfo struct {
	app.BuildInfo
	OS           string   `json:"os"`
	Arch         string   `json:"arch"`
	GoVersion    string   `json:"go_version"`
	Protocol     int      `json:"protocol"`
	Capabilities []string `json:"capabilities"`
}

func versionHandler(svc *app.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, versionInfo{
			BuildInfo:    svc.Server().GetBuildInfo(),
			OS:           runtime.GOOS,
			Arch:         runtime.GOARCH,
			GoVersion:    runtime.Version(),
			Protocol:     Protocol,
			Capabilities: Capabilities,
		})
	})
}

// healthHandler says the server is up, and nothing else.
func healthHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
}
