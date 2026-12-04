package duedate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

var noon = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// world is a scanner over cards and a clock the test moves.
type world struct {
	t        *testing.T
	mu       sync.Mutex
	now      time.Time
	cards    []core.Card
	settings Settings
	events   []Event
	state    string
	legacy   string
	*Scanner
}

func newWorld(t *testing.T, thresholds ...string) *world {
	t.Helper()
	dir := t.TempDir()
	w := &world{t: t, now: noon, settings: Settings{Enabled: true, Thresholds: thresholds},
		state: filepath.Join(dir, "due_notified", "abc.json"), legacy: filepath.Join(dir, "due_notified.json")}
	w.restart()
	return w
}

// restart is a new process: a scanner that knows only what was saved.
func (w *world) restart() {
	w.Scanner = New(Options{
		Cards: func() ([]core.Card, error) {
			w.mu.Lock()
			defer w.mu.Unlock()
			return append([]core.Card(nil), w.cards...), nil
		},
		Settings: func() Settings {
			w.mu.Lock()
			defer w.mu.Unlock()
			return w.settings
		},
		Notify: func(e Event) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.events = append(w.events, e)
		},
		StatePath:       w.state,
		LegacyStatePath: w.legacy,
		Now: func() time.Time {
			w.mu.Lock()
			defer w.mu.Unlock()
			return w.now
		},
	})
}

func (w *world) card(id string, due time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.cards {
		if w.cards[i].ID == id {
			w.cards[i].DueDate = &due
			return
		}
	}
	w.cards = append(w.cards, core.Card{ID: id, Title: "Card " + id, DueDate: &due})
}

// at moves the clock, scans, and returns what that scan raised, as
// "kind card [threshold]".
func (w *world) at(now time.Time) string {
	w.t.Helper()
	w.mu.Lock()
	w.now = now
	w.events = nil
	w.mu.Unlock()
	w.Scan()
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for _, e := range w.events {
		text := string(e.Kind) + " " + e.CardID
		if e.Kind == KindDueSoon {
			text += " " + e.Before.String()
		}
		if e.Kind == KindAlarm {
			text += " " + e.BlockID
		}
		out = append(out, text)
	}
	return strings.Join(out, "; ")
}

func (w *world) want(now time.Time, want string) {
	w.t.Helper()
	if got := w.at(now); got != want {
		w.t.Errorf("at %s: raised %q, want %q", now.Format("Jan 2 15:04"), got, want)
	}
}

func (w *world) marks() map[string]time.Time {
	w.t.Helper()
	raw, err := os.ReadFile(w.state)
	if err != nil {
		w.t.Fatal(err)
	}
	marks := map[string]time.Time{}
	if err := json.Unmarshal(raw, &marks); err != nil {
		w.t.Fatal(err)
	}
	return marks
}

func TestParseThreshold(t *testing.T) {
	for text, want := range map[string]time.Duration{
		"24h": 24 * time.Hour, "1h": time.Hour, "0": 0, "overdue": Overdue, " 30m ": 30 * time.Minute, "72h": 72 * time.Hour, "0s": 0,
	} {
		if got, ok := ParseThreshold(text); !ok || got != want {
			t.Errorf("ParseThreshold(%q) = %v, %v; want %v", text, got, ok, want)
		}
	}
	for _, text := range []string{"", "soon", "-1h", "1d", "24", "Overdue"} {
		if _, ok := ParseThreshold(text); ok {
			t.Errorf("ParseThreshold(%q) was accepted", text)
		}
	}
}

func TestEachThresholdIsRaisedOnceAsItIsCrossed(t *testing.T) {
	w := newWorld(t, "24h", "1h", "0", "overdue")
	due := noon.Add(48 * time.Hour)
	w.card("a", due)

	w.want(noon, "")
	w.want(due.Add(-24*time.Hour-time.Minute), "")
	w.want(due.Add(-24*time.Hour), "due_soon a 24h0m0s")
	w.want(due.Add(-23*time.Hour), "")
	w.want(due.Add(-time.Hour-time.Minute), "")
	w.want(due.Add(-59*time.Minute), "due_soon a 1h0m0s")
	w.want(due.Add(-30*time.Minute), "")
	w.want(due.Add(-6*time.Minute), "")
	w.want(due.Add(-5*time.Minute), "due_now a")
	w.want(due, "")
	w.want(due.Add(time.Minute), "overdue a")
	w.want(due.Add(2*time.Minute), "")
	w.want(due.Add(72*time.Hour), "")
}

