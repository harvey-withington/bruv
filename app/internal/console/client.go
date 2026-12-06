package console

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// callTimeout bounds one call; the event stream has none.
const callTimeout = 30 * time.Second

// Client is the console's connection to one server, as a paired device.
type Client struct {
	url      string
	identity Identity
	http     *http.Client
	stream   *http.Client
}

// ErrNotRunning is what Connect fails with when nothing answers at the
// server's address. It is compared with errors.Is.
var ErrNotRunning = core.Errorf(core.ErrUnavailable, "BRUV Server isn't running")

func notRunning(url string) error {
	return fmt.Errorf("%w: nothing answers at %s", ErrNotRunning, url)
}

// Connect is a client for the server at serverURL as this machine's
// console: with the token kept for that server in data's client zone,
// once the server has said it still works; with none, or one that was
// revoked, the console pairs itself again over loopback and keeps the
// new token. serverURL must be a loopback address for that (see Locate).
func Connect(ctx context.Context, data datadir.Dir, serverURL string) (*Client, error) {
	store, err := OpenIdentities(data)
	if err != nil {
		return nil, err
	}
	c := newClient(serverURL, Identity{})
	if _, err := c.Version(ctx); err != nil {
		return nil, err
	}
	if saved, ok, err := store.Get(c.url); err != nil {
		return nil, err
	} else if ok {
		c.identity = saved
		_, err := c.GetBuildInfo(ctx)
		if err == nil {
			return c, nil
		}
		if core.CodeOf(err) != core.ErrUnauthorized {
			return nil, err
		}
		// Unpaired since: pair again.
	}
	if c.identity, err = c.localPair(ctx, DeviceName()); err != nil {
		return nil, err
	}
	if err := store.Put(c.url, c.identity); err != nil {
		return nil, fmt.Errorf("keeping the console's token: %w", err)
	}
	return c, nil
}

func newClient(serverURL string, identity Identity) *Client {
	return &Client{url: strings.TrimRight(serverURL, "/"), identity: identity, http: &http.Client{Timeout: callTimeout}, stream: &http.Client{}}
}

// LocalPair pairs another program on this computer (the desktop app,
// say) with the server at serverURL, as the console pairs itself: over
// loopback, with no code. The program keeps the token where it keeps its
// own; serverURL must be a loopback address.
func LocalPair(ctx context.Context, serverURL, deviceName string) (Identity, error) {
	c := newClient(serverURL, Identity{})
	if _, err := c.Version(ctx); err != nil {
		return Identity{}, err
	}
	return c.localPair(ctx, devices.CleanName(deviceName))
}

// Running is nil when a BRUV Server answers at serverURL; ErrNotRunning
// when nothing does.
func Running(ctx context.Context, serverURL string) error {
	_, err := newClient(serverURL, Identity{}).Version(ctx)
	return err
}

// StillPaired reports whether the server at serverURL still knows a
// device token. A server that can't be asked is an error, not a no.
func StillPaired(ctx context.Context, serverURL, token string) (bool, error) {
	_, err := newClient(serverURL, Identity{DeviceToken: token}).GetBuildInfo(ctx)
	if core.CodeOf(err) == core.ErrUnauthorized {
		return false, nil
	}
	return err == nil, err
}

// URL is the server's address.
func (c *Client) URL() string { return c.url }

// Device is the console as the server knows it (its token left out).
func (c *Client) Device() (id, name string) { return c.identity.DeviceID, c.identity.DeviceName }

// ServerVersion is what /version says, as far as the console needs it.
type ServerVersion struct {
	app.BuildInfo
	Protocol     int      `json:"protocol"`
	Capabilities []string `json:"capabilities"`
}

// Version asks the server what it is. It needs no token, so it is also
// how to tell whether a server is running at all.
func (c *Client) Version(ctx context.Context) (ServerVersion, error) {
	var out ServerVersion
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+"/version", nil)
	if err != nil {
		return out, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return out, notRunning(c.url)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil || out.Version == "" {
		return out, core.Errorf(core.ErrUnavailable, "what answers at %s isn't BRUV Server", c.url)
	}
	return out, nil
}

