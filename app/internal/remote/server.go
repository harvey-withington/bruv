// Package remote serves BRUV's API over HTTP: JSON-RPC for calls and the
// built frontend for browsers. Every UI is a client of it, the desktop
// app's own window included (over loopback).
package remote

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/events"
	"github.com/harvey-withington/bruv/app/internal/mcp"
)

// Options configure a Server.
type Options struct {
	// Auth says which device a token belongs to; nil is the service's
	// own paired devices.
	Auth Authenticator
	// Origins are the page origins other than the server's own that may
	// call the API: the desktop webview's, and any the operator adds.
	Origins []string
	// Frontend is the built UI, served to browsers; nil serves none.
	Frontend fs.FS
	// LocalPair lets a browser or extension on this machine pair without
	// a code (POST /auth/local-pair): an extension, or the server's own
	// page.
	LocalPair bool
	// LocalPairOrigins are other pages on this machine that may do the
	// same: a frontend dev server's origin, say. Only loopback http
	// origins count; they need listing in Origins too, to read the reply.
	LocalPairOrigins []string
	// Now is the clock the rate limits run by; nil is time.Now.
	Now func() time.Time
	// Uncli is BRUV's UNCLI (internal/uncliengine), served under /uncli/;
	// nil serves none. A device may use it when it is UncliOwner, or when
	// the AI settings share it (app.Service.UncliShared).
	Uncli http.Handler
	// UncliOwner is the device whose computer's CLIs these are: the
	// desktop window's; "" for a server, which has no window.
	UncliOwner string
}

// DesktopOrigins are the origins Wails serves the desktop window from,
// in a build and under `wails dev`. A server lists them so a desktop
// app can connect to it.
var DesktopOrigins = []string{"http://wails.localhost", "wails://wails.localhost", "http://localhost:34115", "http://wails.localhost:34115"}

// Server is BRUV's HTTP server.
type Server struct {
	http *http.Server
	ln   net.Listener
}

