// Package duedate watches a vault's cards for due dates coming up and
// alarms going off, and says so once for each.
package duedate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

const (
	// DefaultFirstDelay is how long after Start the first scan runs.
	DefaultFirstDelay = 5 * time.Second
	// DefaultInterval is how often the cards are scanned after that.
	DefaultInterval = 60 * time.Second

	// dueNowWindow is how far either side of its due time a card counts
	// as due now.
	dueNowWindow = 5 * time.Minute
	// alarmLead is how early an alarm may fire: a scan a little before
	// its time is nearer than the next one.
	alarmLead = time.Minute
	// forgetAfter is how long a mark outlives its card, in case the card
	// was only briefly missing (a sync in progress).
	forgetAfter = 7 * 24 * time.Hour

	// Overdue is the threshold "overdue" parses to.
	Overdue time.Duration = -1
	// ThresholdOverdue is how the overdue threshold is written.
	ThresholdOverdue = "overdue"
)

// Kind says what a scan found.
type Kind string

const (
	// KindDueSoon: the card is due within Event.Before.
	KindDueSoon Kind = "due_soon"
	// KindDueNow: the card is due.
	KindDueNow Kind = "due_now"
	// KindOverdue: the card's due date has passed.
	KindOverdue Kind = "overdue"
	// KindAlarm: an alarm block on the card went off.
	KindAlarm Kind = "alarm"
)

// Event is one thing to tell the user. Each is raised once.
type Event struct {
	Kind      Kind
	CardID    string
	CardTitle string
	// Before is the threshold crossed, for KindDueSoon.
	Before time.Duration
	// BlockID is the alarm block, for KindAlarm.
	BlockID string
	// Channels is the alarm's own list of channels (it may be empty),
	// for KindAlarm.
	Channels string
}

// Settings are the user's choices for due dates. Alarms go off whatever
// they say.
type Settings struct {
	Enabled bool
	// Thresholds are as ParseThreshold reads them; others are passed over.
	Thresholds []string
}

// ParseThreshold reads one threshold: "overdue", or how long before the
// due date to notify ("24h", "30m"; "0" for when it is due).
func ParseThreshold(text string) (time.Duration, bool) {
	text = strings.TrimSpace(text)
	if text == ThresholdOverdue {
		return Overdue, true
	}
	if text == "0" {
		return 0, true
	}
	d, err := time.ParseDuration(text)
	if err != nil || d < 0 {
		return 0, false
	}
	return d, true
}

// Options are what a Scanner works with.
type Options struct {
	// Cards returns the vault's cards.
	Cards func() ([]core.Card, error)
	// Settings is read at each scan, so a change takes effect at the next.
	Settings func() Settings
	// Notify is told of each event, from the scanning goroutine.
	Notify func(Event)
	// StatePath is the file that remembers what has been raised. Empty
	// keeps it in memory only.
	StatePath string
	// LegacyStatePath is read when StatePath doesn't exist yet: the one
	// file older builds shared between vaults.
	LegacyStatePath string
	// Now is the clock; time.Now when nil.
	Now func() time.Time
	// FirstDelay and Interval time the scans; the defaults when zero.
	FirstDelay, Interval time.Duration
}

// StateFile is where a vault's marks are kept in the data folder: one
// file per vault, named for its cards folder as BRUV 1.0 named it.
func StateFile(dataRoot, cardsDir string) string {
	if abs, err := filepath.Abs(cardsDir); err == nil {
		cardsDir = abs
	}
	sum := sha256.Sum256([]byte(filepath.Clean(cardsDir)))
	return filepath.Join(dataRoot, "due_notified", hex.EncodeToString(sum[:8])+".json")
}

// LegacyStateFile is the file older builds shared between vaults.
func LegacyStateFile(dataRoot string) string {
	return filepath.Join(dataRoot, "due_notified.json")
}

// Scanner raises an Event for each card that comes due and each alarm
// that goes off.
type Scanner struct {
	opts Options

	mu      sync.Mutex // guards started, stopped and marks
	started bool
	stopped bool
	// marks is what has been raised, and when: "<cardID>:<threshold>" or
	// "<cardID>:alarm:<blockID>".
	marks map[string]time.Time

	stop chan struct{}
	done chan struct{} // closed when the scanning goroutine has exited
}

// New returns a scanner that has read its state. It does nothing until
// Start or Scan.
func New(opts Options) *Scanner {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.FirstDelay <= 0 {
		opts.FirstDelay = DefaultFirstDelay
	}
	if opts.Interval <= 0 {
		opts.Interval = DefaultInterval
	}
	s := &Scanner{opts: opts, marks: map[string]time.Time{}, stop: make(chan struct{}), done: make(chan struct{})}
	s.load()
	return s
}

// Start begins scanning on a goroutine. It does nothing the second time,
// or once the scanner has stopped.
func (s *Scanner) Start() {
	s.mu.Lock()
	if s.started || s.stopped {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()

	go func() {
		defer close(s.done)
		defer func() {
			if p := recover(); p != nil {
				slog.Error("due dates: the scanner panicked", "panic", p)
			}
		}()
		first := time.NewTimer(s.opts.FirstDelay)
		defer first.Stop()
		select {
		case <-s.stop:
			return
		case <-first.C:
		}
		s.Scan()

		ticker := time.NewTicker(s.opts.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-ticker.C:
				s.Scan()
			}
		}
	}()
}

// Stop ends the scanning and waits for a scan in progress, so nothing is
// raised or written after it returns. Safe to call more than once, and
// on a nil scanner.
func (s *Scanner) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	started := s.started
	s.mu.Unlock()
	close(s.stop)
	if started {
		<-s.done
	}
}

func (s *Scanner) stopping() bool {
	select {
	case <-s.stop:
		return true
	default:
		return false
	}
}

