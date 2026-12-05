package app

import (
	"context"
	"sync"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/devices"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
	"github.com/harvey-withington/bruv-2.0/app/internal/push"
)

// pushed collects what a service would have handed to push services.
type pushed struct {
	mu       sync.Mutex
	messages []push.Message
}

func (p *pushed) send(_ context.Context, m push.Message) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.messages = append(p.messages, m)
	return 1, nil
}

func (p *pushed) all() []push.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]push.Message(nil), p.messages...)
}

var subscriptionDraft = push.PushSubscriptionDraft{Endpoint: "https://push.example/phone", P256dh: "key", Auth: "auth"}

func TestADeviceSubscribesItselfToPush(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	phone, _, err := svc.Devices().Add("Phone")
	if err != nil {
		t.Fatal(err)
	}
	laptop, _, err := svc.Devices().Add("Laptop")
	if err != nil {
		t.Fatal(err)
	}
	asPhone := devices.WithCaller(context.Background(), phone)
	asLaptop := devices.WithCaller(context.Background(), laptop)

	status, err := api.GetPushStatus(asPhone)
	if err != nil || status.PublicKey == "" || status.Subscribed {
		t.Fatalf("before: %+v, %v", status, err)
	}
	if err := api.CreatePushSubscription(asPhone, subscriptionDraft); err != nil {
		t.Fatal(err)
	}
	if status, _ := api.GetPushStatus(asPhone); !status.Subscribed {
		t.Error("the phone is not subscribed")
	}
	// The subscription is the phone's: the laptop has none, and cannot
	// drop the phone's by dropping its own.
	if status, _ := api.GetPushStatus(asLaptop); status.Subscribed {
		t.Error("the laptop is subscribed by the phone's subscription")
	}
	if err := api.DeletePushSubscription(asLaptop); err != nil {
		t.Fatal(err)
	}
	if status, _ := api.GetPushStatus(asPhone); !status.Subscribed {
		t.Error("the laptop dropped the phone's subscription")
	}
	if err := api.DeletePushSubscription(asPhone); err != nil {
		t.Fatal(err)
	}
	if status, _ := api.GetPushStatus(asPhone); status.Subscribed {
		t.Error("the phone is still subscribed")
	}

	// A call no device made has nothing to subscribe.
	wantCode(t, api.CreatePushSubscription(context.Background(), subscriptionDraft), core.ErrInvalid)
}

func TestUnpairingADeviceDropsItsSubscription(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	phone, _, err := svc.Devices().Add("Phone")
	if err != nil {
		t.Fatal(err)
	}
	if err := api.CreatePushSubscription(devices.WithCaller(context.Background(), phone), subscriptionDraft); err != nil {
		t.Fatal(err)
	}
	if err := api.DeleteDevice(phone.ID); err != nil {
		t.Fatal(err)
	}
	if svc.push.Any() {
		t.Error("an unpaired device is still subscribed")
	}
}

func TestANotificationIsPushedToSubscribedDevices(t *testing.T) {
	svc, _ := newService(t)
	out := &pushed{}
	svc.pushSend = out.send

	// With nobody subscribed nothing is sent anywhere.
	svc.notifier.Send(notify.Request{Title: "Nobody hears this", Source: "system"})
	svc.pushing.Wait()
	if got := out.all(); len(got) != 0 {
		t.Fatalf("pushed with nobody subscribed: %+v", got)
	}

	phone, _, err := svc.Devices().Add("Phone")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Server().CreatePushSubscription(devices.WithCaller(context.Background(), phone), subscriptionDraft); err != nil {
		t.Fatal(err)
	}
	about := svc.notifier.Send(notify.Request{Title: "Due today", Body: "Plan the launch", Source: "due_date", CardID: "c1"})
	plain := svc.notifier.Send(notify.Request{Title: "Update ready", Source: "system"})
	svc.pushing.Wait()

	got := map[string]push.Message{}
	for _, m := range out.all() {
		got[m.Tag] = m
	}
	if len(got) != 2 {
		t.Fatalf("pushed %+v", out.all())
	}
	// A tap opens the card the notification is about; with none, the app.
	if m := got[about.ID]; m != (push.Message{Title: "Due today", Body: "Plan the launch", URL: "/#/c/c1", Tag: about.ID}) {
		t.Errorf("about a card: %+v", m)
	}
	if m := got[plain.ID]; m.URL != "/" || m.Title != "Update ready" {
		t.Errorf("about nothing: %+v", m)
	}
}