// NewHandler builds the routes for svc.
//
// Open to anyone who can reach the server: /healthz and /version, the
// pairing routes and an assistant's sign-in (which each ask for a secret
// of their own, or a person's approval), attachment
// and presentation URLs (signed), the manifest and the built frontend. Everything else,
// the MCP endpoint included, needs a paired device's token in the
// Authorization header.
func NewHandler(svc *app.Service, opts Options) http.Handler {
	if opts.Auth == nil {
		opts.Auth = svc.Devices()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	mux := http.NewServeMux()
	open := func(h http.Handler) http.Handler { return cors(opts.Origins, h) }
	guard := func(h http.Handler) http.Handler { return open(authenticated(opts.Auth, h)) }
	// A call is someone using BRUV: an update waits for a quiet spell.
	used := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			svc.NoteActivity()
			h.ServeHTTP(w, r)
		})
	}

	mux.Handle("GET /healthz", public(healthHandler()))
	mux.Handle("GET /version", public(versionHandler(svc)))
	newPairRoutes(svc, opts).mount(mux, open)
	(&oauthRoutes{server: svc.OAuth()}).mount(mux, open, guard)

	mux.Handle("POST /server/rpc", guard(used(rpcHandler(func(*http.Request) (any, error) { return svc.Server(), nil }))))
	mux.Handle("GET /server/events", guard(eventsHandler(opts.Auth, func(*http.Request) (*events.Hub, error) { return svc.ServerEvents(), nil })))
	mux.Handle("POST /repos/{repo}/rpc", guard(used(rpcHandler(func(r *http.Request) (any, error) { return svc.Repo(r.PathValue("repo")) }))))
	mux.Handle("GET /repos/{repo}/events", guard(eventsHandler(opts.Auth, func(r *http.Request) (*events.Hub, error) { return svc.Events(r.PathValue("repo")) })))
	// No token here: the URL's signature is the authority (an <img> can't
	// send a header), and the service checks it.
	mux.Handle("GET /repos/{repo}/attachments/{card}/{attachment}", open(attachmentHandler(func(r *http.Request) (*app.AttachmentFile, error) {
		query := r.URL.Query()
		return svc.Attachment(r.PathValue("repo"), r.PathValue("card"), r.PathValue("attachment"), query.Get("exp"), query.Get("sig"))
	})))
	// The vault as tools for an outside assistant (MCP): a paired device,
	// or one signed in for this vault's tools alone (oauth.go). Each method
	// is routed by name so a GET gets the handler's refusal, not the page.
	assistant := open(toolsAuthenticated(opts.Auth, used(mcp.Handler(func(r *http.Request) (*app.Tools, error) {
		tools, err := svc.Tools(r.PathValue("repo"))
		if err == nil {
			tools.Origin = baseURL(r)
		}
		return tools, err
	}, svc.Server().GetBuildInfo().Version))))
	// One chat's tools, for a CLI answering it through UNCLI (decision 0011).
	chatTools := guard(used(mcp.ChatHandler(func(r *http.Request) (*app.CLIChat, error) {
		return svc.CLIChat(r.PathValue("repo"), r.PathValue("kind"), r.PathValue("id"))
	}, svc.Server().GetBuildInfo().Version)))
	for _, method := range []string{http.MethodPost, http.MethodDelete, http.MethodGet} {
		mux.Handle(method+" /repos/{repo}/mcp", assistant)
		mux.Handle(method+" /repos/{repo}/mcp/chat/{kind}/{id}", chatTools)
	}
	// A published workspace, for git to clone, fetch and push (git.go).
	mountGit(mux, guard, svc.WorkspaceGitDir)
	// What the clipper extension captured (capture.go), and the page a
	// presentation is shown on (present.go), which is fetched by a
	// signed address instead of a token.
	mountCapture(mux, guard, svc.Repo)
	mountPresent(mux, svc.PresentOutput)
	// The chat engine that drives a CLI on this machine (uncli.go).
	if opts.Uncli != nil {
		mountUncli(mux, opts.Auth, used, opts.Uncli, func(d devices.Device) bool {
			return (opts.UncliOwner != "" && d.ID == opts.UncliOwner) || svc.UncliShared()
		})
	}
	// Preflights: cors answers them before they reach a handler.
	mux.Handle("OPTIONS /", guard(http.NotFoundHandler()))
	if opts.Frontend != nil {
		mux.Handle("GET "+manifestPath, manifestHandler())
		mux.Handle("GET /", static(opts.Frontend))
	}
	return hardened(mux)
}

// How long the server waits on a client. Writing has no limit: an event
// stream stays open for as long as its client does.
const (
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 120 * time.Second
	maxHeaderBytes    = 64 << 10
	// shutdownGrace is how long Close lets calls in flight finish.
	shutdownGrace = 2 * time.Second
)

// Listen starts serving handler on addr ("127.0.0.1:0" picks a free port).
func Listen(addr string, handler http.Handler) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	// Every request's context ends when the server starts to shut down,
	// so an event stream or a waiting pairing claim lets go at once
	// instead of holding the shutdown to its deadline.
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{ln: ln, http: &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}}
	s.http.RegisterOnShutdown(cancel)
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err) // Serve only fails this way if the listener breaks
		}
	}()
	return s, nil
}

// URL is the server's own address.
func (s *Server) URL() string { return "http://" + s.Addr() }

// Addr is where the server listens, as host:port.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Shutdown stops taking calls and waits for those in flight until ctx
// ends, then cuts off whatever is left.
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.http.Shutdown(ctx); err != nil {
		return s.http.Close()
	}
	return nil
}

// Close stops the server, giving calls in flight a moment to finish.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	return s.Shutdown(ctx)
}

// hardened sets the headers every response gets: no guessing a file's
// type from its bytes, and no address of ours sent on to other sites.
func hardened(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// public marks a response any page may read: it says nothing that needs
// a token.
func public(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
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
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST, OPTIONS")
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
		if info, err := fs.Stat(frontend, name); name == "" || name == "index.html" || err != nil || info.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			// The page holds this device's token: no other site may
			// put it in a frame and steer clicks into it.
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			http.ServeFileFS(w, r, frontend, "index.html")
			return
		}
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
