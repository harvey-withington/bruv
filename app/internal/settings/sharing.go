package settings

import (
	"slices"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

// What KeepAwake may be: whether the desktop app keeps the computer from
// sleeping while other devices may connect to it.
const (
	AwakeNever     = "never"
	AwakePluggedIn = "plugged_in"
	AwakeAlways    = "always"
)

var awakeModes = []string{AwakeNever, AwakePluggedIn, AwakeAlways}

// Sharing is how the desktop app shares its own server with this user's
// other devices (clientdata/sharing.json). It belongs to the computer, not
// to any server: BRUV Server on a computer of its own is shared by being
// installed.
type Sharing struct {
	// Enabled lets other devices connect: the app's server also listens
	// on the network, on the port it already has on this computer.
	Enabled bool `json:"enabled"`
	// KeepAwake is AwakeNever, AwakePluggedIn or AwakeAlways: how the app
	// keeps the computer from sleeping while sharing.
	KeepAwake string `json:"keep_awake"`
	// StartAtSignIn starts the app in the tray when the user signs in, so
	// it shares without its window being opened.
	StartAtSignIn bool `json:"start_at_sign_in"`
}

// SharingEdit changes how the app shares. Nil fields are left alone.
type SharingEdit struct {
	Enabled       *bool   `json:"enabled,omitempty"`
	KeepAwake     *string `json:"keep_awake,omitempty"`
	StartAtSignIn *bool   `json:"start_at_sign_in,omitempty"`
}

// DefaultSharing is a computer's sharing before anyone chooses: off, and
// once on, awake while plugged in, so a laptop on battery still sleeps.
func DefaultSharing() Sharing {
	return Sharing{KeepAwake: AwakePluggedIn}
}

// SharingStore is the computer's sharing settings file.
type SharingStore struct {
	file *file[Sharing]
}

// OpenSharing is the sharing settings kept in the data folder's client zone.
func OpenSharing(data datadir.Dir) (*SharingStore, error) {
	path, err := data.Client("sharing.json")
	if err != nil {
		return nil, err
	}
	return &SharingStore{file: &file[Sharing]{path: path, defaults: DefaultSharing, tidy: func(s *Sharing) {
		if !slices.Contains(awakeModes, s.KeepAwake) {
			s.KeepAwake = AwakePluggedIn
		}
	}}}, nil
}

// Get returns how the app shares.
func (s *SharingStore) Get() (Sharing, error) { return s.file.get() }

// Update applies an edit and returns the settings as saved. A KeepAwake
// that isn't one of its choices is refused, and nothing is saved.
func (s *SharingStore) Update(edit SharingEdit) (Sharing, error) {
	if edit.KeepAwake != nil && !slices.Contains(awakeModes, *edit.KeepAwake) {
		return Sharing{}, core.Errorf(core.ErrInvalid, "%q is not a way to keep the computer awake: use %s", *edit.KeepAwake, strings.Join(awakeModes, ", "))
	}
	return s.file.update(func(p *Sharing) error {
		set(&p.Enabled, edit.Enabled)
		set(&p.KeepAwake, edit.KeepAwake)
		set(&p.StartAtSignIn, edit.StartAtSignIn)
		return nil
	})
}
