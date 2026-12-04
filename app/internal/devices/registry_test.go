package devices

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// clock is a time a test moves by hand.
type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newClock() *clock { return &clock{t: time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)} }

func open(t *testing.T, dir string, c *clock) *Registry {
	t.Helper()
	r, err := Open(dir, Options{Now: c.now})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func bootstrapToken(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, BootstrapFile))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(raw))
}

func wantCode(t *testing.T, err error, code core.ErrorCode) {
	t.Helper()
	if err == nil || core.CodeOf(err) != code {
		t.Fatalf("error = %v, want one of kind %s", err, code)
	}
}

func TestOpenMakesAConnectionTokenOnce(t *testing.T) {
	dir := t.TempDir()
	open(t, dir, newClock())
	first := bootstrapToken(t, dir)
	if len(first) != 64 {
		t.Fatalf("connection token = %q, want 32 bytes as hex", first)
	}
	open(t, dir, newClock())
	if again := bootstrapToken(t, dir); again != first {
		t.Error("a second start must keep the connection token")
	}
}

func TestTheConnectionTokenEnrolsButIsNoDevice(t *testing.T) {
	dir := t.TempDir()
	r := open(t, dir, newClock())
	bootstrap := bootstrapToken(t, dir)

	if _, ok := r.Authenticate(bootstrap); ok {
		t.Fatal("the connection token must not reach the API")
	}
	if got := r.List(); len(got) != 0 {
		t.Fatalf("the connection token is listed as a device: %+v", got)
	}

	device, token, err := r.Enrol(bootstrap, "  Harvey's\n phone  ")
	if err != nil {
		t.Fatal(err)
	}
	if device.Name != "Harvey's phone" || len(token) != 64 {
		t.Fatalf("device = %+v, token of %d characters", device, len(token))
	}
	if got, ok := r.Authenticate(token); !ok || got.ID != device.ID {
		t.Fatalf("the new device's token should work, got %+v %v", got, ok)
	}

	// A device's token is not the connection token.
	_, _, err = r.Enrol(token, "another")
	wantCode(t, err, core.ErrUnauthorized)
	_, _, err = r.Enrol("", "another")
	wantCode(t, err, core.ErrUnauthorized)
	_, _, err = r.Enrol("nope", "another")
	wantCode(t, err, core.ErrUnauthorized)
}

func TestTokensAreStoredOnlyAsHashes(t *testing.T) {
	dir := t.TempDir()
	r := open(t, dir, newClock())
	_, token, err := r.Add("phone")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, devicesFile))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(token)) || bytes.Contains(raw, []byte(bootstrapToken(t, dir))) {
		t.Fatal("devices.json holds a token in the clear")
	}
	if !bytes.Contains(raw, []byte(hashToken(token))) {
		t.Fatal("devices.json should hold the token's hash")
	}
}

func TestDevicesSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	c := newClock()
	_, token, err := open(t, dir, c).Add("phone")
	if err != nil {
		t.Fatal(err)
	}
	if device, ok := open(t, dir, c).Authenticate(token); !ok || device.Name != "phone" {
		t.Fatalf("after a restart: %+v %v", device, ok)
	}
}

func TestRenameAndRevoke(t *testing.T) {
	r := open(t, t.TempDir(), newClock())
	changes := 0
	r.OnChange(func() { changes++ })
	device, token, err := r.Add("phone")
	if err != nil {
		t.Fatal(err)
	}

	renamed, err := r.Rename(device.ID, " Pixel ")
	if err != nil || renamed.Name != "Pixel" {
		t.Fatalf("rename = %+v, %v", renamed, err)
	}
	_, err = r.Rename(device.ID, " \n ")
	wantCode(t, err, core.ErrInvalid)
	_, err = r.Rename("nope", "x")
	wantCode(t, err, core.ErrNotFound)

	revoked := r.Revoked(device.ID)
	select {
	case <-revoked:
		t.Fatal("a paired device isn't revoked yet")
	default:
	}
	if err := r.Revoke(device.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-revoked:
	default:
		t.Fatal("revoking must close what the device has open")
	}
	if _, ok := r.Authenticate(token); ok {
		t.Fatal("a revoked device's token must stop working at once")
	}
	select {
	case <-r.Revoked(device.ID):
	default:
		t.Fatal("a device that is gone is revoked for anyone who asks later")
	}
	wantCode(t, r.Revoke(device.ID), core.ErrNotFound)
	if changes != 3 {
		t.Errorf("changes told = %d, want 3 (paired, renamed, revoked)", changes)
	}
}

