package notify

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

// Channel is one way a notification is delivered.
type Channel string

const (
	// ChannelInApp is the history every client shows. It is always used.
	ChannelInApp Channel = "in-app"
	// ChannelSystem is the OS's own notifications, on the machine BRUV
	// runs on.
	ChannelSystem  Channel = "system"
	ChannelEmail   Channel = "email"
	ChannelWebhook Channel = "webhook"
)

// ParseChannels reads a comma-separated list of channels. In-app is
// always in the result, first; names that aren't channels are dropped.
func ParseChannels(list string) []Channel {
	channels := []Channel{ChannelInApp}
	for _, part := range strings.Split(list, ",") {
		switch channel := Channel(strings.TrimSpace(part)); channel {
		case ChannelSystem, ChannelEmail, ChannelWebhook:
			channels = append(channels, channel)
		}
	}
	return channels
}

// UnknownChannels returns the names in a comma-separated list that
// aren't channels.
func UnknownChannels(list string) []string {
	var unknown []string
	for _, part := range strings.Split(list, ",") {
		switch name := strings.TrimSpace(part); Channel(name) {
		case "", ChannelInApp, ChannelSystem, ChannelEmail, ChannelWebhook:
		default:
			unknown = append(unknown, name)
		}
	}
	return unknown
}

// Request is a notification to send.
type Request struct {
	Title     string
	Body      string
	Source    string
	RepoID    string
	CardID    string
	CardTitle string
	Channels  []Channel
}

// Options are what a Dispatcher works with.
type Options struct {
	Store *Store
	// Config returns how to reach email and the webhook, read for each
	// notification so a change takes effect at once.
	Config func() (settings.NotifyConfig, error)
	// Arrived is told of each notification once it is in the history,
	// with the number now unread. Optional.
	Arrived func(n Notification, unread int)
	// System shows a notification through the OS. Nil when the host has
	// no way to.
	System func(title, body string) error
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

// Dispatcher sends notifications over the channels each one asks for.
type Dispatcher struct {
	opts   Options
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	sending sync.WaitGroup
}

// NewDispatcher returns a dispatcher; Close it when done.
func NewDispatcher(opts Options) *Dispatcher {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Dispatcher{opts: opts, ctx: ctx, cancel: cancel}
}

// Send records the notification in the history, tells Arrived, and
// starts delivery over the other channels asked for. Those run on their
// own and never hold the caller up; a failure is logged.
func (d *Dispatcher) Send(req Request) Notification {
	n := Notification{
		ID:        uuid.NewString()[:8],
		Title:     req.Title,
		Body:      req.Body,
		Source:    req.Source,
		RepoID:    req.RepoID,
		CardID:    req.CardID,
		CardTitle: req.CardTitle,
		CreatedAt: d.opts.Now().UTC(),
	}
	count, err := d.opts.Store.Add(n)
	if err != nil {
		// Still announced: a notification that can't be kept is better
		// seen once than not at all.
		slog.Warn("notify: couldn't save the notification", "err", err)
		count = 1
	}
	if d.opts.Arrived != nil {
		d.opts.Arrived(n, count)
	}

	for _, channel := range req.Channels {
		switch channel {
		case ChannelSystem:
			if d.opts.System != nil {
				d.background("system", func(context.Context) error { return d.opts.System(n.Title, n.Body) })
			}
		case ChannelEmail:
			d.background("email", func(ctx context.Context) error {
				cfg, err := d.opts.Config()
				if err != nil {
					return err
				}
				return sendEmail(ctx, cfg, n)
			})
		case ChannelWebhook:
			d.background("webhook", func(ctx context.Context) error {
				cfg, err := d.opts.Config()
				if err != nil {
					return err
				}
				return sendWebhook(ctx, cfg, n)
			})
		}
	}
	return n
}

// background runs one delivery on a goroutine Close waits for. Nothing
// starts once Close has begun.
func (d *Dispatcher) background(channel string, deliver func(context.Context) error) {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.sending.Add(1)
	d.mu.Unlock()
	go func() {
		defer d.sending.Done()
		defer func() {
			if p := recover(); p != nil {
				slog.Error("notify: delivery panicked", "channel", channel, "panic", p)
			}
		}()
		if err := deliver(d.ctx); err != nil {
			slog.Warn("notify: delivery failed", "channel", channel, "err", err)
		}
	}()
}

// Wait returns once every delivery started so far has finished.
func (d *Dispatcher) Wait() { d.sending.Wait() }

// Close abandons deliveries still on their way and waits for them to
// stop. Send still records to the history afterwards, but delivers
// nowhere else.
func (d *Dispatcher) Close() {
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	d.cancel()
	d.sending.Wait()
}
