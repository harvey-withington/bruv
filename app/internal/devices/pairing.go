package devices

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"io"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// Pairing by code: a device that is already paired opens a code, shown
// as a link and a QR code, that lasts a few minutes and works once. The
// new device sends the code with its name (Request) and is given a
// secret to collect the answer with; someone at a paired device sees
// "Allow <name>?" and answers (Answer); the new device, waiting in Claim,
// gets its own token. Knowing the code is not enough to get in, and
// being allowed is not enough without the claim secret.

const (
	pairLife   = 5 * time.Minute // how long a code works
	answerLife = 5 * time.Minute // how long a request waits for Allow
	// ClaimWait is how long one Claim waits before saying "not yet".
	ClaimWait = 25 * time.Second
	// claimGrace is how long an answer can be collected again after it
	// was first handed over: the reply may have been lost on the way, and
	// the device asks again.
	claimGrace = time.Minute
	maxBadTry  = 10 // wrong codes a minute, per caller, before Request pauses
	badWindow  = time.Minute
	// codeAlphabet leaves out what reads alike (0/O, 1/I/L).
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	codeLength   = 10
)

// Pairing is an open pairing code, for the device that will show it.
type Pairing struct {
	Code string `json:"code"`
	// URL is the link a new device opens, the code in its fragment (so
	// it is never sent to a server or written to a log). Empty when the
	// server's address wasn't given.
	URL string `json:"url,omitempty"`
	// QR is the link as a QR code: a PNG data URL. Empty like URL.
	QR string `json:"qr,omitempty"`
	// ExpiresAt is when the code stops working.
	ExpiresAt time.Time `json:"expires_at"`
}

// PairingRequest is a device that gave the code and is waiting to be
// allowed.
type PairingRequest struct {
	ID string `json:"id"`
	// Name is what the device calls itself.
	Name string `json:"name"`
	// Address is where it called from, as the server saw it.
	Address string `json:"address,omitempty"`
	// Local is true when it called from the server's own machine.
	Local bool `json:"local,omitempty"`
	// ExpiresAt is when it stops waiting.
	ExpiresAt time.Time `json:"expires_at"`
	// For is set when what asks is an assistant signing in (OAuth) for
	// one vault's board tools, not a whole device.
	For *GrantFor `json:"for,omitempty"`
}

// Label is how a request is named where it is answered (the tray, bruv
// pair): its name, and what it asks for when it is an assistant's
// sign-in.
func (r PairingRequest) Label() string {
	if r.For == nil {
		return r.Name
	}
	return r.Name + " (the board tools of " + r.For.VaultName + " only)"
}

// GrantFor is what an assistant signing in asks for: one vault's board
// tools.
type GrantFor struct {
	// Client is what the assistant calls itself ("Claude Code").
	Client    string `json:"client"`
	VaultID   string `json:"vault_id"`
	VaultName string `json:"vault_name"`
}

// What a pairing call can fail with. They are compared with errors.Is.
var (
	ErrBadCode   = core.Errorf(core.ErrUnauthorized, "that pairing code isn't valid any more; show a new one on a paired device")
	ErrTooMany   = core.Errorf(core.ErrUnavailable, "too many wrong codes; wait a minute")
	ErrNoRequest = core.Errorf(core.ErrNotFound, "no such pairing request")
	ErrAnswered  = core.Errorf(core.ErrConflict, "that request was already answered")
	ErrDenied    = core.Errorf(core.ErrUnauthorized, "this device wasn't allowed")
	ErrPending   = core.Errorf(core.ErrUnavailable, "waiting to be allowed on a paired device")
)

type pending struct {
	PairingRequest
	claim   string        // the device's secret for collecting the answer
	answer  chan struct{} // closed once answered
	allowed bool
	device  Device
	token   string
	// collected is when the answer was first handed over; zero until then.
	collected time.Time
}

// Pairer runs pairing by code for one registry.
type Pairer struct {
	devices *Registry
	now     func() time.Time
	// claimWait is ClaimWait, shortened by tests.
	claimWait time.Duration

	mu       sync.Mutex
	code     string
	expires  time.Time
	waiting  map[string]*pending
	bad      map[string][]time.Time // each caller's recent wrong codes
	onChange func()
}

