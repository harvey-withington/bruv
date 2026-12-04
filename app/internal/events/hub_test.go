package events

import (
	"sync"
	"testing"
)

func TestSubscriberReceivesEventsInOrder(t *testing.T) {
	h := NewHub(0)
	sub := h.Subscribe(Cursor{})
	defer sub.Close()
	h.Publish("a", 1)
	h.Publish("b", 2)

	first, second := <-sub.Events, <-sub.Events
	if first.Seq != 1 || first.Topic != "a" || second.Seq != 2 || second.Topic != "b" {
		t.Fatalf("got %+v then %+v", first, second)
	}
	if sub.Reset || len(sub.Backlog) != 0 {
		t.Fatalf("a new subscriber should start clean, got reset=%v backlog=%d", sub.Reset, len(sub.Backlog))
	}
}

func TestResumeReplaysWhatWasMissed(t *testing.T) {
	h := NewHub(0)
	first := h.Subscribe(Cursor{})
	h.Publish("a", nil)
	seen := <-first.Events
	first.Close()

	h.Publish("b", nil)
	h.Publish("c", nil)

	sub := h.Subscribe(Cursor{Epoch: h.Epoch(), Seq: seen.Seq})
	defer sub.Close()
	if sub.Reset {
		t.Fatal("a cursor inside the history must resume, not reset")
	}
	if len(sub.Backlog) != 2 || sub.Backlog[0].Topic != "b" || sub.Backlog[1].Topic != "c" {
		t.Fatalf("backlog = %+v", sub.Backlog)
	}
}

func TestResumeAtTheLatestEventHasNothingToReplay(t *testing.T) {
	h := NewHub(0)
	h.Publish("a", nil)
	sub := h.Subscribe(Cursor{Epoch: h.Epoch(), Seq: 1})
	defer sub.Close()
	if sub.Reset || len(sub.Backlog) != 0 {
		t.Fatalf("reset=%v backlog=%d", sub.Reset, len(sub.Backlog))
	}
}

func TestResumeResetsWhenItCannotCatchUp(t *testing.T) {
	h := NewHub(2)
	for range 5 {
		h.Publish("x", nil)
	}
	cases := map[string]Cursor{
		"fell out of the history": {Epoch: h.Epoch(), Seq: 1},
		"another hub":             {Epoch: "someone-else", Seq: 4},
		"ahead of the hub":        {Epoch: h.Epoch(), Seq: 99},
	}
	for name, cursor := range cases {
		sub := h.Subscribe(cursor)
		if !sub.Reset || len(sub.Backlog) != 0 {
			t.Errorf("%s: reset=%v backlog=%d, want a reset", name, sub.Reset, len(sub.Backlog))
		}
		if sub.Cursor.Seq != 5 {
			t.Errorf("%s: cursor = %d, want 5", name, sub.Cursor.Seq)
		}
		sub.Close()
	}

	// The oldest event still held can be resumed from just before it.
	sub := h.Subscribe(Cursor{Epoch: h.Epoch(), Seq: 3})
	defer sub.Close()
	if sub.Reset || len(sub.Backlog) != 2 {
		t.Fatalf("reset=%v backlog=%d, want the two held events", sub.Reset, len(sub.Backlog))
	}
}

func TestSlowSubscriberIsDisconnectedAndCanResume(t *testing.T) {
	h := NewHub(0)
	sub := h.Subscribe(Cursor{})
	for range subscriberBuffer + 10 {
		h.Publish("x", nil)
	}

	var last uint64
	for ev := range sub.Events { // ends: the hub closed the channel
		last = ev.Seq
	}
	if last != subscriberBuffer {
		t.Fatalf("read up to %d before the disconnect, want %d", last, subscriberBuffer)
	}
	sub.Close() // closing after the hub dropped it must not panic

	resumed := h.Subscribe(Cursor{Epoch: h.Epoch(), Seq: last})
	defer resumed.Close()
	if resumed.Reset || len(resumed.Backlog) != 10 {
		t.Fatalf("reset=%v backlog=%d, want the 10 missed events", resumed.Reset, len(resumed.Backlog))
	}
}

func TestCloseDisconnectsSubscribersAndSilencesPublish(t *testing.T) {
	h := NewHub(0)
	sub := h.Subscribe(Cursor{})
	h.Close()
	h.Close()
	if _, open := <-sub.Events; open {
		t.Fatal("the subscriber's channel should be closed")
	}
	h.Publish("x", nil)
	sub.Close()

	late := h.Subscribe(Cursor{})
	if _, open := <-late.Events; open {
		t.Fatal("subscribing to a closed hub should give a closed channel")
	}
	late.Close()
}

func TestNilHubPublishesNothing(t *testing.T) {
	var h *Hub
	h.Publish("x", nil)
	h.Close()
}

func TestConcurrentPublishSubscribeClose(t *testing.T) {
	h := NewHub(64)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 500 {
				h.Publish("x", nil)
			}
		}()
		go func() {
			defer wg.Done()
			for range 50 {
				sub := h.Subscribe(Cursor{})
				select {
				case <-sub.Events:
				default:
				}
				sub.Close()
			}
		}()
	}
	wg.Wait()
	h.Close()
}
