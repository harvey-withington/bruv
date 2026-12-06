package remote

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/devices"
)

// The ways a device gets its token. None of these routes takes a paired
// device's token (the caller has none yet); each asks for a proof of its
// own, and every one of them answers a new device the same way.
//
//	POST /pair/request     {code, name}                  -> {id, claim}
//	POST /pair/claim       {id, claim}                   -> paired, or 202 while waiting
//	POST /auth/enrol       {bootstrap_token, device_name} -> paired
//	POST /auth/local-pair  {device_name}                 -> paired (this machine only)
//
// Pairing by code is the usual way: a paired device shows a code, the new
// one sends it and waits to be allowed (see devices.Pairer). Enrol is for
// whoever can read the server's connection token off its disk: the first
// device of a headless server. Local pair is for a browser or extension
// on the server's own machine.

// paired is what a device is told when it gets in. The token is in no
// other response and in no log.
type paired struct {
	DeviceToken string `json:"device_token"`
	DeviceID    string `json:"device_id"`
	DeviceName  string `json:"device_name"`
}

const (
	// maxPairBody caps a pairing request: a code and a name.
	maxPairBody = 4 << 10
	// A caller may get the connection token wrong this often a minute.
	maxBadEnrol = 10
	// A machine may pair itself this often a minute, so a looping script
	// can't fill the device list.
	maxLocalPair = 5
	limitWindow  = time.Minute
)

type pairRoutes struct {
	devices   *devices.Registry
	pairer    *devices.Pairer
	origins   []string // other local pages that may pair themselves
	localPair bool
	badEnrol  *limiter
	localPace *limiter
}

func newPairRoutes(svc *app.Service, opts Options) *pairRoutes {
	return &pairRoutes{
		devices:   svc.Devices(),
		pairer:    svc.Pairer(),
		origins:   opts.LocalPairOrigins,
		localPair: opts.LocalPair,
		badEnrol:  newLimiter(maxBadEnrol, limitWindow, opts.Now),
		localPace: newLimiter(maxLocalPair, limitWindow, opts.Now),
	}
}

func (p *pairRoutes) mount(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("POST /pair/request", wrap(http.HandlerFunc(p.request)))
	mux.Handle("POST /pair/claim", wrap(http.HandlerFunc(p.claim)))
	mux.Handle("POST /auth/enrol", wrap(http.HandlerFunc(p.enrol)))
	if p.localPair {
		mux.Handle("POST /auth/local-pair", wrap(http.HandlerFunc(p.local)))
	}
}

func (p *pairRoutes) request(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	id, claim, err := p.pairer.Request(clientAddr(r), in.Code, in.Name, sameMachine(r))
	if err != nil {
		writePairError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "claim": claim})
}

func (p *pairRoutes) claim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Claim string `json:"claim"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	device, token, err := p.pairer.Claim(r.Context(), in.ID, in.Claim)
	if err != nil {
		writePairError(w, err)
		return
	}
	writePaired(w, device, token)
}

func (p *pairRoutes) enrol(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BootstrapToken string `json:"bootstrap_token"`
		DeviceName     string `json:"device_name"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	// 1.0 clients send the token in the header as well as the body;
	// either is enough.
	if in.BootstrapToken == "" {
		in.BootstrapToken, _ = bearer(r)
	}
	from := clientAddr(r)
	if p.badEnrol.over(from) {
		writeError(w, http.StatusTooManyRequests, "too many wrong connection tokens; wait a minute")
		return
	}
	device, token, err := p.devices.Enrol(in.BootstrapToken, in.DeviceName)
	if err != nil {
		if core.CodeOf(err) == core.ErrUnauthorized {
			p.badEnrol.add(from)
		}
		writePairError(w, err)
		return
	}
	writePaired(w, device, token)
}

