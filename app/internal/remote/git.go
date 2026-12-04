package remote

import (
	"compress/gzip"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// Git's smart HTTP protocol for a published workspace:
//
//	GET  /repos/{repo}/workspaces/{workspace}/git/info/refs?service=git-upload-pack
//	POST /repos/{repo}/workspaces/{workspace}/git/git-upload-pack    clone, fetch
//	POST /repos/{repo}/workspaces/{workspace}/git/git-receive-pack   push
//
// This is how a device that can't see the server's disk gets a real
// working copy: it clones over the connection it already has, with the
// token it already holds, sent as every other call sends it:
//
//	git -c http.extraHeader="Authorization: Bearer <token>" clone <url>
//
// The machine's own git does the work (workspace.PackCommand): its
// upload-pack and receive-pack are the server half of the protocol.

// mountGit routes the git transport. dirOf finds the folder of a
// published workspace; one that is not published is not found.
func mountGit(mux *http.ServeMux, guard func(http.Handler) http.Handler, dirOf func(repoID, workspaceID string) (string, error)) {
	serve := func(handle func(w http.ResponseWriter, r *http.Request, dir string)) http.Handler {
		return guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			dir, err := dirOf(r.PathValue("repo"), r.PathValue("workspace"))
			if err != nil {
				httpError(w, err)
				return
			}
			// What git is told changes with every push and every commit.
			w.Header().Set("Cache-Control", "no-cache, max-age=0, must-revalidate")
			handle(w, r, dir)
		}))
	}
	const base = "/repos/{repo}/workspaces/{workspace}/git/"
	mux.Handle("GET "+base+"info/refs", serve(advertiseRefs))
	mux.Handle("POST "+base+"{service}", serve(servePack))
}

// advertiseRefs answers the request that opens every clone, fetch and
// push: which service this is, then git's own list of refs.
func advertiseRefs(w http.ResponseWriter, r *http.Request, dir string) {
	service := r.URL.Query().Get("service")
	if !workspace.PackServices[service] {
		// A client of the older "dumb" protocol would go on to ask for
		// loose objects, which aren't served: say so here instead.
		http.Error(w, "only the git smart protocol is served here", http.StatusForbidden)
		return
	}
	cmd, err := workspace.PackCommand(r.Context(), dir, service, r.Header.Get("Git-Protocol"), true)
	if err == nil {
		var refs []byte
		if refs, err = cmd.Output(); err == nil {
			w.Header().Set("Content-Type", "application/x-"+service+"-advertisement")
			// The banner is the HTTP protocol's own framing, which git
			// itself doesn't write.
			fmt.Fprint(w, pktLine("# service="+service+"\n"), "0000")
			_, _ = w.Write(refs)
			return
		}
	}
	gitFailed(w, service, err)
}

// servePack pipes the request through upload-pack or receive-pack and
// streams what comes back, as it comes: a large clone makes its pack a
// piece at a time, and git shows the user its progress.
func servePack(w http.ResponseWriter, r *http.Request, dir string) {
	service := r.PathValue("service")
	if !workspace.PackServices[service] {
		http.NotFound(w, r)
		return
	}
	body := io.Reader(r.Body)
	if strings.EqualFold(r.Header.Get("Content-Encoding"), "gzip") {
		unzipped, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, "invalid gzip body", http.StatusBadRequest)
			return
		}
		defer unzipped.Close()
		body = unzipped
	}
	cmd, err := workspace.PackCommand(r.Context(), dir, service, r.Header.Get("Git-Protocol"), false)
	if err != nil {
		gitFailed(w, service, err)
		return
	}
	cmd.Stdin = body
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		gitFailed(w, service, err)
		return
	}
	w.Header().Set("Content-Type", "application/x-"+service+"-result")
	// Once the first bytes are out the status is sent: a failure from
	// here on can only end the stream, which git reports as a broken
	// connection.
	_, _ = io.Copy(flushing{w, http.NewResponseController(w)}, out)
	if err := cmd.Wait(); err != nil {
		slog.Warn("git: serving a workspace ended badly", "service", service, "err", err)
	}
}

// gitFailed answers when git couldn't serve the repository at all (no
// binary, a folder that has gone): the server's fault, not the request's.
func gitFailed(w http.ResponseWriter, service string, err error) {
	slog.Error("git: couldn't serve a workspace", "service", service, "err", err)
	http.Error(w, "BRUV couldn't run git for this workspace", http.StatusInternalServerError)
}

// pktLine frames s as git does: four hex digits of length, counting
// themselves, then the text.
func pktLine(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

// flushing sends each piece to the client as it is written.
type flushing struct {
	w     io.Writer
	flush *http.ResponseController
}

func (f flushing) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	_ = f.flush.Flush()
	return n, err
}
