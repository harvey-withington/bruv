package remote

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/harvey-withington/bruv/app/internal/devices"
)

// Authenticator says which paired device a token belongs to.
type Authenticator interface {
	Authenticate(token string) (devices.Device, bool)
	// Revoked is closed when the device stops being paired, so what it
	// has open can end. A nil channel is a device that never is.
	Revoked(deviceID string) <-chan struct{}
}

// StaticToken allows exactly one token, fixed for the life of the
// process: a development server's, or a test's.
type StaticToken string

func (s StaticToken) Authenticate(token string) (devices.Device, bool) {
	// Hashed first, so the comparison's time says nothing of the length.
	want, got := sha256.Sum256([]byte(s)), sha256.Sum256([]byte(token))
	if s == "" || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
		return devices.Device{}, false
	}
	return devices.Device{ID: "static-token", Name: "Static token"}, true
}

func (StaticToken) Revoked(string) <-chan struct{} { return nil }

// Either allows what any of its authenticators allows, asking in order.
type Either []Authenticator

func (e Either) Authenticate(token string) (devices.Device, bool) {
	for _, auth := range e {
		if device, ok := auth.Authenticate(token); ok {
			return device, true
		}
	}
	return devices.Device{}, false
}

// AuthenticateTools is Authenticate for a vault's board tools, where an
// authenticator that knows grants (devices.Registry) is asked for those
// too.
func (e Either) AuthenticateTools(token, vault string) (devices.Device, bool) {
	for _, auth := range e {
		if tools, ok := auth.(toolsAuthenticator); ok {
			if device, ok := tools.AuthenticateTools(token, vault); ok {
				return device, true
			}
		} else if device, ok := auth.Authenticate(token); ok {
			return device, true
		}
	}
	return devices.Device{}, false
}

// Revoked asks the first authenticator: the one whose devices come and go.
func (e Either) Revoked(deviceID string) <-chan struct{} {
	if len(e) == 0 || deviceID == "static-token" {
		return nil
	}
	return e[0].Revoked(deviceID)
}

// authenticated lets a request through only with a paired device's token
// in the Authorization header, and tells the handler which device it is.
// A token anywhere else (the URL, a cookie) is never looked at: URLs end
// up in logs and histories.
func authenticated(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearer(r)
		if !ok || auth == nil {
			unauthorized(w)
			return
		}
		device, ok := auth.Authenticate(token)
		if !ok {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(devices.WithCaller(r.Context(), device)))
	})
}

func bearer(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	token = strings.TrimSpace(token)
	return token, ok && token != ""
}

func unauthorized(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, "this device isn't paired with BRUV")
}

// writeJSON answers one of the plain (non-RPC) routes. Nothing they say
// may be kept by a cache: some of it is a token.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// bodyTime is the longest a request's body may take to arrive.
const bodyTime = 60 * time.Second

// readJSON reads a request's JSON body into v: at most max bytes, sent
// within bodyTime, and sent as JSON. Insisting on the JSON content type
// means a page on another site can't post here without asking first
// (a preflight), which cors refuses.
func readJSON(w http.ResponseWriter, r *http.Request, max int64, v any) error {
	if media, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); !strings.EqualFold(strings.TrimSpace(media), "application/json") {
		return errNotJSON
	}
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(bodyTime))
	defer func() { _ = rc.SetReadDeadline(time.Time{}) }()
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, max)).Decode(v)
}

var errNotJSON = errors.New("the request must be JSON")

// clientAddr is the address a request came from, as the connection says:
// never a forwarding header, which the caller writes.
func clientAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limiter counts what each caller did lately and says when it is too
// much: a fixed number in a sliding window.
type limiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu   sync.Mutex
	hits map[string][]time.Time
}

func newLimiter(max int, window time.Duration, now func() time.Time) *limiter {
	return &limiter{max: max, window: window, now: now, hits: map[string][]time.Time{}}
}

// over says whether key has used up its allowance.
func (l *limiter) over(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recentLocked(key)) >= l.max
}

// add counts one against key.
func (l *limiter) add(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits[key] = append(l.recentLocked(key), l.now())
}

// take counts one against key unless it is already over.
func (l *limiter) take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.recentLocked(key)
	if len(recent) >= l.max {
		return false
	}
	l.hits[key] = append(recent, l.now())
	return true
}

// recentLocked is key's hits still inside the window; older ones (and
// callers with none left) are forgotten, so the map can't grow for ever.
func (l *limiter) recentLocked(key string) []time.Time {
	now := l.now()
	for k, times := range l.hits {
		kept := times[:0]
		for _, t := range times {
			if now.Sub(t) < l.window {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(l.hits, k)
		} else {
			l.hits[k] = kept
		}
	}
	return l.hits[key]
}
