package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/devices"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
	"github.com/harvey-withington/bruv-2.0/app/internal/push"
)

// Notifications with BRUV closed: a browser subscribes its device to the
// server's Web Push, and every notification that reaches the history is
// sent on to the devices that did.

// pushTimeout bounds handing one notification to every device.
const pushTimeout = 30 * time.Second

// callerID is the paired device a call comes from; "" when no transport
// said (a call made in process).
func callerID(ctx context.Context) string {
	if device, ok := devices.Caller(ctx); ok {
		return device.ID
	}
	return ""
}

// GetPushStatus returns the server's Web Push public key, which a browser subscribes against, and whether the device that asks is subscribed.
func (a *ServerAPI) GetPushStatus(ctx context.Context) (push.PushStatus, error) {
	return a.svc.push.Status(callerID(ctx))
}

// CreatePushSubscription subscribes the device that asks to notifications with BRUV closed, with what its browser's PushManager gave it. Subscribing again replaces what it had.
func (a *ServerAPI) CreatePushSubscription(ctx context.Context, draft push.PushSubscriptionDraft) error {
	return a.svc.push.Subscribe(callerID(ctx), draft)
}

// DeletePushSubscription stops sending notifications to the device that asks. Having no subscription is not an error.
func (a *ServerAPI) DeletePushSubscription(ctx context.Context) error {
	return a.svc.push.Unsubscribe(callerID(ctx))
}

// pushNotification sends a notification on to the devices subscribed to
// push, without holding up whoever raised it.
func (s *Service) pushNotification(n notify.Notification) {
	if !s.push.Any() {
		return
	}
	message := push.Message{Title: n.Title, Body: n.Body, URL: "/", Tag: n.ID}
	if n.CardID != "" {
		message.URL = "/#/c/" + n.CardID
	}
	s.pushing.Add(1)
	go func() {
		defer s.pushing.Done()
		ctx, cancel := context.WithTimeout(context.Background(), pushTimeout)
		defer cancel()
		if _, err := s.pushSend(ctx, message); err != nil {
			slog.Warn("push: a notification didn't reach every device", "err", err)
		}
	}()
}