// local pairs a browser or extension on the server's own machine with no
// code and no token. Being able to read the connection token's file is
// what proves a local program may pair; a browser can't read files, so
// this takes the next best proof, that the request truly starts on this
// machine. Each check stops one way of faking that:
//
//  1. The connection comes from loopback: another machine never does.
//  2. No forwarding headers: a reverse proxy on this machine (tailscale
//     serve, say) makes a remote request arrive from loopback, and
//     stamps these on it.
//  3. The Host is a loopback name: a page that rebinds its own DNS name
//     to 127.0.0.1 still sends that name as the Host.
//  4. The Origin is a browser extension's (no web page can claim one),
//     this server's own page, or a loopback page the operator listed.
//     No Origin at all is refused: a program that isn't a browser can
//     read the token file like any other.
func (p *pairRoutes) local(w http.ResponseWriter, r *http.Request) {
	switch {
	case !isLoopbackAddr(r.RemoteAddr):
		writeError(w, http.StatusForbidden, "local pairing is for this machine only")
		return
	case hasForwardingHeaders(r):
		writeError(w, http.StatusForbidden, "local pairing refuses requests sent through a proxy")
		return
	case !isLoopbackHost(r.Host):
		writeError(w, http.StatusForbidden, "local pairing needs a loopback address")
		return
	case !p.trustedLocalOrigin(r.Header.Get("Origin"), r.Host):
		writeError(w, http.StatusForbidden, "local pairing needs a page or extension on this machine")
		return
	}
	var in struct {
		DeviceName string `json:"device_name"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	if !p.localPace.take(clientAddr(r)) {
		writeError(w, http.StatusTooManyRequests, "too many local pairings; wait a minute")
		return
	}
	if devices.CleanName(in.DeviceName) == "" {
		in.DeviceName = "Local device"
	}
	device, token, err := p.devices.Add(in.DeviceName)
	if err != nil {
		writePairError(w, err)
		return
	}
	writePaired(w, device, token)
}

func readPairBody(w http.ResponseWriter, r *http.Request, v any) bool {
	err := readJSON(w, r, maxPairBody, v)
	switch {
	case errors.Is(err, errNotJSON):
		writeError(w, http.StatusUnsupportedMediaType, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, "the request isn't valid JSON")
	}
	return err == nil
}

func writePaired(w http.ResponseWriter, device devices.Device, token string) {
	writeJSON(w, http.StatusOK, paired{DeviceToken: token, DeviceID: device.ID, DeviceName: device.Name})
}

// writePairError answers a failed pairing call. Only messages written for
// the user go out; anything else is an internal error and says no more.
func writePairError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, devices.ErrPending):
		status = http.StatusAccepted
	case errors.Is(err, devices.ErrTooMany):
		status = http.StatusTooManyRequests
	case errors.Is(err, devices.ErrBadCode), errors.Is(err, devices.ErrDenied):
		status = http.StatusForbidden
	case core.CodeOf(err) == core.ErrNotFound:
		status = http.StatusNotFound
	case core.CodeOf(err) == core.ErrInvalid:
		status = http.StatusBadRequest
	case core.CodeOf(err) == core.ErrUnauthorized:
		status = http.StatusUnauthorized
	}
	if status == http.StatusInternalServerError {
		writeError(w, status, "BRUV couldn't pair this device")
		return
	}
	writeError(w, status, err.Error())
}

// sameMachine says whether a request starts on the server's own machine,
// as far as the connection can tell.
func sameMachine(r *http.Request) bool {
	return isLoopbackAddr(r.RemoteAddr) && !hasForwardingHeaders(r)
}

func isLoopbackAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isLoopbackHost says whether a Host header (or a URL's host) names this
// machine: localhost or a loopback address, with or without a port.
func isLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Proxied says whether a request reached a server on loopback through
// something else on this computer: a reverse proxy, or Tailscale Serve.
// Such a request says so in its headers, or names a host other than this
// computer; a browser or program here talking to the server directly
// does neither.
func Proxied(r *http.Request) bool {
	return hasForwardingHeaders(r) || !isLoopbackHost(r.Host)
}

func hasForwardingHeaders(r *http.Request) bool {
	for _, name := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-Ip", "Forwarded", "Via"} {
		if r.Header.Get(name) != "" {
			return true
		}
	}
	return false
}

func (p *pairRoutes) trustedLocalOrigin(origin, host string) bool {
	if origin == "" {
		return false
	}
	if strings.HasPrefix(origin, "chrome-extension://") || strings.HasPrefix(origin, "moz-extension://") {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || !isLoopbackHost(u.Host) {
		return false
	}
	// This server's own page, or a loopback page (a dev server) the
	// operator has listed. Any other local page stays out: it could be
	// anything that happens to be listening on this machine.
	return strings.EqualFold(u.Host, host) || slices.Contains(p.origins, origin)
}
