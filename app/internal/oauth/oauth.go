// Package oauth lets an MCP client sign in to a vault's board tools with
// OAuth 2.1 and PKCE (decision 0013), so its config holds BRUV's address
// and no token. Someone approves each sign-in the way a new device is
// approved: in a browser that is already paired with this server, or with
// a pairing code that a paired device then allows. What it gets is a
// grant (devices.Registry.Grant): tokens for that vault's tools alone.
//
// The package knows nothing of HTTP; internal/remote serves it.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

const (
	// KeyFile holds the key client ids are signed with, in the server zone.
	KeyFile = "oauth-key.txt"
	// requestLife is how long a sign-in waits to be approved.
	requestLife = 10 * time.Minute
	// codeLife is how long the code an approval gives works. Long enough
	// to paste the address into the assistant by hand, when the browser is
	// on another device than the assistant and can't reach its loopback
	// redirect.
	codeLife = 5 * time.Minute
	// maxRequests caps the sign-ins waiting at once: anyone who can reach
	// the server can start one.
	maxRequests = 64
	keyBytes    = 32
	codeBytes   = 32
)

// Error is a refusal, worded for an OAuth client (RFC 6749 5.2).
type Error struct {
	Code        string
	Description string
}

func (e *Error) Error() string { return e.Code + ": " + e.Description }

// What a sign-in can fail with besides an *Error.
var (
	// ErrNoRequest is a sign-in that isn't waiting: never started, out of
	// time, or approved already.
	ErrNoRequest = errors.New("that sign-in isn't waiting any more; start it again from the assistant")
	// ErrNotThisPairing is a pairing claim for another sign-in.
	ErrNotThisPairing = errors.New("that pairing request is for another sign-in")
)

// Vaults says whether there is a vault with an id, and its name.
type Vaults func(id string) (name string, ok bool)

// Options are what a test replaces; the zero value is the real thing.
type Options struct {
	Now    func() time.Time
	Random io.Reader
}

// Server runs sign-ins for one BRUV server.
type Server struct {
	devices *devices.Registry
	pairer  *devices.Pairer
	vaults  Vaults
	key     []byte
	now     func() time.Time
	random  io.Reader

	mu       sync.Mutex
	requests map[string]*request
	codes    map[string]*issued // by the code's hash
}

// request is a sign-in waiting to be approved.
type request struct {
	Pending
	clientID  string
	redirect  string
	state     string
	challenge string
	resource  string
	// pairing is the pairing request it waits on, when it is approved by
	// a pairing code.
	pairing string
	// answer is where the browser goes once it is answered: kept, so a
	// reply lost on the way can be asked for again.
	answer string
}

// issued is a code an approval gave, waiting to be exchanged.
type issued struct {
	clientID  string
	redirect  string
	challenge string
	resource  string
	vault     string
	name      string
	expires   time.Time
}