// NewPairer pairs devices into registry, by its clock.
func NewPairer(registry *Registry) *Pairer {
	return &Pairer{devices: registry, now: registry.now, claimWait: ClaimWait, waiting: map[string]*pending{}, bad: map[string][]time.Time{}}
}

// OnChange sets what is told when the waiting requests change. It is
// called outside the pairer's lock.
func (p *Pairer) OnChange(fn func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onChange = fn
}

func (p *Pairer) changed() {
	p.mu.Lock()
	fn := p.onChange
	p.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// newCode is codeLength letters of codeAlphabet, each equally likely
// (bytes that would favour some are drawn again).
func (p *Pairer) newCode() (string, error) {
	out := make([]byte, 0, codeLength)
	limit := byte(256 - 256%len(codeAlphabet))
	var b [1]byte
	for len(out) < codeLength {
		if _, err := io.ReadFull(p.devices.random, b[:]); err != nil {
			return "", err
		}
		if b[0] < limit {
			out = append(out, codeAlphabet[int(b[0])%len(codeAlphabet)])
		}
	}
	return string(out), nil
}

// Start opens a new code, replacing any open one. address is where
// devices reach this server ("https://bruv.example"); with it the result
// carries a link and its QR code.
func (p *Pairer) Start(address string) (Pairing, error) {
	base, err := CleanAddress(address)
	if err != nil {
		return Pairing{}, err
	}
	code, err := p.newCode()
	if err != nil {
		return Pairing{}, err
	}
	p.mu.Lock()
	p.code = code
	p.expires = p.now().Add(pairLife)
	out := Pairing{Code: code, ExpiresAt: p.expires}
	p.mu.Unlock()
	if base == "" {
		return out, nil
	}
	out.URL = base + "/#/pair/" + code
	png, err := qrcode.Encode(out.URL, qrcode.Medium, 320)
	if err != nil {
		return Pairing{}, err
	}
	out.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	return out, nil
}

// CleanAddress is a server address a link can be built on: http or
// https, a host, nothing after the path.
func CleanAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", nil
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", core.Errorf(core.ErrInvalid, "%q isn't an address a device can open", address)
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/"), nil
}

// Cancel closes the open code.
func (p *Pairer) Cancel() {
	p.mu.Lock()
	p.code = ""
	p.mu.Unlock()
}

// Request is a device, calling from an address, asking to pair with a
// code under a name. The code is spent whatever the answer turns out to
// be. Wrong codes count against the caller only while a code is open:
// with none open there is nothing to guess.
func (p *Pairer) Request(from, code, name string, local bool) (id, claim string, err error) {
	return p.request(from, code, name, local, nil)
}

// RequestGrant is Request for an assistant signing in: allowed, it is
// paired with nothing, and ClaimGrant says so; the sign-in makes the grant.
func (p *Pairer) RequestGrant(from, code, name string, local bool, grant GrantFor) (id, claim string, err error) {
	return p.request(from, code, name, local, &grant)
}

func (p *Pairer) request(from, code, name string, local bool, grant *GrantFor) (id, claim string, err error) {
	name = CleanName(name)
	if name == "" {
		return "", "", core.Errorf(core.ErrInvalid, "give this device a name")
	}
	id, err = p.devices.randomHex(8)
	if err != nil {
		return "", "", err
	}
	claim, err = p.devices.randomHex(tokenBytes)
	if err != nil {
		return "", "", err
	}

	p.mu.Lock()
	now := p.now()
	p.forgetLocked(now)
	if len(p.bad[from]) >= maxBadTry {
		p.mu.Unlock()
		return "", "", ErrTooMany
	}
	open := p.code != "" && now.Before(p.expires)
	given := strings.ToUpper(strings.TrimSpace(code))
	if !open || subtle.ConstantTimeCompare([]byte(given), []byte(p.code)) != 1 {
		if open {
			p.bad[from] = append(p.bad[from], now)
		}
		p.mu.Unlock()
		return "", "", ErrBadCode
	}
	p.code = "" // one use
	p.waiting[id] = &pending{
		PairingRequest: PairingRequest{ID: id, Name: name, Address: from, Local: local, ExpiresAt: now.Add(answerLife), For: grant},
		claim:          claim,
		answer:         make(chan struct{}),
	}
	p.mu.Unlock()
	p.changed()
	return id, claim, nil
}

