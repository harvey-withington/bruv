// Package devices says which devices may use a BRUV server and how a new
// one gets in. Each paired device has its own token, shown to it once and
// kept here only as a hash; a device is paired by a code another device
// shows it (Pairer), by the server's connection token (Enrol), or by being
// the app's own window (SelfEnrol). The transports ask this package who a
// token belongs to; it knows nothing of HTTP.
package devices

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// The registry's files, in the data folder's server zone. They are 1.0's,
// name for name and field for field, so a 1.0 folder loads as it is.
const (
	devicesFile = "devices.json"
	// BootstrapFile holds the connection token: whoever can read it may
	// add a device.
	BootstrapFile = "bootstrap-token.txt"
	// legacyFile is the single shared token of the earliest 1.0 builds.
	legacyFile = "auth-token.txt"
)

const (
	scopeBootstrap = "bootstrap" // the connection token: may enrol, nothing else
	scopeDevice    = "device"    // a paired device: everything else
	scopeGrant     = "grant"     // an assistant's sign-in: one vault's board tools (grants.go)

	// seenEvery is how often a device's last-seen time is saved.
	seenEvery = time.Minute
	// MaxNameLen is the longest a device name may be, in characters.
	MaxNameLen = 40
	// tokenBytes is the size of a token before it is written as hex.
	tokenBytes = 32
)

// Device is a paired device, as the settings list shows it.
type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// CreatedAt is when it was paired.
	CreatedAt time.Time `json:"created_at"`
	// LastSeenAt is when it last called, to the minute.
	LastSeenAt time.Time `json:"last_seen_at"`
	// Current is true for the device that asked for the list.
	Current bool `json:"current,omitempty"`
	// Vault is set for an assistant that signed in for one vault's board
	// tools (an OAuth grant): it may use those and nothing else.
	Vault string `json:"vault,omitempty"`
}

