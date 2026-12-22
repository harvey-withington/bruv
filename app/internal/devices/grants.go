package devices

import (
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// A grant is a device of its own kind: an outside assistant (an MCP
// client) that signed in with OAuth and may use one vault's board tools
// and nothing else. It holds two tokens: an access token that lasts an
// hour, and a refresh token that gets the next pair and is spent doing
// so. Both are kept only as hashes, like a device's token. It is listed
// and revoked like any device; revoking it ends both tokens.

// AccessLife is how long a grant's access token works.
const AccessLife = time.Hour

// Tokens are what a grant is given: shown to it once, kept here only as
// hashes.
type Tokens struct {
	Access    string
	Refresh   string
	ExpiresAt time.Time
}

// ErrBadRefresh is a refresh token that isn't a grant's current one: spent
// already, revoked, or never given.
var ErrBadRefresh = core.Errorf(core.ErrUnauthorized, "that refresh token isn't valid")

// Grant pairs an assistant called name for vault's board tools and gives
// it its tokens. The caller has already decided it may come in.
func (r *Registry) Grant(name, vault string) (Device, Tokens, error) {
	name = CleanName(name)
	if name == "" {
		name = "Assistant"
	}
	if vault == "" {
		return Device{}, Tokens{}, core.Errorf(core.ErrInvalid, "a grant needs a vault")
	}
	id, err := r.randomHex(8)
	if err != nil {
		return Device{}, Tokens{}, err
	}
	tokens, err := r.newTokens()
	if err != nil {
		return Device{}, Tokens{}, err
	}
	now := r.now().UTC()
	rec := record{
		ID: id, Name: name, Scope: scopeGrant, Vault: vault,
		TokenHash: hashToken(tokens.Access), RefreshHash: hashToken(tokens.Refresh), AccessExpires: tokens.ExpiresAt,
		CreatedAt: now, LastSeenAt: now,
	}
	r.mu.Lock()
	r.records = append(r.records, rec)
	if err := r.saveLocked(); err != nil {
		r.records = r.records[:len(r.records)-1]
		r.mu.Unlock()
		return Device{}, Tokens{}, err
	}
	r.mu.Unlock()
	r.changed()
	return rec.device(), tokens, nil
}

// Refresh spends a grant's refresh token for a new pair. The old access
// token stops working too.
func (r *Registry) Refresh(refresh string) (Device, Tokens, error) {
	if refresh == "" {
		return Device{}, Tokens{}, ErrBadRefresh
	}
	tokens, err := r.newTokens()
	if err != nil {
		return Device{}, Tokens{}, err
	}
	hash := hashToken(refresh)
	r.mu.Lock()
	found := -1
	for i := range r.records {
		if r.records[i].Scope == scopeGrant && sameHash(r.records[i].RefreshHash, hash) {
			found = i
		}
	}
	if found < 0 {
		r.mu.Unlock()
		return Device{}, Tokens{}, ErrBadRefresh
	}
	rec := &r.records[found]
	old := *rec
	rec.TokenHash, rec.RefreshHash, rec.AccessExpires = hashToken(tokens.Access), hashToken(tokens.Refresh), tokens.ExpiresAt
	rec.LastSeenAt = r.now().UTC()
	if err := r.saveLocked(); err != nil {
		*rec = old
		r.mu.Unlock()
		return Device{}, Tokens{}, err
	}
	device := rec.device()
	r.mu.Unlock()
	return device, tokens, nil
}

// AuthenticateTools finds who a token belongs to when it is used on a
// vault's board tools: a paired device, or a grant for that vault whose
// access token hasn't run out.
func (r *Registry) AuthenticateTools(token, vault string) (Device, bool) {
	if device, ok := r.Authenticate(token); ok {
		return device, true
	}
	if token == "" {
		return Device{}, false
	}
	hash := hashToken(token)
	r.mu.Lock()
	defer r.mu.Unlock()
	found := -1
	for i := range r.records {
		if r.records[i].Scope == scopeGrant && sameHash(r.records[i].TokenHash, hash) {
			found = i
		}
	}
	if found < 0 {
		return Device{}, false
	}
	rec := &r.records[found]
	now := r.now().UTC()
	if rec.Vault != vault || !now.Before(rec.AccessExpires) {
		return Device{}, false
	}
	if now.Sub(rec.LastSeenAt) > seenEvery {
		rec.LastSeenAt = now
		_ = r.saveLocked()
	}
	return rec.device(), true
}

func (r *Registry) newTokens() (Tokens, error) {
	access, err := r.randomHex(tokenBytes)
	if err != nil {
		return Tokens{}, err
	}
	refresh, err := r.randomHex(tokenBytes)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, Refresh: refresh, ExpiresAt: r.now().UTC().Add(AccessLife)}, nil
}