func TestTheConnectionTokenCanBeNeitherRenamedNorRevoked(t *testing.T) {
	dir := t.TempDir()
	r := open(t, dir, newClock())
	var file registryFile
	raw, _ := os.ReadFile(filepath.Join(dir, devicesFile))
	if err := json.Unmarshal(raw, &file); err != nil || len(file.Devices) != 1 {
		t.Fatalf("devices.json = %s (%v)", raw, err)
	}
	id := file.Devices[0].ID
	wantCode(t, r.Revoke(id), core.ErrNotFound)
	_, err := r.Rename(id, "x")
	wantCode(t, err, core.ErrNotFound)
}

func TestLastSeenIsSavedAtMostOnceAMinute(t *testing.T) {
	dir := t.TempDir()
	c := newClock()
	r := open(t, dir, c)
	device, token, _ := r.Add("phone")
	paired := device.LastSeenAt

	c.advance(30 * time.Second)
	r.Authenticate(token)
	if got := r.List()[0].LastSeenAt; !got.Equal(paired) {
		t.Fatalf("last seen moved after 30s: %v", got)
	}
	c.advance(31 * time.Second)
	r.Authenticate(token)
	if got := r.List()[0].LastSeenAt; !got.Equal(paired.Add(61 * time.Second)) {
		t.Fatalf("last seen = %v, want a minute on", got)
	}
	// And it reached the disk.
	if got := open(t, dir, c).List()[0].LastSeenAt; !got.Equal(paired.Add(61 * time.Second)) {
		t.Fatalf("saved last seen = %v", got)
	}
}

func TestListIsMostRecentlySeenFirst(t *testing.T) {
	c := newClock()
	r := open(t, t.TempDir(), c)
	_, oldToken, _ := r.Add("old")
	c.advance(time.Hour)
	r.Add("new")
	if got := r.List(); got[0].Name != "new" || got[1].Name != "old" {
		t.Fatalf("list = %+v", got)
	}
	c.advance(time.Hour)
	r.Authenticate(oldToken)
	if got := r.List(); got[0].Name != "old" {
		t.Fatalf("after the old one called: %+v", got)
	}
}

func TestSelfEnrolKeepsOneDeviceAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	c := newClock()
	path := filepath.Join(dir, "clientdata", "device-token.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	first, err := open(t, dir, c).SelfEnrol(path, "Desktop app")
	if err != nil {
		t.Fatal(err)
	}
	r := open(t, dir, c)
	second, err := r.SelfEnrol(path, "Desktop app")
	if err != nil || second != first || len(r.List()) != 1 {
		t.Fatalf("second start: same token %v, devices %d, err %v", second == first, len(r.List()), err)
	}

	// Revoked: the kept token is stale, so the window is paired afresh.
	if err := r.Revoke(r.List()[0].ID); err != nil {
		t.Fatal(err)
	}
	third, err := r.SelfEnrol(path, "Desktop app")
	if err != nil || third == first || len(r.List()) != 1 {
		t.Fatalf("after a revoke: new token %v, devices %d, err %v", third != first, len(r.List()), err)
	}
}

