package remote

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/devices"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

// A vault's event feed, as server-sent events. Each message's id is a
// cursor ("<hub>:<number>"); a client that reconnects sends the last one
// it saw as Last-Event-ID and gets everything since. Three messages are
// the stream's own rather than the app's:
//
//	ready  first on every connection: the id is where the feed starts
//	reset  the server could not catch the client up; reload and carry on
//	(a comment line every heartbeat, so a dead connection is noticed)
//
// The stream ends when the client falls too far behind, the vault closes
// or the server shuts down (the client reconnects with its cursor each
// time), and when its device is unpaired (the reconnect is refused).
// The machine's own feed, /server/events, speaks the same way.

const (
	eventReady = "ready"
	eventReset = "reset"
)

// heartbeat is how often an idle stream says it is still there.
var heartbeat = 25 * time.Second

func eventsHandler(auth Authenticator, resolve func(*http.Request) (*events.Hub, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub, err := resolve(r)
		if err != nil {
			status := http.StatusInternalServerError
			if core.CodeOf(err) == core.ErrNotFound {
				status = http.StatusNotFound
			}
			http.Error(w, err.Error(), status)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "this connection can't stream", http.StatusInternalServerError)
			return
		}

		// Closed when the device is unpaired; nil (never) for a caller
		// that can't be.
		var revoked <-chan struct{}
		if device, ok := devices.Caller(r.Context()); ok && auth != nil {
			revoked = auth.Revoked(device.ID)
		}

		sub := hub.Subscribe(parseCursor(r.Header.Get("Last-Event-ID")))
		defer sub.Close()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no") // a proxy must not hold the stream back
		w.WriteHeader(http.StatusOK)

		if sub.Reset {
			writeEvent(w, sub.Cursor, eventReset, struct{}{})
		}
		writeEvent(w, sub.Cursor, eventReady, struct{}{})
		for _, ev := range sub.Backlog {
			writeEvent(w, events.Cursor{Epoch: sub.Cursor.Epoch, Seq: ev.Seq}, ev.Topic, ev.Payload)
		}
		flusher.Flush()

		tick := time.NewTicker(heartbeat)
		defer tick.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-revoked:
				return
			case ev, open := <-sub.Events:
				if !open {
					return
				}
				writeEvent(w, events.Cursor{Epoch: sub.Cursor.Epoch, Seq: ev.Seq}, ev.Topic, ev.Payload)
			case <-tick.C:
				fmt.Fprint(w, ": still here\n\n")
			}
			flusher.Flush()
		}
	})
}

func writeEvent(w http.ResponseWriter, at events.Cursor, topic string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		slog.Error("events: payload won't marshal", "topic", topic, "err", err)
		return
	}
	fmt.Fprintf(w, "id: %s:%d\nevent: %s\ndata: %s\n\n", at.Epoch, at.Seq, topic, data)
}

// parseCursor reads a Last-Event-ID; anything else is a new listener.
func parseCursor(id string) events.Cursor {
	epoch, number, ok := strings.Cut(id, ":")
	if !ok || epoch == "" {
		return events.Cursor{}
	}
	seq, err := strconv.ParseUint(number, 10, 64)
	if err != nil {
		return events.Cursor{}
	}
	return events.Cursor{Epoch: epoch, Seq: seq}
}
