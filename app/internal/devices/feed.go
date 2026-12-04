package devices

import "context"

// The topics of the server's own feed: what changes on the machine
// rather than in a vault. Each has one payload type; the contract
// generator pairs them for the frontend (ServerEvents).
const (
	// TopicDevicesChanged: a device was paired, renamed or revoked.
	// Reload the device list.
	TopicDevicesChanged = "devices.changed"
	// TopicPairingChanged: a device asked to pair, or a waiting one was
	// answered. Reload the pairing requests.
	TopicPairingChanged = "pairing.changed"
)

// DevicesChanged is TopicDevicesChanged's payload: nothing but the fact.
type DevicesChanged struct{}

// PairingChanged is TopicPairingChanged's payload: nothing but the fact.
type PairingChanged struct{}

type callerKey struct{}

// WithCaller notes which paired device a call comes from.
func WithCaller(ctx context.Context, device Device) context.Context {
	return context.WithValue(ctx, callerKey{}, device)
}

// Caller is the paired device a call comes from, if a transport said.
func Caller(ctx context.Context) (Device, bool) {
	device, ok := ctx.Value(callerKey{}).(Device)
	return device, ok
}
