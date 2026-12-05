// Package push sends notifications to the browsers that asked for them,
// over Web Push: a phone with BRUV installed to its home screen hears of
// a notification with the app closed.
//
// It keeps two files in the server's data folder: the server's own key
// pair (vapid.json, made the first time it is needed; a browser
// subscribes against its public half, and every push is signed with the
// private one) and the subscriptions, one for each device that asked.
//
// A subscription is a device's: it is filed under the paired device that
// made it, and goes when the device is unpaired or the push service says
// the browser has let it go.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

const (
	keysFile          = "vapid.json"
	subscriptionsFile = "push-subscriptions.json"

	// subject is who a push service may write to about this server. The
	// protocol wants an address; a server on someone's own network has
	// none, and push services take this. Whoever has one can put it in
	// vapid.json.
	subject = "mailto:bruv-push@local.invalid"

	// keepFor is how long a push service holds a notification for a
	// device that is off. After a day it is no longer news.
	keepFor = 24 * 60 * 60

	sendTimeout = 10 * time.Second

	// maxBody keeps a message well inside the few kilobytes a push
	// service carries.
	maxBody = 240
)

// PushSubscriptionDraft is what a browser's PushManager gave it: where
// its push service takes messages for it, and the keys they are
// encrypted to.
type PushSubscriptionDraft struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

// PushStatus is what a device needs to know to subscribe.
type PushStatus struct {
	// PublicKey is the server's key a browser subscribes against.
	PublicKey string `json:"public_key"`
	// Subscribed says whether the device that asks has a subscription
	// here.
	Subscribed bool `json:"subscribed"`
}

// Message is what a device's service worker is handed.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	// URL is where a tap on the notification goes, in the app.
	URL string `json:"url,omitempty"`
	// Tag makes a later message with the same tag replace this one.
	Tag string `json:"tag,omitempty"`
}

type keyPair struct {
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
	Subject    string `json:"subject,omitempty"`
}

type subscription struct {
	Endpoint  string    `json:"endpoint"`
	P256dh    string    `json:"p256dh"`
	Auth      string    `json:"auth"`
	CreatedAt time.Time `json:"created_at"`
}

// stored is the subscriptions file: one subscription to a device id.
type stored struct {
	Subscriptions map[string]subscription `json:"subscriptions"`
}

// Push is the server's keys and the devices subscribed to it.
type Push struct {
	mu       sync.Mutex
	keysPath string
	subsPath string
	keys     *keyPair // read or made on first use
	now      func() time.Time
	// post hands one message to a push service and returns its answer's
	// status; a seam for tests, which send nothing anywhere.
	post func(ctx context.Context, payload []byte, sub subscription, keys keyPair) (int, error)
}

// Open is the push files in the data folder's server zone. Nothing is
// read or made until it is used.
func Open(data datadir.Dir) (*Push, error) {
	keysPath, err := data.Server(keysFile)
	if err != nil {
		return nil, err
	}
	subsPath, err := data.Server(subscriptionsFile)
	if err != nil {
		return nil, err
	}
	return &Push{keysPath: keysPath, subsPath: subsPath, now: time.Now, post: post}, nil
}

// pair returns the server's keys, making them the first time. The
// caller holds the lock.
func (p *Push) pair() (keyPair, error) {
	if p.keys != nil {
		return *p.keys, nil
	}
	var keys keyPair
	raw, err := os.ReadFile(p.keysPath)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &keys); err != nil || keys.PrivateKey == "" || keys.PublicKey == "" {
			return keyPair{}, core.Errorf(core.ErrInternal, "the push keys (%s) can't be read; delete the file to have new ones made (devices then subscribe again)", p.keysPath)
		}
	case errors.Is(err, fs.ErrNotExist):
		private, public, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			return keyPair{}, err
		}
		keys = keyPair{PrivateKey: private, PublicKey: public, Subject: subject}
		raw, err := json.MarshalIndent(keys, "", "  ")
		if err != nil {
			return keyPair{}, err
		}
		// The private key signs as this server: its user's alone.
		if err := fsutil.WriteFileAtomic(p.keysPath, raw, 0o600); err != nil {
			return keyPair{}, err
		}
	default:
		return keyPair{}, err
	}
	if keys.Subject == "" {
		keys.Subject = subject
	}
	p.keys = &keys
	return keys, nil
}

// read returns the subscriptions. The caller holds the lock.
func (p *Push) read() (stored, error) {
	file := stored{Subscriptions: map[string]subscription{}}
	raw, err := os.ReadFile(p.subsPath)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return stored{}, core.Errorf(core.ErrInternal, "the push subscriptions (%s) can't be read: %v", p.subsPath, err)
	}
	if file.Subscriptions == nil {
		file.Subscriptions = map[string]subscription{}
	}
	return file, nil
}

