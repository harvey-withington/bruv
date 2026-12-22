package app

import (
	"context"
	"log/slog"

	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/events"
	"github.com/harvey-withington/bruv/app/internal/oauth"
)

// access is who may connect to this server: the paired devices, pairing
// by code, assistants signing in (OAuth), and the feed that says when
// any of them changes.
type access struct {
	devices *devices.Registry
	pairer  *devices.Pairer
	oauth   *oauth.Server
	hub     *events.Hub
}

func openAccess(data datadir.Dir, vaults oauth.Vaults) (*access, error) {
	// The registry's files sit in the server zone itself; asking for one
	// makes sure the folder is there.
	if _, err := data.Server(devices.BootstrapFile); err != nil {
		return nil, err
	}
	registry, err := devices.Open(data.Root(), devices.Options{})
	if err != nil {
		return nil, err
	}
	a := &access{devices: registry, pairer: devices.NewPairer(registry), hub: events.NewHub(0)}
	keyPath, err := data.Server(oauth.KeyFile)
	if err != nil {
		return nil, err
	}
	if a.oauth, err = oauth.Open(keyPath, registry, a.pairer, vaults, oauth.Options{}); err != nil {
		return nil, err
	}
	registry.OnChange(func() { a.hub.Publish(devices.TopicDevicesChanged, devices.DevicesChanged{}) })
	a.pairer.OnChange(func() { a.hub.Publish(devices.TopicPairingChanged, devices.PairingChanged{}) })
	return a, nil
}

func buildInfo(desktop bool) BuildInfo {
	return BuildInfo{Version: Version, Desktop: desktop, BuildDate: BuildDate, CommitDate: CommitDate}
}

// Devices is the paired devices: what a transport authenticates with.
func (s *Service) Devices() *devices.Registry { return s.access.devices }

// Pairer runs pairing by code, for the transport's pairing routes.
func (s *Service) Pairer() *devices.Pairer { return s.access.pairer }

// OAuth runs assistants' sign-ins, for the transport's OAuth routes.
func (s *Service) OAuth() *oauth.Server { return s.access.oauth }

// ServerEvents is the feed of what changes on the machine rather than in
// a vault: paired devices, pairing requests, notifications and settings.
func (s *Service) ServerEvents() *events.Hub { return s.access.hub }

// DeviceEdit changes a paired device. Nil fields are left alone.
type DeviceEdit struct {
	Name *string `json:"name,omitempty"`
}

// PairingDraft is what a pairing code is opened with.
type PairingDraft struct {
	// Address is where other devices reach this server, as the device
	// asking knows it ("https://bruv.example"). Empty, the "Address
	// devices use" setting is used. With either the pairing carries a
	// link and a QR code; with neither, only the code.
	Address string `json:"address,omitempty"`
}

// ListDevices lists the devices paired with this server, most recently
// seen first. The one that asked is marked current.
func (a *ServerAPI) ListDevices(ctx context.Context) []devices.Device {
	list := a.svc.access.devices.List()
	if caller, ok := devices.Caller(ctx); ok {
		for i := range list {
			list[i].Current = list[i].ID == caller.ID
		}
	}
	return list
}

// UpdateDevice renames a paired device.
func (a *ServerAPI) UpdateDevice(ctx context.Context, id string, edit DeviceEdit) (devices.Device, error) {
	registry := a.svc.access.devices
	device, err := registry.Get(id)
	if err == nil && edit.Name != nil {
		device, err = registry.Rename(id, *edit.Name)
	}
	if err != nil {
		return devices.Device{}, err
	}
	if caller, ok := devices.Caller(ctx); ok {
		device.Current = device.ID == caller.ID
	}
	return device, nil
}

// DeleteDevice unpairs a device: its token stops working at once and its
// open connections are closed. Unpairing the device that asks signs it
// out.
func (a *ServerAPI) DeleteDevice(id string) error {
	if err := a.svc.access.devices.Revoke(id); err != nil {
		return err
	}
	// A device that is gone is sent nothing more.
	if err := a.svc.push.Unsubscribe(id); err != nil {
		slog.Warn("push: couldn't drop the subscription of an unpaired device", "device", id, "err", err)
	}
	return nil
}

// CreatePairing opens a pairing code for a new device, replacing any
// open one. The code works once and lasts a few minutes; the device that
// uses it then waits to be allowed (ApplyPairingRequest).
func (a *ServerAPI) CreatePairing(draft PairingDraft) (devices.Pairing, error) {
	address, err := a.pairingAddress(draft.Address)
	if err != nil {
		return devices.Pairing{}, err
	}
	return a.svc.access.pairer.Start(address)
}

// DeletePairing closes the open pairing code, if there is one. Devices
// already waiting to be allowed stay waiting.
func (a *ServerAPI) DeletePairing() error {
	a.svc.access.pairer.Cancel()
	return nil
}

// ListPairingRequests lists the devices that gave the pairing code and
// are waiting to be allowed, soonest to expire first.
func (a *ServerAPI) ListPairingRequests() []devices.PairingRequest {
	return a.svc.access.pairer.Requests()
}

// ApplyPairingRequest allows a waiting device: it becomes a paired
// device and collects its own token.
func (a *ServerAPI) ApplyPairingRequest(id string) (devices.Device, error) {
	return a.svc.access.pairer.Answer(id, true)
}

// DeletePairingRequest turns a waiting device away.
func (a *ServerAPI) DeletePairingRequest(id string) error {
	_, err := a.svc.access.pairer.Answer(id, false)
	return err
}