// Pending is a sign-in as the approval page shows it.
type Pending struct {
	ID string `json:"id"`
	// Client is what the assistant calls itself.
	Client    string `json:"client"`
	VaultID   string `json:"vault_id"`
	VaultName string `json:"vault_name"`
	// ReturnsTo is where the browser goes after: the redirect's host, or
	// its scheme for an app's own.
	ReturnsTo string    `json:"returns_to"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Open runs sign-ins for registry, its key kept in keyPath (made on first
// use).
func Open(keyPath string, registry *devices.Registry, pairer *devices.Pairer, vaults Vaults, opts Options) (*Server, error) {
	s := &Server{devices: registry, pairer: pairer, vaults: vaults, now: opts.Now, random: opts.Random, requests: map[string]*request{}, codes: map[string]*issued{}}
	if s.now == nil {
		s.now = time.Now
	}
	if s.random == nil {
		s.random = rand.Reader
	}
	key, err := s.loadKey(keyPath)
	if err != nil {
		return nil, err
	}
	s.key = key
	return s, nil
}

func (s *Server) loadKey(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		if key, err := hex.DecodeString(strings.TrimSpace(string(raw))); err == nil && len(key) == keyBytes {
			return key, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, keyBytes)
	if _, err := io.ReadFull(s.random, key); err != nil {
		return nil, err
	}
	if err := fsutil.WriteFileAtomic(path, []byte(hex.EncodeToString(key)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

// Register registers a client (RFC 7591) and returns its id.
func (s *Server) Register(name string, redirects []string) (string, Client, error) {
	return s.register(name, redirects)
}

// AuthorizeParams are an authorization request's (RFC 6749 4.1.1, with
// PKCE and RFC 8707's resource).
type AuthorizeParams struct {
	ResponseType  string
	ClientID      string
	RedirectURI   string
	State         string
	Challenge     string
	ChallengeMode string
	Resource      string
}

// Refusal is an authorization request refused after its client and
// redirect checked out: the browser is sent back to the client with it.
type Refusal struct {
	Redirect string
}

func (r *Refusal) Error() string {
	return "the sign-in was refused; the browser goes back to " + r.Redirect
}

// Authorize starts a sign-in. A request whose client or redirect don't
// check out is an *Error, shown in the browser and never redirected: the
// redirect can't be trusted. Anything else wrong with it is a *Refusal,
// sent back to the client.
func (s *Server) Authorize(p AuthorizeParams) (Pending, error) {
	client, err := s.client(p.ClientID)
	if err != nil {
		return Pending{}, err
	}
	redirect, ok := client.redirectFor(p.RedirectURI)
	if !ok {
		return Pending{}, &Error{Code: "invalid_request", Description: "that redirect_uri isn't one this client registered"}
	}
	refuse := func(code, description string) (Pending, error) {
		return Pending{}, &Refusal{Redirect: withQuery(redirect, url.Values{"error": {code}, "error_description": {description}, "state": {p.State}})}
	}
	if p.ResponseType != "code" {
		return refuse("unsupported_response_type", "only response_type=code is supported")
	}
	if p.ChallengeMode != "S256" || !validVerifierShape(p.Challenge) {
		return refuse("invalid_request", "PKCE with code_challenge_method=S256 is required")
	}
	vault, ok := VaultOf(p.Resource)
	name := ""
	if ok {
		name, ok = s.vaults(vault)
	}
	if !ok {
		return refuse("invalid_target", "resource must be a vault's board tools on this server: <address>/repos/<vault id>/mcp")
	}
	id, err := s.randomHex(16)
	if err != nil {
		return Pending{}, err
	}
	r := &request{
		Pending:  Pending{ID: id, Client: client.Name, VaultID: vault, VaultName: name, ReturnsTo: returnsTo(redirect), ExpiresAt: s.now().Add(requestLife)},
		clientID: p.ClientID, redirect: redirect, state: p.State, challenge: p.Challenge, resource: p.Resource,
	}
	s.mu.Lock()
	s.forgetLocked()
	if len(s.requests) >= maxRequests {
		s.dropOldestLocked()
	}
	s.requests[id] = r
	s.mu.Unlock()
	return r.Pending, nil
}

// Request is a waiting sign-in, for the approval page.
func (s *Server) Request(id string) (Pending, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.waitingLocked(id)
	if err != nil {
		return Pending{}, err
	}
	return r.Pending, nil
}

// Allow approves a sign-in, as someone at a paired device: the assistant
// is to be called name. It returns where the browser goes next, the code
// in it.
func (s *Server) Allow(id, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.waitingLocked(id)
	if err != nil {
		return "", err
	}
	return s.allowLocked(r, name)
}

// Deny turns a sign-in away. It returns where the browser goes next.
func (s *Server) Deny(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.waitingLocked(id)
	if err != nil {
		return "", err
	}
	return s.denyLocked(r), nil
}

// RequestPairing asks, with a pairing code from a paired device, for that
// device to approve a sign-in. What it returns is collected by
// ClaimPairing.
func (s *Server) RequestPairing(id, from, code, name string, local bool) (pairing, claim string, err error) {
	s.mu.Lock()
	r, err := s.waitingLocked(id)
	if err != nil {
		s.mu.Unlock()
		return "", "", err
	}
	grant := devices.GrantFor{Client: r.Client, VaultID: r.VaultID, VaultName: r.VaultName}
	s.mu.Unlock()

	pairing, claim, err = s.pairer.RequestGrant(from, code, name, local, grant)
	if err != nil {
		return "", "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, err := s.waitingLocked(id); err == nil {
		r.pairing = pairing
	}
	return pairing, claim, nil
}

// ClaimPairing waits, like devices.Pairer.Claim, for the paired device's
// answer to a RequestPairing, and returns where the browser goes next:
// back to the client with a code, or with access_denied.
func (s *Server) ClaimPairing(ctx context.Context, id, pairing, claim string) (string, error) {
	s.mu.Lock()
	r, err := s.waitingLocked(id)
	if err == nil && (r.pairing == "" || r.pairing != pairing) {
		err = ErrNotThisPairing
	}
	s.mu.Unlock()
	if err != nil {
		return "", err
	}

	device, err := s.pairer.ClaimGrant(ctx, pairing, claim)
	s.mu.Lock()
	defer s.mu.Unlock()
	r, waitErr := s.waitingLocked(id)
	switch {
	case errors.Is(err, devices.ErrDenied) && waitErr == nil:
		return s.denyLocked(r), nil
	case err != nil:
		return "", err
	case waitErr != nil:
		return "", waitErr
	}
	return s.allowLocked(r, device.Name)
}

// waitingLocked is a sign-in still waiting, or one answered a moment ago
// (its answer is kept until it runs out).
func (s *Server) waitingLocked(id string) (*request, error) {
	s.forgetLocked()
	r, ok := s.requests[id]
	if !ok {
		return nil, ErrNoRequest
	}
	return r, nil
}

func (s *Server) allowLocked(r *request, name string) (string, error) {
	if r.answer != "" {
		return r.answer, nil
	}
	code, err := s.randomHex(codeBytes)
	if err != nil {
		return "", err
	}
	if name = devices.CleanName(name); name == "" {
		name = r.Client
	}
	s.codes[hashOf(code)] = &issued{clientID: r.clientID, redirect: r.redirect, challenge: r.challenge, resource: r.resource, vault: r.VaultID, name: name, expires: s.now().Add(codeLife)}
	r.answer = withQuery(r.redirect, url.Values{"code": {code}, "state": {r.state}})
	r.ExpiresAt = s.now().Add(codeLife)
	return r.answer, nil
}

func (s *Server) denyLocked(r *request) string {
	if r.answer == "" {
		r.answer = withQuery(r.redirect, url.Values{"error": {"access_denied"}, "error_description": {"the sign-in wasn't allowed"}, "state": {r.state}})
		r.ExpiresAt = s.now().Add(codeLife)
	}
	return r.answer
}

// Exchange spends a code for a grant's tokens (RFC 6749 4.1.3): the code
// once, with the verifier its challenge was made from, by the client and
// for the redirect it was given to.
func (s *Server) Exchange(code, verifier, clientID, redirect, resource string) (devices.Device, devices.Tokens, error) {
	bad := &Error{Code: "invalid_grant", Description: "that code isn't valid: it was used already, ran out, or is another client's"}
	s.mu.Lock()
	s.forgetLocked()
	hash := hashOf(code)
	c, ok := s.codes[hash]
	delete(s.codes, hash) // once, whatever happens next
	s.mu.Unlock()
	if !ok || c.clientID != clientID || (redirect != "" && redirect != c.redirect) || (resource != "" && resource != c.resource) {
		return devices.Device{}, devices.Tokens{}, bad
	}
	if !validVerifierShape(verifier) || subtle.ConstantTimeCompare([]byte(challengeOf(verifier)), []byte(c.challenge)) != 1 {
		return devices.Device{}, devices.Tokens{}, &Error{Code: "invalid_grant", Description: "the code_verifier doesn't match the code_challenge"}
	}
	return s.devices.Grant(c.name, c.vault)
}

// Refresh spends a refresh token for the next pair (RFC 6749 6).
func (s *Server) Refresh(refresh string) (devices.Device, devices.Tokens, error) {
	device, tokens, err := s.devices.Refresh(refresh)
	if errors.Is(err, devices.ErrBadRefresh) {
		return devices.Device{}, devices.Tokens{}, &Error{Code: "invalid_grant", Description: "that refresh token isn't valid; sign in again"}
	}
	return device, tokens, err
}

// forgetLocked drops sign-ins and codes past their time.
func (s *Server) forgetLocked() {
	now := s.now()
	for id, r := range s.requests {
		if !now.Before(r.ExpiresAt) {
			delete(s.requests, id)
		}
	}
	for hash, c := range s.codes {
		if !now.Before(c.expires) {
			delete(s.codes, hash)
		}
	}
}

func (s *Server) dropOldestLocked() {
	oldest := ""
	for id, r := range s.requests {
		if oldest == "" || r.ExpiresAt.Before(s.requests[oldest].ExpiresAt) {
			oldest = id
		}
	}
	delete(s.requests, oldest)
}

func (s *Server) randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(s.random, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// VaultOf is the vault a resource names: its path is /repos/<id>/mcp,
// on whatever address the client reaches this server by.
func VaultOf(resource string) (string, bool) {
	u, err := url.Parse(resource)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	rest, ok := strings.CutPrefix(strings.TrimSuffix(u.Path, "/"), "/repos/")
	vault, ok2 := strings.CutSuffix(rest, "/mcp")
	if !ok || !ok2 || vault == "" || strings.Contains(vault, "/") {
		return "", false
	}
	return vault, true
}

// validVerifierShape is RFC 7636's 43 to 128 unreserved characters, which
// an S256 challenge (43 characters of base64url) also is.
func validVerifierShape(v string) bool {
	if len(v) < 43 || len(v) > 128 {
		return false
	}
	for _, c := range v {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", c)) {
			return false
		}
	}
	return true
}

func challengeOf(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func hashOf(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// withQuery adds values to a redirect, keeping what its query had;
// empty ones are left out.
func withQuery(redirect string, values url.Values) string {
	u, err := url.Parse(redirect)
	if err != nil {
		return redirect
	}
	q := u.Query()
	for k, vs := range values {
		if len(vs) > 0 && vs[0] != "" {
			q.Set(k, vs[0])
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// returnsTo is where a redirect takes the browser, said briefly: its host
// for a web address, its scheme for an app's own.
func returnsTo(redirect string) string {
	u, err := url.Parse(redirect)
	if err != nil {
		return redirect
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		return u.Host
	}
	return u.Scheme + ":"
}
