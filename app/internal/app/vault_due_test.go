package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/duedate"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

// clock is a time the test sets, read by the service's scanners.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) set(now time.Time) {
	c.mu.Lock()
	c.now = now
	c.mu.Unlock()
}

// dueFixture is a fixture whose clock the test moves, with one scan of
// the vault's cards on demand.
type dueFixture struct {
	*fixture
	clock *clock
	noon  time.Time
}

func newDueFixture(t *testing.T) *dueFixture {
	t.Helper()
	f := newFixture(t)
	d := &dueFixture{fixture: f, clock: &clock{}, noon: time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)}
	d.clock.set(d.noon)
	f.svc.setClock(d.clock.Now)
	return d
}

// scanAt moves the clock, scans, and returns the notifications raised.
func (d *dueFixture) scanAt(t *testing.T, now time.Time) []notify.Notification {
	t.Helper()
	before := must(d.svc.Server().ListNotifications())(t)
	d.clock.set(now)
	d.api.v.due.Scan()
	after := must(d.svc.Server().ListNotifications())(t)
	return after[:len(after)-len(before)]
}

func (d *dueFixture) cardDue(t *testing.T, title string, due time.Time) string {
	t.Helper()
	id := d.card(t, title, d.todo)
	must(d.api.UpdateCard(id, core.CardEdit{DueDate: ptr(due.Format(time.RFC3339))}))(t)
	return id
}

func TestACardComingDueRaisesANotification(t *testing.T) {
	d := newDueFixture(t)
	id := d.cardDue(t, "Ship it", d.noon.Add(26*time.Hour))
	d.events()

	if raised := d.scanAt(t, d.noon); len(raised) != 0 {
		t.Fatalf("raised %+v a day early", raised)
	}
	raised := d.scanAt(t, d.noon.Add(2*time.Hour+time.Minute))
	if len(raised) != 1 {
		t.Fatalf("raised %+v, want one", raised)
	}
	n := raised[0]
	if n.Title != "Due in 24 hours: Ship it" || n.Body != "This card is due in 24 hours." || n.Source != "due_date" {
		t.Errorf("notification = %+v", n)
	}
	if n.RepoID != d.repoID || n.CardID != id || n.CardTitle != "Ship it" || n.Read {
		t.Errorf("notification = %+v, want it to name the vault and the card", n)
	}
	if !n.CreatedAt.Equal(d.noon.Add(2*time.Hour + time.Minute)) {
		t.Errorf("created_at = %v, want the scanner's clock", n.CreatedAt)
	}
	// Every client is told as it arrives.
	got := d.serverEvents()
	if len(got) != 1 || got[0].Topic != ServerTopicNotificationCreated || got[0].Payload.(NotificationCreated).Notification.ID != n.ID || got[0].Payload.(NotificationCreated).Unread != 1 {
		t.Fatalf("events = %+v", got)
	}

	if raised := d.scanAt(t, d.noon.Add(3*time.Hour)); len(raised) != 0 {
		t.Errorf("raised again: %+v", raised)
	}
	raised = d.scanAt(t, d.noon.Add(25*time.Hour+30*time.Minute))
	if len(raised) != 1 || raised[0].Title != "Due in 1 hour: Ship it" || raised[0].Body != "This card is due in 1 hour." {
		t.Errorf("raised %+v, want the hour's warning", raised)
	}
	raised = d.scanAt(t, d.noon.Add(26*time.Hour))
	if len(raised) != 1 || raised[0].Title != "Due now: Ship it" || raised[0].Body != "This card is due now." {
		t.Errorf("raised %+v, want due now", raised)
	}
	if summary := must(d.svc.Server().GetNotificationSummary())(t); summary != (NotificationSummary{Unread: 3, Total: 3}) {
		t.Errorf("summary = %+v", summary)
	}
}