// forgetLocked drops wrong codes older than the window and requests past
// their time. A device that was allowed but never collected its token
// (it gave up waiting) is revoked, so the list holds no device nobody
// has the token of.
func (p *Pairer) forgetLocked(now time.Time) {
	for from, times := range p.bad {
		if times = slices.DeleteFunc(times, func(t time.Time) bool { return now.Sub(t) >= badWindow }); len(times) == 0 {
			delete(p.bad, from)
		} else {
			p.bad[from] = times
		}
	}
	for id, r := range p.waiting {
		if !r.collected.IsZero() {
			if !now.Before(r.collected.Add(claimGrace)) {
				delete(p.waiting, id)
			}
			continue
		}
		if now.Before(r.ExpiresAt.Add(p.claimWait)) {
			continue
		}
		delete(p.waiting, id)
		if r.allowed && r.For == nil {
			_ = p.devices.Revoke(r.device.ID)
		}
	}
}

// Requests lists the devices waiting to be allowed, soonest to expire
// first.
func (p *Pairer) Requests() []PairingRequest {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	p.forgetLocked(now)
	out := []PairingRequest{}
	for _, r := range p.waiting {
		if !r.answered() && now.Before(r.ExpiresAt) {
			out = append(out, r.PairingRequest)
		}
	}
	slices.SortFunc(out, func(a, b PairingRequest) int {
		if c := a.ExpiresAt.Compare(b.ExpiresAt); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

func (r *pending) answered() bool {
	select {
	case <-r.answer:
		return true
	default:
		return false
	}
}

// Answer allows or denies a waiting device. Allowed, it is paired there
// and then; its token waits for its Claim. An assistant signing in is
// paired with nothing here: its sign-in makes its grant.
func (p *Pairer) Answer(id string, allow bool) (Device, error) {
	p.mu.Lock()
	now := p.now()
	p.forgetLocked(now)
	r, ok := p.waiting[id]
	if !ok || !now.Before(r.ExpiresAt) {
		p.mu.Unlock()
		return Device{}, ErrNoRequest
	}
	if r.answered() {
		p.mu.Unlock()
		return Device{}, ErrAnswered
	}
	var err error
	switch {
	case allow && r.For != nil:
		r.device, r.allowed = Device{Name: r.Name}, true
	case allow:
		r.device, r.token, err = p.devices.Add(r.Name)
		r.allowed = err == nil
	}
	close(r.answer)
	device := r.device
	p.mu.Unlock()
	p.changed()
	return device, err
}

// Claim waits (up to ClaimWait) for the answer to a request. Allowed, it
// hands the token over, and will again for a minute (a reply can be lost
// on the way) before the request is forgotten; still unanswered, it
// fails with ErrPending and the device asks again.
func (p *Pairer) Claim(ctx context.Context, id, claim string) (Device, string, error) {
	return p.claim(ctx, id, claim, false)
}

// ClaimGrant is Claim for a RequestGrant: it says whether the assistant
// was allowed, and under what name. Neither claim collects the other's
// kind of request.
func (p *Pairer) ClaimGrant(ctx context.Context, id, claim string) (Device, error) {
	device, _, err := p.claim(ctx, id, claim, true)
	return device, err
}

func (p *Pairer) claim(ctx context.Context, id, claim string, grant bool) (Device, string, error) {
	p.mu.Lock()
	p.forgetLocked(p.now())
	r, ok := p.waiting[id]
	ok = ok && (r.For != nil) == grant
	// Compared even when the request is unknown, so a wrong id and a
	// wrong secret take the same time.
	secret := ""
	if ok {
		secret = r.claim
	}
	if subtle.ConstantTimeCompare([]byte(claim), []byte(secret)) != 1 || !ok {
		p.mu.Unlock()
		return Device{}, "", ErrNoRequest
	}
	wait := p.claimWait
	p.mu.Unlock()

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-r.answer:
	case <-timer.C:
		return Device{}, "", ErrPending
	case <-ctx.Done():
		return Device{}, "", ErrPending
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if _, still := p.waiting[id]; !still {
		return Device{}, "", ErrNoRequest // timed out
	}
	// Kept for a moment rather than forgotten: a caller that went away
	// while waiting may be the one this answer is handed to, and the
	// device, asking again, must still get it.
	if r.collected.IsZero() {
		r.collected = p.now()
	}
	if !r.allowed {
		return Device{}, "", ErrDenied
	}
	return r.device, r.token, nil
}