// Scan looks at every card once and raises what is due.
func (s *Scanner) Scan() {
	cards, err := s.opts.Cards()
	if err != nil {
		slog.Warn("due dates: couldn't list the cards", "err", err)
		return
	}
	now := s.opts.Now()
	thresholds := parseThresholds(s.opts.Settings())

	changed, complete := false, true
	present := make(map[string]bool, len(cards))
	for i := range cards {
		if s.stopping() {
			complete = false
			break
		}
		card := &cards[i]
		present[card.ID] = true
		for _, event := range s.due(card, thresholds, now) {
			s.opts.Notify(event)
			changed = true
		}
	}
	// Only a scan that saw every card can tell which are gone.
	if complete && s.forget(present, now) {
		changed = true
	}
	if changed {
		s.save()
	}
}

// thresholds is the user's settings, read.
type thresholds struct {
	before  []time.Duration // ascending
	dueNow  bool
	overdue bool
}

func parseThresholds(settings Settings) thresholds {
	var t thresholds
	if !settings.Enabled {
		return t
	}
	for _, text := range settings.Thresholds {
		switch d, ok := ParseThreshold(text); {
		case !ok:
		case d == Overdue:
			t.overdue = true
		case d == 0:
			t.dueNow = true
		case !slices.Contains(t.before, d):
			t.before = append(t.before, d)
		}
	}
	slices.Sort(t.before)
	return t
}

// due is the events one card raises now, marking each as raised.
func (s *Scanner) due(card *core.Card, t thresholds, now time.Time) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	var events []Event

	for _, block := range card.Blocks {
		if block.Type != core.BlockAlarm {
			continue
		}
		if fired, _ := block.Meta["alarm_fired"].(bool); fired {
			continue
		}
		text, _ := block.Meta["alarm_time"].(string)
		at, err := time.Parse(time.RFC3339, text)
		if err != nil {
			continue
		}
		earliest := at.Add(-alarmLead)
		key := card.ID + ":alarm:" + block.ID
		if now.Before(earliest) || s.marked(key, earliest) {
			continue
		}
		s.marks[key] = now
		channels, _ := block.Meta["alarm_channels"].(string)
		events = append(events, Event{Kind: KindAlarm, CardID: card.ID, CardTitle: card.Title, BlockID: block.ID, Channels: channels})
	}

	if card.DueDate == nil {
		return events
	}
	due := *card.DueDate
	left := due.Sub(now)

	// Of the thresholds the card is inside and hasn't been told about,
	// only the nearest is worth saying: a card made an hour before it is
	// due is due in an hour, not also in a day.
	if left > 0 {
		nearest := time.Duration(-1)
		for _, before := range t.before { // ascending: the first inside is the nearest
			key := markKey(card.ID, before)
			if left > before || s.marked(key, due.Add(-before)) {
				continue
			}
			s.marks[key] = now
			if nearest < 0 {
				nearest = before
			}
		}
		if nearest >= 0 {
			events = append(events, Event{Kind: KindDueSoon, CardID: card.ID, CardTitle: card.Title, Before: nearest})
		}
	}
	if key := markKey(card.ID, 0); t.dueNow && left.Abs() <= dueNowWindow && !s.marked(key, due.Add(-dueNowWindow)) {
		s.marks[key] = now
		events = append(events, Event{Kind: KindDueNow, CardID: card.ID, CardTitle: card.Title})
	}
	// A mark at the due time itself is from before it had passed.
	if key := markKey(card.ID, Overdue); t.overdue && left < 0 && !s.marked(key, due.Add(time.Nanosecond)) {
		s.marks[key] = now
		events = append(events, Event{Kind: KindOverdue, CardID: card.ID, CardTitle: card.Title})
	}
	return events
}

// markKey is the mark for one card and threshold, as BRUV 1.0 wrote it
// ("<id>:24h0m0s", "<id>:0s", "<id>:-1ns").
func markKey(cardID string, threshold time.Duration) string {
	return fmt.Sprintf("%s:%v", cardID, threshold)
}

// marked reports whether key was raised for the date the card has now:
// at or after `since`, when that date's window opened. A mark from
// before it belongs to an earlier date (the card was rescheduled, the
// alarm re-armed) and no longer counts.
func (s *Scanner) marked(key string, since time.Time) bool {
	at, ok := s.marks[key]
	return ok && !at.Before(since)
}

// forget drops the marks of cards that have been gone a while, and
// reports whether it dropped any.
func (s *Scanner) forget(present map[string]bool, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	dropped := false
	for key, at := range s.marks {
		cardID, _, _ := strings.Cut(key, ":")
		if !present[cardID] && now.Sub(at) > forgetAfter {
			delete(s.marks, key)
			dropped = true
		}
	}
	return dropped
}

func (s *Scanner) load() {
	if s.opts.StatePath == "" {
		return
	}
	raw, err := os.ReadFile(s.opts.StatePath)
	if os.IsNotExist(err) && s.opts.LegacyStatePath != "" {
		// Its keys are card ids, so another vault's marks are inert here.
		raw, err = os.ReadFile(s.opts.LegacyStatePath)
	}
	if err != nil {
		return
	}
	marks := map[string]time.Time{}
	if json.Unmarshal(raw, &marks) == nil {
		s.marks = marks
	}
}

func (s *Scanner) save() {
	if s.opts.StatePath == "" {
		return
	}
	s.mu.Lock()
	raw, err := json.MarshalIndent(s.marks, "", "  ")
	s.mu.Unlock()
	if err == nil {
		err = fsutil.WriteFileAtomic(s.opts.StatePath, raw, 0o644)
	}
	if err != nil {
		slog.Warn("due dates: couldn't save what has been raised", "path", s.opts.StatePath, "err", err)
	}
}