// The preferences are read at every scan: a change needs no restart.
func TestDueDatePreferencesTakeEffectAtTheNextScan(t *testing.T) {
	d := newDueFixture(t)
	api := d.svc.Server()
	d.cardDue(t, "Late", d.noon.Add(-time.Hour))
	d.cardDue(t, "Soon", d.noon.Add(20*time.Minute))

	must(api.UpdatePreferences(settings.PreferencesEdit{DueDateNotify: ptr(false)}))(t)
	if raised := d.scanAt(t, d.noon); len(raised) != 0 {
		t.Fatalf("raised %+v with due dates turned off", raised)
	}

	must(api.UpdatePreferences(settings.PreferencesEdit{DueDateNotify: ptr(true), DueDateThresholds: ptr([]string{"overdue", "30m"})}))(t)
	raised := d.scanAt(t, d.noon.Add(time.Minute))
	if len(raised) != 2 {
		t.Fatalf("raised %+v, want one for each card", raised)
	}
	titles := []string{raised[0].Title, raised[1].Title}
	if !(contains(titles, "Overdue: Late") && contains(titles, "Due in 30 minutes: Soon")) {
		t.Errorf("titles = %q", titles)
	}
	for _, n := range raised {
		if n.Title == "Overdue: Late" && n.Body != "This card is past its due date." {
			t.Errorf("overdue body = %q", n.Body)
		}
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// The channels are the preference's at the moment it is raised.
func TestDueDateNotificationsUseTheChosenChannels(t *testing.T) {
	var mu sync.Mutex
	var shown []string
	svc, err := New(Options{Data: newData(t), SystemNotify: func(title, body string) error {
		mu.Lock()
		defer mu.Unlock()
		shown = append(shown, title)
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	noon := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	c := &clock{now: noon}
	svc.setClock(c.Now)
	info := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"}))(t)
	api := must(svc.Repo(info.ID))(t)
	for _, title := range []string{"One", "Two"} {
		card := must(api.CreateCard(CardDraft{Title: title}))(t)
		must(api.UpdateCard(card.ID, core.CardEdit{DueDate: ptr(noon.Add(-time.Hour).Format(time.RFC3339))}))(t)
	}
	must(svc.Server().UpdatePreferences(settings.PreferencesEdit{DueDateThresholds: ptr([]string{"overdue"})}))(t)

	// The default asks for the OS as well as the app.
	api.v.due.Scan()
	svc.notifier.Wait()
	mu.Lock()
	first := len(shown)
	mu.Unlock()
	if first != 2 {
		t.Fatalf("the OS was shown %d notifications, want both", first)
	}

	must(svc.Server().UpdatePreferences(settings.PreferencesEdit{DueDateChannels: ptr("in-app")}))(t)
	card := must(api.CreateCard(CardDraft{Title: "Three"}))(t)
	must(api.UpdateCard(card.ID, core.CardEdit{DueDate: ptr(noon.Add(-time.Hour).Format(time.RFC3339))}))(t)
	api.v.due.Scan()
	svc.notifier.Wait()
	mu.Lock()
	defer mu.Unlock()
	if len(shown) != 2 {
		t.Errorf("the OS was shown %q after the channel was turned off", shown)
	}
	if list := must(svc.Server().ListNotifications())(t); len(list) != 3 {
		t.Errorf("the history has %d, want all three", len(list))
	}
}

func TestAnAlarmGoesOffOnceAndIsStampedOnTheCard(t *testing.T) {
	d := newDueFixture(t)
	// Alarms go off whatever the due-date preferences say.
	must(d.svc.Server().UpdatePreferences(settings.PreferencesEdit{DueDateNotify: ptr(false)}))(t)
	id := d.card(t, "Tea", d.todo)
	at := d.noon.Add(time.Hour)
	blocks := []core.Block{
		{ID: "notes", Type: core.BlockText, Label: "Notes", Value: "steep"},
		{ID: "alarm1", Type: core.BlockAlarm, Label: "Alarm", Meta: map[string]any{"alarm_time": at.Format(time.RFC3339), "alarm_channels": "in-app"}},
	}
	must(d.api.UpdateCard(id, core.CardEdit{Blocks: &blocks}))(t)
	d.events()
	d.serverEvents()

	if raised := d.scanAt(t, d.noon); len(raised) != 0 {
		t.Fatalf("raised %+v an hour early", raised)
	}
	raised := d.scanAt(t, at)
	if len(raised) != 1 {
		t.Fatalf("raised %+v, want the alarm", raised)
	}
	if n := raised[0]; n.Title != "Alarm: Tea" || n.Body != "An alarm on this card has fired." || n.Source != "alarm" || n.CardID != id || n.RepoID != d.repoID {
		t.Errorf("notification = %+v", n)
	}

	card := must(d.api.GetCard(id))(t).Card
	if fired, _ := card.Blocks[1].Meta["alarm_fired"].(bool); !fired {
		t.Errorf("the alarm block wasn't stamped: %+v", card.Blocks[1].Meta)
	}
	if card.Blocks[0].Value != "steep" || card.Blocks[1].Meta["alarm_channels"] != "in-app" {
		t.Errorf("the rest of the card changed: %+v", card.Blocks)
	}
	// Clients hear of the notification and of the card's change.
	var topics []string
	for _, ev := range append(d.serverEvents(), d.events()...) {
		topics = append(topics, ev.Topic)
	}
	same(t, topics, ServerTopicNotificationCreated, TopicCardUpdated)

	if raised := d.scanAt(t, at.Add(time.Hour)); len(raised) != 0 {
		t.Errorf("the alarm went off again: %+v", raised)
	}
	// Stamping the card is the scanner's doing, not the user's: no activity.
	same(t, d.activity(t), "created Tea", "updated_field:content Tea")
}

// What has been raised is kept in the data folder, where BRUV 1.0 kept
// it, so a restart doesn't raise it again.
func TestWhatWasRaisedSurvivesARestart(t *testing.T) {
	svc, data := newService(t)
	noon := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	svc.setClock((&clock{now: noon}).Now)
	root := filepath.Join(t.TempDir(), "vault")
	info := must(svc.Server().CreateRepo(RepoDraft{Path: root, Name: "Vault"}))(t)
	api := must(svc.Repo(info.ID))(t)
	card := must(api.CreateCard(CardDraft{Title: "Late"}))(t)
	must(api.UpdateCard(card.ID, core.CardEdit{DueDate: ptr(noon.Add(30 * time.Minute).Format(time.RFC3339))}))(t)
	api.v.due.Scan()
	if list := must(svc.Server().ListNotifications())(t); len(list) != 1 {
		t.Fatalf("raised %d, want 1", len(list))
	}
	state := duedate.StateFile(data.Root(), filepath.Join(root, "cards"))
	raw, err := os.ReadFile(state)
	if err != nil {
		t.Fatalf("no state at %s: %v", state, err)
	}
	if !strings.Contains(string(raw), `"`+card.ID+`:1h0m0s"`) {
		t.Errorf("state = %s", raw)
	}
	svc.Close()

	again, err := New(Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	again.setClock((&clock{now: noon.Add(time.Minute)}).Now)
	must(again.Repo(info.ID))(t).v.due.Scan()
	if list := must(again.Server().ListNotifications())(t); len(list) != 1 {
		t.Errorf("after a restart the history has %d, want still 1", len(list))
	}
}

// Each open vault has a scanner; closing the vault, however it closes,
// ends it.
func TestScannersStopWithTheirVaults(t *testing.T) {
	settle := func() int {
		n := runtime.NumGoroutine()
		for range 50 {
			time.Sleep(10 * time.Millisecond)
			runtime.GC()
			if m := runtime.NumGoroutine(); m == n {
				return n
			} else {
				n = m
			}
		}
		return n
	}
	before := settle()

	svc, err := New(Options{Data: newData(t)})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, name := range []string{"one", "two", "three"} {
		info := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), name), Name: name}))(t)
		api := must(svc.Repo(info.ID))(t)
		if api.v.due == nil {
			t.Fatalf("vault %s has no scanner", name)
		}
		ids = append(ids, info.ID)
	}
	running := settle()
	if running < before+3 {
		t.Fatalf("goroutines: %d before, %d with three vaults open; the scanners aren't running", before, running)
	}

	must(svc.Server().UpdateRepo(ids[0], RepoEdit{Disabled: ptr(true)}))(t) // turned off
	ok(t, svc.Server().DeleteRepo(ids[1]))                                  // forgotten
	svc.Close()                                                             // the rest
	svc.Close()                                                             // twice is fine

	if after := settle(); after > before {
		buf := make([]byte, 1<<16)
		t.Errorf("goroutines: %d before, %d after closing everything\n%s", before, after, buf[:runtime.Stack(buf, true)])
	}
}

func TestSpokenDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		24 * time.Hour:   "24 hours",
		time.Hour:        "1 hour",
		2 * time.Hour:    "2 hours",
		90 * time.Minute: "90 minutes",
		30 * time.Minute: "30 minutes",
		time.Minute:      "1 minute",
	} {
		if got := spokenDuration(d); got != want {
			t.Errorf("spokenDuration(%v) = %q, want %q", d, got, want)
		}
	}
}