// A 1.0 data folder: devices.json and bootstrap-token.txt as 1.0 wrote
// them. Both must load as they are.
func TestAVersionOneFolderLoadsUnchanged(t *testing.T) {
	dir := t.TempDir()
	bootstrap, phone := strings.Repeat("b", 64), strings.Repeat("a", 64)
	v1 := `{
  "devices": [
    {"id": "0b0e7d0c-4f0f-4a43-9d38-3f1c8f5f3b11", "name": "bootstrap", "token_hash": "` + hashToken(bootstrap) + `", "scope": "bootstrap", "created_at": "2026-01-02T03:04:05Z", "last_seen_at": "2026-01-02T03:04:05Z"},
    {"id": "6f6a3c52-7a57-4b0a-8f0e-2f2f8a1f9c22", "name": "desktop-local", "token_hash": "` + hashToken(phone) + `", "scope": "device", "created_at": "2026-01-02T03:04:06Z", "last_seen_at": "2026-11-30T10:00:00Z"}
  ]
}`
	if err := os.WriteFile(filepath.Join(dir, devicesFile), []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, BootstrapFile), []byte(bootstrap+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	r := open(t, dir, newClock())
	if got := bootstrapToken(t, dir); got != bootstrap {
		t.Fatal("a 1.0 connection token must be kept")
	}
	device, ok := r.Authenticate(phone)
	if !ok || device.ID != "6f6a3c52-7a57-4b0a-8f0e-2f2f8a1f9c22" || device.Name != "desktop-local" {
		t.Fatalf("the 1.0 device: %+v %v", device, ok)
	}
	if _, _, err := r.Enrol(bootstrap, "new"); err != nil {
		t.Fatalf("the 1.0 connection token should still enrol: %v", err)
	}
}

func TestALostConnectionTokenIsReplacedAndDevicesKept(t *testing.T) {
	dir := t.TempDir()
	c := newClock()
	r := open(t, dir, c)
	_, token, _ := r.Add("phone")
	old := bootstrapToken(t, dir)

	for name, damage := range map[string]func(){
		"the file is gone":         func() { os.Remove(filepath.Join(dir, BootstrapFile)) },
		"the file holds another's": func() { os.WriteFile(filepath.Join(dir, BootstrapFile), []byte("someone-elses\n"), 0o600) },
	} {
		damage()
		r = open(t, dir, c)
		fresh := bootstrapToken(t, dir)
		if fresh == old || fresh == "someone-elses" {
			t.Fatalf("%s: the connection token wasn't replaced", name)
		}
		if _, _, err := r.Enrol(old, "x"); err == nil {
			t.Fatalf("%s: the old connection token still enrols", name)
		}
		if _, _, err := r.Enrol("someone-elses", "x"); err == nil {
			t.Fatalf("%s: a token that was only in the file enrols", name)
		}
		if _, ok := r.Authenticate(token); !ok {
			t.Fatalf("%s: a paired device was lost", name)
		}
		old = fresh
	}
}

func TestTheEarliestSharedTokenBecomesADevice(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, legacyFile), []byte("old-shared-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := open(t, dir, newClock())
	if device, ok := r.Authenticate("old-shared-token"); !ok || device.Name != "legacy-desktop" {
		t.Fatalf("legacy token: %+v %v", device, ok)
	}
	if _, _, err := r.Enrol("old-shared-token", "x"); err == nil {
		t.Fatal("the legacy token must not be able to add devices")
	}
}

func TestADamagedDeviceListIsAnErrorNotAFreshStart(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, devicesFile), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, Options{}); err == nil {
		t.Fatal("a devices.json that can't be read must not be replaced")
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, devicesFile)); string(raw) != "{not json" {
		t.Fatal("the damaged file was overwritten")
	}
}

func TestARandomSourceThatFailsPairsNothing(t *testing.T) {
	dir := t.TempDir()
	r := open(t, dir, newClock())
	r.random = bytes.NewReader(nil)
	if _, _, err := r.Add("phone"); err == nil {
		t.Fatal("no randomness, no token")
	}
	if len(r.List()) != 0 {
		t.Fatal("a device was added without a token")
	}
}

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"  Pixel  8 ":             "Pixel 8",
		"a\tb\r\nc":               "a b c",
		"\x00\x1b[31mred":         "[31mred",
		strings.Repeat("é", 50):   strings.Repeat("é", MaxNameLen),
		strings.Repeat("ab ", 20): strings.TrimSpace(strings.Repeat("ab ", 20)[:MaxNameLen]),
	} {
		if got := CleanName(in); got != want {
			t.Errorf("CleanName(%q) = %q, want %q", in, got, want)
		}
	}
}