// record is a device as devices.json holds it. The token itself is never
// stored: TokenHash is its SHA-256, which is enough for 32 random bytes.
type record struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	TokenHash  string    `json:"token_hash"`
	Scope      string    `json:"scope"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	// A grant's (grants.go): its vault, its refresh token's hash, and when
	// its access token (TokenHash) runs out.
	Vault         string    `json:"vault,omitempty"`
	RefreshHash   string    `json:"refresh_hash,omitempty"`
	AccessExpires time.Time `json:"access_expires,omitzero"`
}

func (r record) device() Device {
	return Device{ID: r.ID, Name: r.Name, CreatedAt: r.CreatedAt, LastSeenAt: r.LastSeenAt, Vault: r.Vault}
}

// listed is a record the device list shows: a paired device or a grant,
// never the connection token.
func (r record) listed() bool { return r.Scope == scopeDevice || r.Scope == scopeGrant }

type registryFile struct {
	Devices []record `json:"devices"`
}

// Options are what a test replaces; the zero value is the real thing.
type Options struct {
	Now    func() time.Time
	Random io.Reader // where tokens, ids and codes come from: crypto/rand
}

// Registry is the list of paired devices.
type Registry struct {
	dir    string
	now    func() time.Time
	random io.Reader

	mu       sync.Mutex
	records  []record
	gone     map[string]chan struct{} // closed when the device is revoked
	onChange func()
}

// Open loads the registry kept in dir, making the connection token on
// first use. A devices.json that can't be read is an error, never a
// reason to start again empty: that would lock every device out.
func Open(dir string, opts Options) (*Registry, error) {
	r := &Registry{dir: dir, now: opts.Now, random: opts.Random, gone: map[string]chan struct{}{}}
	if r.now == nil {
		r.now = time.Now
	}
	if r.random == nil {
		r.random = rand.Reader
	}
	raw, err := os.ReadFile(filepath.Join(dir, devicesFile))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		var file registryFile
		if err := json.Unmarshal(raw, &file); err != nil {
			return nil, core.Errorf(core.ErrInternal, "the device list (%s) can't be read: %v", devicesFile, err)
		}
		r.records = file.Devices
	}

	changed := r.adoptLegacyToken()
	fresh, err := r.ensureBootstrap()
	if err != nil {
		return nil, err
	}
	if changed || fresh {
		if err := r.saveLocked(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// adoptLegacyToken keeps the earliest 1.0 installs working: with no
// devices yet, their one shared token becomes a device. It never becomes
// the connection token, which would let it add devices.
func (r *Registry) adoptLegacyToken() bool {
	if len(r.records) > 0 {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, legacyFile))
	token := strings.TrimSpace(string(raw))
	if err != nil || token == "" {
		return false
	}
	now := r.now().UTC()
	id, err := r.randomHex(8)
	if err != nil {
		return false
	}
	r.records = append(r.records, record{ID: id, Name: "legacy-desktop", TokenHash: hashToken(token), Scope: scopeDevice, CreatedAt: now, LastSeenAt: now})
	return true
}

// ensureBootstrap makes sure the connection token on disk is the one the
// list knows, writing a new one when either is missing or they disagree.
// Paired devices are untouched either way.
func (r *Registry) ensureBootstrap() (changed bool, err error) {
	path := r.BootstrapPath()
	if raw, err := os.ReadFile(path); err == nil {
		hash := hashToken(strings.TrimSpace(string(raw)))
		if slices.ContainsFunc(r.records, func(rec record) bool { return rec.Scope == scopeBootstrap && sameHash(rec.TokenHash, hash) }) {
			return false, nil
		}
	}
	token, err := r.randomHex(tokenBytes)
	if err != nil {
		return false, err
	}
	id, err := r.randomHex(8)
	if err != nil {
		return false, err
	}
	if err := fsutil.WriteFileAtomic(path, []byte(token+"\n"), 0o600); err != nil {
		return false, err
	}
	now := r.now().UTC()
	r.records = slices.DeleteFunc(r.records, func(rec record) bool { return rec.Scope == scopeBootstrap })
	r.records = append(r.records, record{ID: id, Name: scopeBootstrap, TokenHash: hashToken(token), Scope: scopeBootstrap, CreatedAt: now, LastSeenAt: now})
	return true, nil
}

// BootstrapPath is the file holding the connection token.
func (r *Registry) BootstrapPath() string { return filepath.Join(r.dir, BootstrapFile) }

// OnChange sets what is told when the list changes (paired, renamed,
// revoked). It is called outside the registry's lock.
func (r *Registry) OnChange(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onChange = fn
}

func (r *Registry) changed() {
	r.mu.Lock()
	fn := r.onChange
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// saveLocked writes the list. The caller holds r.mu (or is Open).
func (r *Registry) saveLocked() error {
	raw, err := json.MarshalIndent(registryFile{Devices: r.records}, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(r.dir, devicesFile), raw, 0o600)
}

// Authenticate finds the paired device a token belongs to and notes that
// it was seen. The connection token is not a device: it authenticates
// nothing but Enrol.
func (r *Registry) Authenticate(token string) (Device, bool) {
	if token == "" {
		return Device{}, false
	}
	hash := hashToken(token)
	r.mu.Lock()
	defer r.mu.Unlock()
	// Every entry is compared, match or not, so the time taken says
	// nothing about where (or whether) the token was found.
	found := -1
	for i := range r.records {
		if sameHash(r.records[i].TokenHash, hash) && r.records[i].Scope == scopeDevice {
			found = i
		}
	}
	if found < 0 {
		return Device{}, false
	}
	rec := &r.records[found]
	if now := r.now().UTC(); now.Sub(rec.LastSeenAt) > seenEvery {
		rec.LastSeenAt = now
		// Last-seen is a courtesy: a disk that won't take it must not
		// lock the device out.
		_ = r.saveLocked()
	}
	return rec.device(), true
}

// Revoked is closed when the device is no longer paired, so whatever it
// has open (an event stream) can end at once.
func (r *Registry) Revoked(id string) <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.ContainsFunc(r.records, func(rec record) bool { return rec.ID == id && rec.listed() }) {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	ch, ok := r.gone[id]
	if !ok {
		ch = make(chan struct{})
		r.gone[id] = ch
	}
	return ch
}

// Enrol pairs a device for whoever holds the connection token, and
// returns the device's own token: the only time it is ever seen.
func (r *Registry) Enrol(bootstrapToken, name string) (Device, string, error) {
	if !r.isBootstrap(bootstrapToken) {
		return Device{}, "", core.Errorf(core.ErrUnauthorized, "that connection token isn't this server's")
	}
	return r.Add(name)
}

func (r *Registry) isBootstrap(token string) bool {
	if token == "" {
		return false
	}
	hash := hashToken(token)
	r.mu.Lock()
	defer r.mu.Unlock()
	ok := false
	for _, rec := range r.records {
		if sameHash(rec.TokenHash, hash) && rec.Scope == scopeBootstrap {
			ok = true
		}
	}
	return ok
}

// Add pairs a device and returns its token. The caller has already
// decided the device may come in.
func (r *Registry) Add(name string) (Device, string, error) {
	name = CleanName(name)
	if name == "" {
		name = "Unnamed device"
	}
	token, err := r.randomHex(tokenBytes)
	if err != nil {
		return Device{}, "", err
	}
	id, err := r.randomHex(8)
	if err != nil {
		return Device{}, "", err
	}
	now := r.now().UTC()
	rec := record{ID: id, Name: name, TokenHash: hashToken(token), Scope: scopeDevice, CreatedAt: now, LastSeenAt: now}

	r.mu.Lock()
	r.records = append(r.records, rec)
	if err := r.saveLocked(); err != nil {
		r.records = r.records[:len(r.records)-1]
		r.mu.Unlock()
		return Device{}, "", err
	}
	r.mu.Unlock()
	r.changed()
	return rec.device(), token, nil
}

// SelfEnrol is the token of one of this process's own clients (the
// desktop window): the one kept at tokenPath while it still works,
// otherwise a new device called name, its token kept there so restarts
// don't pile up devices. A token that can't be kept is still returned,
// for this run.
func (r *Registry) SelfEnrol(tokenPath, name string) (string, error) {
	if raw, err := os.ReadFile(tokenPath); err == nil {
		kept := strings.TrimSpace(string(raw))
		if _, ok := r.Authenticate(kept); ok {
			return kept, nil
		}
	}
	_, token, err := r.Add(name)
	if err != nil {
		return "", err
	}
	_ = fsutil.WriteFileAtomic(tokenPath, []byte(token+"\n"), 0o600)
	return token, nil
}

// List is the paired devices, most recently seen first.
func (r *Registry) List() []Device {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Device{}
	for _, rec := range r.records {
		if rec.listed() {
			out = append(out, rec.device())
		}
	}
	slices.SortStableFunc(out, func(a, b Device) int { return b.LastSeenAt.Compare(a.LastSeenAt) })
	return out
}

// Get is one paired device.
func (r *Registry) Get(id string) (Device, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.indexLocked(id)
	if i < 0 {
		return Device{}, errNoDevice(id)
	}
	return r.records[i].device(), nil
}

// Rename gives a device another name.
func (r *Registry) Rename(id, name string) (Device, error) {
	name = CleanName(name)
	if name == "" {
		return Device{}, core.Errorf(core.ErrInvalid, "a device needs a name")
	}
	r.mu.Lock()
	i := r.indexLocked(id)
	if i < 0 {
		r.mu.Unlock()
		return Device{}, errNoDevice(id)
	}
	old := r.records[i].Name
	r.records[i].Name = name
	if err := r.saveLocked(); err != nil {
		r.records[i].Name = old
		r.mu.Unlock()
		return Device{}, err
	}
	out := r.records[i].device()
	r.mu.Unlock()
	r.changed()
	return out, nil
}

// Revoke unpairs a device: its token stops working at once and whatever
// it has open is closed.
func (r *Registry) Revoke(id string) error {
	r.mu.Lock()
	i := r.indexLocked(id)
	if i < 0 {
		r.mu.Unlock()
		return errNoDevice(id)
	}
	removed := r.records[i]
	r.records = slices.Delete(r.records, i, i+1)
	if err := r.saveLocked(); err != nil {
		r.records = slices.Insert(r.records, i, removed)
		r.mu.Unlock()
		return err
	}
	if ch, ok := r.gone[id]; ok {
		close(ch)
		delete(r.gone, id)
	}
	r.mu.Unlock()
	r.changed()
	return nil
}

// indexLocked finds a paired device or a grant; the connection token's
// entry is neither, so it can be neither renamed nor revoked.
func (r *Registry) indexLocked(id string) int {
	return slices.IndexFunc(r.records, func(rec record) bool { return rec.ID == id && rec.listed() })
}

func errNoDevice(id string) error {
	return core.Errorf(core.ErrNotFound, "no paired device with id %q", id)
}

func (r *Registry) randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(r.random, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func sameHash(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// CleanName keeps a device name to one plain line of MaxNameLen.
func CleanName(s string) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r < 32 || r == 127 }), " ")
	s = strings.Join(strings.Fields(s), " ")
	for utf8.RuneCountInString(s) > MaxNameLen {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return strings.TrimSpace(s)
}