// localPair pairs the console with no code: the server allows it only
// for a call from its own machine (see remote's /auth/local-pair). It
// calls as the server's own page would, since that is the one Origin a
// program on the machine may claim.
func (c *Client) localPair(ctx context.Context, name string) (Identity, error) {
	body, _ := json.Marshal(map[string]string{"device_name": name})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/auth/local-pair", bytes.NewReader(body))
	if err != nil {
		return Identity{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.url)
	resp, err := c.http.Do(req)
	if err != nil {
		return Identity{}, notRunning(c.url)
	}
	defer resp.Body.Close()
	var out struct {
		DeviceToken string `json:"device_token"`
		DeviceID    string `json:"device_id"`
		DeviceName  string `json:"device_name"`
		Error       string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out)
	switch {
	case resp.StatusCode == http.StatusOK && out.DeviceToken != "":
		return Identity{DeviceID: out.DeviceID, DeviceName: out.DeviceName, DeviceToken: out.DeviceToken, PairedAt: time.Now()}, nil
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed:
		return Identity{}, core.Errorf(core.ErrUnauthorized, "the server at %s doesn't let programs on its computer pair (it was started with -local-pair=false)", c.url)
	case out.Error != "":
		return Identity{}, core.Errorf(core.ErrUnauthorized, "the server at %s wouldn't pair this console: %s", c.url, out.Error)
	}
	return Identity{}, core.Errorf(core.ErrUnauthorized, "the server at %s wouldn't pair this console (%s)", c.url, resp.Status)
}

// call runs one ServerAPI method and decodes its result into out (nil
// for none).
func (c *Client) call(ctx context.Context, method string, out any, params ...any) error {
	if params == nil {
		params = []any{}
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/server/rpc", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.identity.DeviceToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return notRunning(c.url)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return core.Errorf(core.ErrUnauthorized, "this console isn't paired with the server at %s", c.url)
	}
	var answer struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
			Data    *struct {
				Code core.ErrorCode `json:"code"`
			} `json:"data"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return core.Errorf(core.ErrInternal, "the server's answer to %s can't be read: %v", method, err)
	}
	if answer.Error != nil {
		code := core.ErrInternal
		if answer.Error.Data != nil && answer.Error.Data.Code != "" {
			code = answer.Error.Data.Code
		}
		return core.Errorf(code, "%s", answer.Error.Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(answer.Result, out)
}

// GetBuildInfo is the server's build.
func (c *Client) GetBuildInfo(ctx context.Context) (app.BuildInfo, error) {
	var out app.BuildInfo
	return out, c.call(ctx, "GetBuildInfo", &out)
}

// CreatePairing opens a pairing code. address is where the new device
// reaches the server; "" uses the server's "Address devices use"
// setting, and with neither the pairing has no link or QR code.
func (c *Client) CreatePairing(ctx context.Context, address string) (devices.Pairing, error) {
	var out devices.Pairing
	return out, c.call(ctx, "CreatePairing", &out, app.PairingDraft{Address: address})
}

// DeletePairing closes the open pairing code.
func (c *Client) DeletePairing(ctx context.Context) error {
	return c.call(ctx, "DeletePairing", nil)
}

// ListPairingRequests lists the devices waiting to be allowed.
func (c *Client) ListPairingRequests(ctx context.Context) ([]devices.PairingRequest, error) {
	var out []devices.PairingRequest
	return out, c.call(ctx, "ListPairingRequests", &out)
}

// ApplyPairingRequest allows a waiting device.
func (c *Client) ApplyPairingRequest(ctx context.Context, id string) (devices.Device, error) {
	var out devices.Device
	return out, c.call(ctx, "ApplyPairingRequest", &out, id)
}

// DeletePairingRequest turns a waiting device away.
func (c *Client) DeletePairingRequest(ctx context.Context, id string) error {
	return c.call(ctx, "DeletePairingRequest", nil, id)
}

// GetPreferences is the server's preferences.
func (c *Client) GetPreferences(ctx context.Context) (settings.Preferences, error) {
	var out settings.Preferences
	return out, c.call(ctx, "GetPreferences", &out)
}

// UpdatePreferences changes the server's preferences.
func (c *Client) UpdatePreferences(ctx context.Context, edit settings.PreferencesEdit) (settings.Preferences, error) {
	var out settings.Preferences
	return out, c.call(ctx, "UpdatePreferences", &out, edit)
}

// ListDeviceAddresses lists the addresses a new device might reach the
// server at, the "Address devices use" setting first.
func (c *Client) ListDeviceAddresses(ctx context.Context) ([]app.DeviceAddress, error) {
	var out []app.DeviceAddress
	return out, c.call(ctx, "ListDeviceAddresses", &out)
}

// Watch tells of changes on the server's own event feed: a value each
// time one of topics is published, and each time the feed (re)connects,
// since what it missed meanwhile is unknown. It reconnects until ctx
// ends, then closes the channel. A value waiting to be read stands for
// any that come before it is.
func (c *Client) Watch(ctx context.Context, topics ...string) <-chan struct{} {
	changed := make(chan struct{}, 1)
	notify := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	go func() {
		defer close(changed)
		for ctx.Err() == nil {
			_ = c.follow(ctx, topics, notify)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}()
	return changed
}

// follow reads the event feed until it ends.
func (c *Client) follow(ctx context.Context, topics []string, notify func()) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+"/server/events", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.identity.DeviceToken)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := c.stream.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		topic, ok := strings.CutPrefix(lines.Text(), "event: ")
		if !ok {
			continue
		}
		if topic == "ready" || topic == "reset" || slices.Contains(topics, topic) {
			notify()
		}
	}
	return lines.Err()
}