// A card made (or first seen) already inside several thresholds says the
// nearest once, not each of them.
func TestOnlyTheNearestThresholdIsRaised(t *testing.T) {
	w := newWorld(t, "24h", "1h", "72h")
	w.card("a", noon.Add(30*time.Minute))
	w.want(noon, "due_soon a 1h0m0s")
	w.want(noon.Add(time.Minute), "")
	// The looser ones were settled with it, in the file too.
	marks := w.marks()
	for _, key := range []string{"a:1h0m0s", "a:24h0m0s", "a:72h0m0s"} {
		if _, ok := marks[key]; !ok {
			t.Errorf("no mark %q in %v", key, marks)
		}
	}

	w.card("b", noon.Add(5*time.Hour))
	w.want(noon.Add(2*time.Minute), "due_soon b 24h0m0s")
	w.want(noon.Add(4*time.Hour+10*time.Minute), "due_soon b 1h0m0s")
}

func TestDueNowIsAWindowAndOverdueNeedsThePast(t *testing.T) {
	w := newWorld(t, "0", "overdue")
	due := noon.Add(time.Hour)
	w.card("a", due)
	// The app was closed at the due time: "due now" is missed, not late.
	w.want(due.Add(6*time.Minute), "overdue a")
	w.want(due.Add(7*time.Minute), "")

	w.card("b", noon.Add(3*time.Hour))
	w.want(noon.Add(3*time.Hour+4*time.Minute), "due_now b; overdue b")
}

func TestNothingIsRaisedForDueDatesWhenTurnedOffOrWithoutThresholds(t *testing.T) {
	w := newWorld(t, "24h", "overdue")
	w.settings.Enabled = false
	w.card("a", noon.Add(-time.Hour))
	w.card("b", noon.Add(time.Hour))
	w.want(noon, "")

	// Read at each scan: turning it on needs no restart.
	w.settings.Enabled = true
	w.want(noon.Add(time.Minute), "overdue a; due_soon b 24h0m0s")

	bare := newWorld(t)
	bare.card("a", noon.Add(-time.Hour))
	bare.want(noon, "")

	odd := newWorld(t, "soon", "", "1h", "1h")
	odd.card("a", noon.Add(time.Minute))
	odd.want(noon, "due_soon a 1h0m0s") // what can't be read is passed over
}

func TestWhatWasRaisedIsRememberedAcrossARestart(t *testing.T) {
	w := newWorld(t, "24h", "overdue")
	w.card("a", noon.Add(time.Hour))
	w.want(noon, "due_soon a 24h0m0s")
	w.restart()
	w.want(noon.Add(time.Minute), "")
	w.want(noon.Add(2*time.Hour), "overdue a")
	w.restart()
	w.want(noon.Add(3*time.Hour), "")
}

// A card given a new date is a new deadline: its thresholds count again.
func TestAReschedulingStartsAfresh(t *testing.T) {
	w := newWorld(t, "1h", "0", "overdue")
	due := noon.Add(30 * time.Minute)
	w.card("a", due)
	w.want(noon, "due_soon a 1h0m0s")
	w.want(due, "due_now a")
	w.want(due.Add(10*time.Minute), "overdue a")

	later := due.Add(48 * time.Hour)
	w.card("a", later)
	w.want(due.Add(20*time.Minute), "")
	w.want(later.Add(-30*time.Minute), "due_soon a 1h0m0s")
	w.want(later.Add(time.Minute), "due_now a; overdue a")
	w.want(later.Add(2*time.Minute), "")

	// Brought forward to a date already inside what was said: nothing new.
	w.card("b", noon.Add(100*time.Hour))
	w.want(noon.Add(99*time.Hour+30*time.Minute), "due_soon b 1h0m0s")
	w.card("b", noon.Add(99*time.Hour+50*time.Minute))
	w.want(noon.Add(99*time.Hour+31*time.Minute), "")
}

