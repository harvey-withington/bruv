// Package events carries what changed from the services to whoever is
// watching: every open window and paired device.
//
// A Hub numbers its events and remembers the most recent ones, so a client
// that drops its connection asks for everything after the last number it
// saw and misses nothing. A client too far behind to be caught up (or one
// that last spoke to a hub that has since restarted) is told to reset:
// reload what it shows and carry on from there. No event is ever dropped
// silently; a subscriber that cannot keep up is disconnected and resumes
// the same way.
package events

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Event is one thing that changed. Payload must marshal to JSON.
type Event struct {
	Seq     uint64    `json:"seq"`
	Topic   string    `json:"topic"`
	Payload any       `json:"payload"`
	At      time.Time `json:"at"`
}

// Cursor says where a subscriber got to: the hub it was listening to and
// the last event it saw. The zero Cursor is a subscriber that has seen
// nothing and wants only what happens from now on.
type Cursor struct {
	Epoch string
	Seq   uint64
}

// Subscription is one listener's feed.
type Subscription struct {
	// Reset is true when the hub could not catch the subscriber up from
	// its cursor: it must reload its state. Backlog is then empty.
	Reset bool
	// Backlog holds the events published since the cursor, oldest first.
	Backlog []Event
	// Events delivers what is published from now on. The hub closes it
	// when the subscriber falls too far behind, and when the hub closes.
	Events <-chan Event
	// Cursor is where the subscription starts, for a subscriber that had
	// none.
	Cursor Cursor

	cancel func()
}

// Close ends the subscription. Safe to call more than once.
func (s *Subscription) Close() { s.cancel() }

const (
	// DefaultHistory is how many events a hub keeps for resuming.
	DefaultHistory = 2048
	// subscriberBuffer is how far behind a live subscriber may fall
	// before it is disconnected to resume.
	subscriberBuffer = 256
)

// Hub fans events out to subscribers.
type Hub struct {
	mu      sync.Mutex
	epoch   string
	seq     uint64
	history []Event // ring: the last len(history) events, oldest first
	limit   int
	subs    map[chan Event]struct{}
	closed  bool
}

// NewHub returns a hub that remembers its last `history` events
// (DefaultHistory when zero or less).
func NewHub(history int) *Hub {
	if history <= 0 {
		history = DefaultHistory
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	return &Hub{epoch: hex.EncodeToString(b), limit: history, subs: map[chan Event]struct{}{}}
}

// Epoch identifies this hub; a cursor from another one cannot be resumed.
func (h *Hub) Epoch() string { return h.epoch }

// Publish sends an event to every subscriber. It never blocks. A nil hub
// publishes nothing, so a service can be built without one.
func (h *Hub) Publish(topic string, payload any) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.seq++
	ev := Event{Seq: h.seq, Topic: topic, Payload: payload, At: time.Now().UTC()}
	if len(h.history) == h.limit {
		h.history = append(h.history[:0], h.history[1:]...)
	}
	h.history = append(h.history, ev)
	for ch := range h.subs {
		select {
		case ch <- ev:
		default:
			// Too far behind: disconnect it. It resumes from its cursor
			// and gets what it missed from the history.
			delete(h.subs, ch)
			close(ch)
		}
	}
}

// Subscribe starts a feed from the cursor.
func (h *Hub) Subscribe(from Cursor) *Subscription {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan Event, subscriberBuffer)
	sub := &Subscription{Events: ch, Cursor: Cursor{Epoch: h.epoch, Seq: h.seq}}
	if h.closed {
		close(ch)
		sub.cancel = func() {}
		return sub
	}

	switch {
	case from == (Cursor{}):
		// A new listener: nothing to catch up on.
	case from.Epoch != h.epoch || from.Seq > h.seq || from.Seq < h.oldestResumable():
		sub.Reset = true
	default:
		for _, ev := range h.history {
			if ev.Seq > from.Seq {
				sub.Backlog = append(sub.Backlog, ev)
			}
		}
	}

	h.subs[ch] = struct{}{}
	var once sync.Once
	sub.cancel = func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if _, ok := h.subs[ch]; ok {
				delete(h.subs, ch)
				close(ch)
			}
		})
	}
	return sub
}

// oldestResumable is the lowest cursor the history can still serve.
func (h *Hub) oldestResumable() uint64 {
	if len(h.history) == 0 {
		return h.seq
	}
	return h.history[0].Seq - 1
}

// Close disconnects every subscriber and makes Publish a no-op.
func (h *Hub) Close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for ch := range h.subs {
		close(ch)
	}
	h.subs = map[chan Event]struct{}{}
}
