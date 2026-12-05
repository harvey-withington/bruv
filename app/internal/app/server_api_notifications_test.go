package app

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/events"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
)

// events drains what the feed has delivered so far, whole.
// events is what the vault's feed has said since it was last asked.
func (f *fixture) events() []events.Event { return drain(f.feed) }

// serverEvents is what the server's feed has said since it was last asked.
func (f *fixture) serverEvents() []events.Event { return drain(f.serverFeed) }

func drain(feed *events.Subscription) []events.Event {
	var out []events.Event
	for {
		select {
		case ev := <-feed.Events:
			out = append(out, ev)
		default:
			return out
		}
	}
}

func TestNotificationsStartEmpty(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	if list := must(api.ListNotifications())(t); list == nil || len(list) != 0 {
		t.Fatalf("list = %#v, want an empty list, not null", list)
	}
	if summary := must(api.GetNotificationSummary())(t); summary != (NotificationSummary{}) {
		t.Errorf("summary = %+v", summary)
	}
	// With nothing there, these are not errors.
	ok(t, api.UpdateNotifications(NotificationEdit{Read: ptr(true)}))
	ok(t, api.UpdateNotification("gone", NotificationEdit{Read: ptr(true)}))
	ok(t, api.DeleteNotification("gone"))
	ok(t, api.DeleteNotifications())
}

func TestANotificationIsAnnouncedOnTheServersFeed(t *testing.T) {
	f := newFixture(t)
	sent := f.svc.notifier.Send(notify.Request{Title: "Due now: Ship", Body: "This card is due now.", Source: sourceDueDate, RepoID: f.repoID, CardID: "c1", CardTitle: "Ship"})

	got := f.serverEvents()
	if len(got) != 1 || got[0].Topic != ServerTopicNotificationCreated {
		t.Fatalf("events = %+v", got)
	}
	payload, isIt := got[0].Payload.(NotificationCreated)
	if !isIt || payload.Unread != 1 || payload.Notification != sent || payload.Notification.RepoID != f.repoID {
		t.Fatalf("payload = %#v", got[0].Payload)
	}

	list := must(f.svc.Server().ListNotifications())(t)
	if len(list) != 1 || list[0] != sent || list[0].Read {
		t.Fatalf("list = %+v", list)
	}
}

func TestReadingDeletingAndClearingNotifications(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	var sent []notify.Notification
	for _, title := range []string{"one", "two", "three"} {
		sent = append(sent, f.svc.notifier.Send(notify.Request{Title: title}))
	}
	f.serverEvents()
	unreadOf := func(what string) int {
		t.Helper()
		got := f.serverEvents()
		if len(got) != 1 || got[0].Topic != ServerTopicNotificationsChanged {
			t.Fatalf("%s: events = %+v, want one notifications.changed", what, got)
		}
		return got[0].Payload.(NotificationsChanged).Unread
	}

	ok(t, api.UpdateNotification(sent[1].ID, NotificationEdit{Read: ptr(true)}))
	if n := unreadOf("read one"); n != 2 {
		t.Errorf("unread after reading one = %d, want 2", n)
	}
	if summary := must(api.GetNotificationSummary())(t); summary != (NotificationSummary{Unread: 2, Total: 3}) {
		t.Errorf("summary = %+v", summary)
	}
	list := must(api.ListNotifications())(t)
	if list[0].Title != "three" || !list[1].Read || list[0].Read || list[2].Read {
		t.Fatalf("list = %+v, want newest first with only the second read", list)
	}

	ok(t, api.UpdateNotification(sent[1].ID, NotificationEdit{Read: ptr(false)}))
	if n := unreadOf("unread one"); n != 3 {
		t.Errorf("unread after unreading = %d, want 3", n)
	}
	// An edit that names nothing changes nothing, and says nothing.
	ok(t, api.UpdateNotification(sent[1].ID, NotificationEdit{}))
	ok(t, api.UpdateNotifications(NotificationEdit{}))
	if got := f.serverEvents(); len(got) != 0 {
		t.Errorf("an empty edit announced %+v", got)
	}

	ok(t, api.UpdateNotifications(NotificationEdit{Read: ptr(true)}))
	if n := unreadOf("read all"); n != 0 {
		t.Errorf("unread after reading all = %d", n)
	}
	ok(t, api.DeleteNotification(sent[0].ID))
	unreadOf("delete one")
	if summary := must(api.GetNotificationSummary())(t); summary != (NotificationSummary{Unread: 0, Total: 2}) {
		t.Errorf("summary = %+v", summary)
	}
	ok(t, api.DeleteNotifications())
	unreadOf("clear")
	if list := must(api.ListNotifications())(t); len(list) != 0 {
		t.Errorf("after clearing = %+v", list)
	}
}

// The history is the machine's, not a vault's: it is there before any
// vault is opened and after the service restarts.
func TestNotificationsOutliveTheService(t *testing.T) {
	svc, data := newService(t)
	svc.notifier.Send(notify.Request{Title: "kept"})
	svc.Close()
	again, err := New(Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if list := must(again.Server().ListNotifications())(t); len(list) != 1 || list[0].Title != "kept" {
		t.Fatalf("list = %+v", list)
	}
}

func TestSystemNotificationsGoThroughTheHost(t *testing.T) {
	shown := make(chan string, 1)
	svc, err := New(Options{Data: newData(t), SystemNotify: func(title, body string) error {
		shown <- title + " | " + body
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	svc.notifier.Send(notify.Request{Title: "Alarm: Tea", Body: "Now.", Channels: notify.ParseChannels("system")})
	svc.notifier.Wait()
	select {
	case got := <-shown:
		if got != "Alarm: Tea | Now." {
			t.Errorf("shown = %q", got)
		}
	default:
		t.Fatal("the host was never asked to show it")
	}
}