func (p *Push) write(file stored) error {
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(p.subsPath, raw, 0o600)
}

// Status is the server's public key and whether a device is subscribed.
func (p *Push) Status(deviceID string) (PushStatus, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	keys, err := p.pair()
	if err != nil {
		return PushStatus{}, err
	}
	file, err := p.read()
	if err != nil {
		return PushStatus{}, err
	}
	_, subscribed := file.Subscriptions[deviceID]
	return PushStatus{PublicKey: keys.PublicKey, Subscribed: subscribed && deviceID != ""}, nil
}

// Subscribe files a device's subscription, in place of any it had.
func (p *Push) Subscribe(deviceID string, draft PushSubscriptionDraft) error {
	if deviceID == "" {
		return core.Errorf(core.ErrInvalid, "only a paired device can subscribe to notifications")
	}
	// A push service is always reached over HTTPS. Anything else is not
	// one, and this server will not be made to post to it.
	endpoint, err := url.Parse(strings.TrimSpace(draft.Endpoint))
	if err != nil || endpoint.Scheme != "https" || endpoint.Host == "" {
		return core.Errorf(core.ErrInvalid, "that is no push subscription: its address isn't an https one")
	}
	if draft.P256dh == "" || draft.Auth == "" {
		return core.Errorf(core.ErrInvalid, "that is no push subscription: its keys are missing")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	file, err := p.read()
	if err != nil {
		return err
	}
	file.Subscriptions[deviceID] = subscription{Endpoint: endpoint.String(), P256dh: draft.P256dh, Auth: draft.Auth, CreatedAt: p.now().UTC()}
	return p.write(file)
}

// Unsubscribe drops a device's subscription. Having none is fine.
func (p *Push) Unsubscribe(deviceID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	file, err := p.read()
	if err != nil {
		return err
	}
	if _, ok := file.Subscriptions[deviceID]; !ok {
		return nil
	}
	delete(file.Subscriptions, deviceID)
	return p.write(file)
}

// Any reports whether any device is subscribed: whether a message would
// go anywhere.
func (p *Push) Any() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	file, err := p.read()
	return err == nil && len(file.Subscriptions) > 0
}

// Send hands a message to every subscribed device's push service and
// returns how many took it. A subscription its push service says is
// gone (the browser was uninstalled, or permission taken back) is
// dropped. The error is the first other failure; the rest are logged.
func (p *Push) Send(ctx context.Context, m Message) (sent int, err error) {
	p.mu.Lock()
	keys, err := p.pair()
	if err != nil {
		p.mu.Unlock()
		return 0, err
	}
	file, err := p.read()
	p.mu.Unlock()
	if err != nil {
		return 0, err
	}
	if body := []rune(m.Body); len(body) > maxBody {
		m.Body = string(body[:maxBody-1]) + "…"
	}
	payload, err := json.Marshal(m)
	if err != nil {
		return 0, err
	}
	devices := make([]string, 0, len(file.Subscriptions))
	for id := range file.Subscriptions {
		devices = append(devices, id)
	}
	sort.Strings(devices)

	var first error
	for _, id := range devices {
		sub := file.Subscriptions[id]
		status, err := p.post(ctx, payload, sub, keys)
		switch {
		case err == nil && status >= 200 && status < 300:
			sent++
		case err == nil && (status == http.StatusNotFound || status == http.StatusGone):
			slog.Info("push: a subscription has gone and was dropped", "device", id, "status", status)
			p.dropIfStill(id, sub.Endpoint)
		default:
			if err == nil {
				err = fmt.Errorf("the push service answered %d", status)
			}
			// The host only: the rest of the address names the device.
			slog.Warn("push: a notification wasn't delivered", "device", id, "service", host(sub.Endpoint), "err", err)
			if first == nil {
				first = err
			}
		}
	}
	return sent, first
}

// dropIfStill drops a device's subscription unless it has been replaced
// since it was read.
func (p *Push) dropIfStill(deviceID, endpoint string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	file, err := p.read()
	if err != nil || file.Subscriptions[deviceID].Endpoint != endpoint {
		return
	}
	delete(file.Subscriptions, deviceID)
	if err := p.write(file); err != nil {
		slog.Warn("push: couldn't drop a subscription that has gone", "device", deviceID, "err", err)
	}
}

func host(endpoint string) string {
	if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
		return u.Host
	}
	return "unknown"
}

// post sends one message for real.
func post(ctx context.Context, payload []byte, sub subscription, keys keyPair) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		VAPIDPublicKey:  keys.PublicKey,
		VAPIDPrivateKey: keys.PrivateKey,
		Subscriber:      keys.Subject,
		TTL:             keepFor,
		Urgency:         webpush.UrgencyNormal,
	})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
	return resp.StatusCode, nil
}
