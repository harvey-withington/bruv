package app

import (
	"slices"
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

	// jobs remembers what became of the clips the extension sent under a
	// job id, so one sent again (its answer was lost on the way) gets the
	// same answer instead of a second card.
	jobsMu   sync.Mutex
	jobs     map[string]*clipJob
	jobOrder []string
}

// maxClipJobs is how many sent clips are remembered. An answer is lost
// to one clip at a time; this only has to outlast the retries of a few.
const maxClipJobs = 256

// clipJob is one clip sent under a job id: being made into a card, or
// made.
type clipJob struct {
	done   chan struct{}
	result *CaptureResult
}

// perJob runs capture for a job id once. A second call with the same id
// waits for the first and is given its result; a capture that failed is
// forgotten, so sending it again tries again.
func (h *captureHost) perJob(id string, capture func() (*CaptureResult, error)) (*CaptureResult, error) {
	h.jobsMu.Lock()
	if job, known := h.jobs[id]; known {
		h.jobsMu.Unlock()
		<-job.done
		if job.result != nil {
			return job.result, nil
		}
		return h.perJob(id, capture) // the first try failed: this one is its own
	}
	if h.jobs == nil {
		h.jobs = map[string]*clipJob{}
	}
	job := &clipJob{done: make(chan struct{})}
	h.jobs[id] = job
	h.jobOrder = append(h.jobOrder, id)
	if len(h.jobOrder) > maxClipJobs {
		delete(h.jobs, h.jobOrder[0])
		h.jobOrder = h.jobOrder[1:]
	}
	h.jobsMu.Unlock()

	result, err := capture()
	h.jobsMu.Lock()
	if err != nil {
		delete(h.jobs, id)
		h.jobOrder = slices.DeleteFunc(h.jobOrder, func(other string) bool { return other == id })
	} else {
		job.result = result
	}
	h.jobsMu.Unlock()
	close(job.done)
	return result, err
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
