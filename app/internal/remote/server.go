// Package remote serves BRUV's API over HTTP: JSON-RPC for calls and the
// built frontend for browsers. Every UI is a client of it, the desktop
// app's own window included (over loopback).
package remote

import (
	"crypto/subtle"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

// Authenticator decides whether a bearer token may use the API.
type Authenticator interface {
	Allowed(token string) bool
}

// StaticToken allows exactly one token: the desktop app's own window.
type StaticToken string

func (s StaticToken) Allowed(token string) bool {
	return s != "" && subtle.ConstantTimeCompare([]byte(s), []byte(token)) == 1
}

// Options configure a Server.
type Options struct {
	Auth Authenticator
	// Origins are the page origins other than the server's own that may
	// call the API: the desktop webview's.
	Origins []string
	// Frontend is the built UI, served to browsers; nil serves none.
	Frontend fs.FS
}

// Server is BRUV's HTTP server.
type Server struct {
	http *http.Server
	ln   net.Listener
}

// NewHandler builds the routes for svc.
func NewHandler(svc *app.Service, opts Options) http.Handler {
	mux := http.NewServeMux()
	guard := func(h http.Handler) http.Handler { return cors(opts.Origins, authenticated(opts.Auth, h)) }

	mux.Handle("POST /server/rpc", guard(rpcHandler(func(*http.Request) (any, error) { return svc.Server(), nil })))
	mux.Handle("POST /repos/{repo}/rpc", guard(rpcHandler(func(r *http.Request) (any, error) { return svc.Repo(r.PathValue("repo")) })))
	mux.Handle("GET /repos/{repo}/events", guard(eventsHandler(func(r *http.Request) (*events.Hub, error) { return svc.Events(r.PathValue("repo")) })))
	// No token here: the URL's signature is the authority (an <img> can't
	// send a header), and the service checks it.
	mux.Handle("GET /repos/{repo}/attachments/{card}/{attachment}", cors(opts.Origins, attachmentHandler(func(r *http.Request) (*app.AttachmentFile, error) {
		query := r.URL.Query()
		return svc.Attachment(r.PathValue("repo"), r.PathValue("card"), r.PathValue("attachment"), query.Get("exp"), query.Get("sig"))
	})))
	// Preflights: cors answers them before they reach a handler.
	mux.Handle("OPTIONS /", guard(http.NotFoundHandler()))
	if opts.Frontend != nil {
		mux.Handle("GET /", static(opts.Frontend))
	}
	return mux
}

// Listen starts serving handler on addr ("127.0.0.1:0" picks a free port).
func Listen(addr string, handler http.Handler) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s := &Server{ln: ln, http: &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}}
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err) // Serve only fails this way if the listener breaks
		}
	}()
	return s, nil
}

// URL is the server's own address.
func (s *Server) URL() string { return "http://" + s.ln.Addr().String() }

// Close stops the server.
func (s *Server) Close() error { return s.http.Close() }

// authenticated lets a request through only with a token the server knows.
func authenticated(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || auth == nil || !auth.Allowed(token) {
			http.Error(w, "this device isn't paired with BRUV", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// cors answers for the listed origins only, and handles their preflights.
func cors(origins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		allowed := false
		for _, o := range origins {
			if o == origin {
				allowed = true
			}
		}
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			if !allowed {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// static serves the built frontend: hashed assets cache for good, the page
// itself never, and any path that isn't a file gets the page (the app
// routes it).
func static(frontend fs.FS) http.Handler {
	files := http.FileServerFS(frontend)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(frontend, name); name == "" || err != nil || info.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, frontend, "index.html")
			return
		}
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
