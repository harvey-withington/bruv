package app

import (
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/capture"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
)

// sourceCapture is where a pending clip's notification says it came from
// (notify.Notification.Source).
const sourceCapture = "capture"

// captureHost is what a vault's captures need beyond its files. The zero
// value works: it fetches from the public internet and notifies no one.
type captureHost struct {
	// notify raises a notification; nil when the vault is opened without
	// a service.
	notify func(notify.Request) notify.Notification

	once   sync.Once
	client *capture.Client

	// filling holds the id of each card a clip is being written into, so
	// two completions of one pending clip (the extension in two browsers,
	// a retry racing it) can't both store its media.
	filling sync.Map
}

// fetcher is the client captures fetch with.
func (h *captureHost) fetcher() *capture.Client {
	h.once.Do(func() {
		if h.client == nil {
			h.client = capture.NewClient()
		}
	})
	return h.client
}

// claim marks a card as being filled; ok is false when it already is.
// The caller releases it when done.
func (h *captureHost) claim(cardID string) (release func(), ok bool) {
	if _, busy := h.filling.LoadOrStore(cardID, struct{}{}); busy {
		return nil, false
	}
	return func() { h.filling.Delete(cardID) }, true
}