// BRUV 1.0's state file is read as it is: the same keys, the same times.
func TestBRUV1MarksStillCount(t *testing.T) {
	w := newWorld(t, "24h", "1h", "0", "overdue")
	due := noon.Add(-time.Minute)
	w.card("a", due)
	w.card("b", due)
	old := map[string]time.Time{
		"a:24h0m0s": due.Add(-20 * time.Hour),
		"a:1h0m0s":  due.Add(-50 * time.Minute),
		"a:0s":      due.Add(-2 * time.Minute),
		"a:-1ns":    due.Add(30 * time.Second),
	}
	raw, _ := json.Marshal(old)
	if err := os.MkdirAll(filepath.Dir(w.state), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.state, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	w.restart()
	w.want(noon, "due_now b; overdue b")
}

// Before each vault had its own file there was one for all. It seeds a
// vault's file the first time.
func TestTheSharedFileOfOlderBuildsSeedsTheState(t *testing.T) {
	w := newWorld(t, "overdue")
	w.card("a", noon.Add(-time.Hour))
	raw, _ := json.Marshal(map[string]time.Time{"a:-1ns": noon.Add(-time.Minute), "other-vault-card:-1ns": noon})
	if err := os.WriteFile(w.legacy, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	w.restart()
	w.want(noon, "")

	w.card("b", noon.Add(-time.Hour))
	w.want(noon.Add(time.Minute), "overdue b")
	if marks := w.marks(); len(marks) != 3 {
		t.Errorf("the vault's own file = %v, want the seeded marks and b's", marks)
	}
	// The shared file is left as it was, for the other vaults.
	if after, _ := os.ReadFile(w.legacy); string(after) != string(raw) {
		t.Errorf("the shared file was changed: %s", after)
	}
}

func alarm(id string, at time.Time, meta map[string]any) core.Block {
	m := map[string]any{"alarm_time": at.Format(time.RFC3339)}
	for k, v := range meta {
		m[k] = v
	}
	return core.Block{ID: id, Type: core.BlockAlarm, Meta: m}
}

func TestAlarmsGoOffOnce(t *testing.T) {
	w := newWorld(t) // no due-date thresholds at all
	w.settings.Enabled = false
	at := noon.Add(time.Hour)
	w.cards = []core.Card{{ID: "a", Title: "Tea", Blocks: []core.Block{
		{ID: "text", Type: core.BlockText},
		alarm("k1", at, map[string]any{"alarm_channels": "in-app,email"}),
		alarm("k2", at.Add(time.Hour), nil),
		alarm("spent", noon.Add(-time.Hour), map[string]any{"alarm_fired": true}),
		{ID: "unset", Type: core.BlockAlarm},
		{ID: "junk", Type: core.BlockAlarm, Meta: map[string]any{"alarm_time": "teatime"}},
	}}}

	w.want(noon, "")
	w.want(at.Add(-2*time.Minute), "")
	w.want(at.Add(-time.Minute), "alarm a k1")
	if e := w.events[0]; e.Channels != "in-app,email" || e.CardTitle != "Tea" {
		t.Errorf("event = %+v", e)
	}
	// The block isn't stamped here (the test never does): the mark alone
	// keeps it from going off again, in this process and the next.
	w.want(at, "")
	w.restart()
	w.want(at.Add(time.Minute), "")
	w.want(at.Add(2*time.Hour), "alarm a k2")
	if e := w.events[0]; e.Channels != "" {
		t.Errorf("an alarm without channels of its own: %+v", e)
	}
}

// An alarm set again for a later time goes off again.
func TestAnAlarmSetAgainGoesOffAgain(t *testing.T) {
	w := newWorld(t)
	w.cards = []core.Card{{ID: "a", Blocks: []core.Block{alarm("k", noon, nil)}}}
	w.want(noon, "alarm a k")
	w.cards[0].Blocks[0] = alarm("k", noon.Add(24*time.Hour), map[string]any{"alarm_fired": false})
	w.want(noon.Add(time.Hour), "")
	w.want(noon.Add(24*time.Hour), "alarm a k")
	w.want(noon.Add(25*time.Hour), "")
}

// Marks for cards that have been gone a while are dropped, so the file
// doesn't grow for ever; a card missing for a moment keeps its marks.
func TestMarksOfDeletedCardsAreForgotten(t *testing.T) {
	w := newWorld(t, "overdue")
	w.card("a", noon.Add(-time.Hour))
	w.card("b", noon.Add(-time.Hour))
	w.want(noon, "overdue a; overdue b")

	gone := w.cards[0]
	w.cards = w.cards[1:]
	w.want(noon.Add(time.Hour), "")
	if _, ok := w.marks()["a:-1ns"]; !ok {
		t.Fatal("a card missing for an hour lost its marks")
	}
	// Back within the week (a sync caught up): still not raised again.
	w.cards = append(w.cards, gone)
	w.want(noon.Add(2*time.Hour), "")

	w.cards = w.cards[:1]
	w.want(noon.Add(8*24*time.Hour), "")
	marks := w.marks()
	if _, ok := marks["a:-1ns"]; ok {
		t.Errorf("the deleted card's mark is still there: %v", marks)
	}
	if _, ok := marks["b:-1ns"]; !ok {
		t.Errorf("a card that is still there lost its mark: %v", marks)
	}
}

func TestACardListThatFailsRaisesNothingAndForgetsNothing(t *testing.T) {
	w := newWorld(t, "overdue")
	w.card("a", noon.Add(-time.Hour))
	w.want(noon, "overdue a")
	broken := New(Options{
		Cards:     func() ([]core.Card, error) { return nil, fmt.Errorf("disk on fire") },
		Settings:  func() Settings { return w.settings },
		Notify:    func(Event) { t.Error("raised from no cards") },
		StatePath: w.state,
		Now:       func() time.Time { return noon.Add(30 * 24 * time.Hour) },
	})
	broken.Scan()
	if _, ok := w.marks()["a:-1ns"]; !ok {
		t.Error("a failed listing dropped the marks")
	}
}

func TestStateFileIsNamedAsBRUV1NamedIt(t *testing.T) {
	root := t.TempDir()
	cards := filepath.Join(t.TempDir(), "vault", "cards")
	got := StateFile(root, cards)
	if filepath.Dir(got) != filepath.Join(root, "due_notified") {
		t.Errorf("state file = %s", got)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}\.json$`).MatchString(filepath.Base(got)) {
		t.Errorf("name = %s, want sixteen hex digits", filepath.Base(got))
	}
	if again := StateFile(root, filepath.Join(cards, "..", "cards")); again != got {
		t.Errorf("the same folder by another spelling = %s, want %s", again, got)
	}
	if other := StateFile(root, filepath.Join(t.TempDir(), "vault", "cards")); other == got {
		t.Error("two vaults share a state file")
	}
	// The digest of a fixed path, as 1.0 computed it (sha256, first 8 bytes).
	if got := filepath.Base(StateFile(root, absolute("vault/cards"))); got != digestOf(absolute("vault/cards"))+".json" {
		t.Errorf("name = %s", got)
	}
	if LegacyStateFile(root) != filepath.Join(root, "due_notified.json") {
		t.Errorf("legacy file = %s", LegacyStateFile(root))
	}
}

func TestStartScansAndStopWaits(t *testing.T) {
	var scans atomic.Int32
	inScan := make(chan struct{})
	finish := make(chan struct{})
	s := New(Options{
		Cards: func() ([]core.Card, error) {
			if scans.Add(1) == 3 {
				close(inScan)
				<-finish
			}
			return nil, nil
		},
		Settings:   func() Settings { return Settings{} },
		Notify:     func(Event) {},
		FirstDelay: time.Millisecond,
		Interval:   2 * time.Millisecond,
	})
	s.Start()
	s.Start() // a second Start is not a second goroutine

	select {
	case <-inScan:
	case <-time.After(5 * time.Second):
		t.Fatal("the scanner never got to its third scan")
	}
	stopped := make(chan struct{})
	go func() { s.Stop(); close(stopped) }()
	select {
	case <-stopped:
		t.Fatal("Stop returned while a scan was still running")
	case <-time.After(30 * time.Millisecond):
	}
	close(finish)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop never returned")
	}

	after := scans.Load()
	time.Sleep(20 * time.Millisecond)
	if scans.Load() != after {
		t.Error("the scanner kept scanning after Stop")
	}
	s.Stop()  // again: nothing to do
	s.Start() // and it stays stopped
	time.Sleep(10 * time.Millisecond)
	if scans.Load() != after {
		t.Error("Start revived a stopped scanner")
	}
}

func TestStopBeforeTheFirstScanAndWithoutStart(t *testing.T) {
	never := func() ([]core.Card, error) { panic("scanned") }
	s := New(Options{Cards: never, Settings: func() Settings { return Settings{} }, Notify: func(Event) {}, FirstDelay: time.Hour})
	s.Start()
	done := make(chan struct{})
	go func() { s.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop waited out the first delay")
	}
	New(Options{Cards: never}).Stop() // never started
	var none *Scanner
	none.Stop() // a vault opened without one
}

// A stop in the middle of a scan keeps what that scan had already raised.
func TestAScanCutShortSavesWhatItRaised(t *testing.T) {
	w := newWorld(t, "overdue")
	for _, id := range []string{"a", "b", "c"} {
		w.card(id, noon.Add(-time.Hour))
	}
	stopper := New(Options{
		Cards:    w.opts.Cards,
		Settings: w.opts.Settings,
		Now:      w.opts.Now,
	})
	stopper.opts.StatePath = w.state
	raised := 0
	stopper.opts.Notify = func(Event) {
		raised++
		close(stopper.stop) // as Stop would, from another goroutine
	}
	stopper.Scan()
	if raised != 1 {
		t.Fatalf("raised %d after the stop, want 1", raised)
	}
	if marks := w.marks(); len(marks) != 1 {
		t.Errorf("saved marks = %v, want the one raised", marks)
	}
}
