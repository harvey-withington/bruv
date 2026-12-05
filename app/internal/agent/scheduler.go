package agent

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

const (
	// PollInterval is how often the scheduler asks which agents are due.
	PollInterval = 30 * time.Second
	// MaxConcurrent is how many agents run at once; the rest wait their
	// turn.
	MaxConcurrent = 3
)

// Scheduler runs agents when they are due, a few at a time, and on
// request. An agent has at most one run claimed at any moment, whether
// waiting its turn or under way, however it was asked for.
type Scheduler struct {
	due func() []string
	run func(ctx context.Context, cardID string)
	// Done, when set before Start, hears that an agent's claimed run is
	// over, however it ended: finished, cancelled, or dropped while it
	// waited. By then the agent is no longer claimed.
	Done func(cardID string)

	ctx    context.Context
	cancel context.CancelFunc
	slots  chan struct{}

	mu      sync.Mutex
	paused  bool
	stopped bool
	claims  map[string]*claim
	// wg counts the poll loop and every claimed run. It is only added to
	// under mu while not stopped, so it can't race Stop's wait.
	wg sync.WaitGroup
}

// claim is one run asked for: cancel ends it whether it is waiting or
// under way.
type claim struct {
	cancel  context.CancelFunc
	started bool
}

// NewScheduler makes a scheduler. due names the agents (by card) that
// should run now; run runs one, and returns when the run is over.
func NewScheduler(due func() []string, run func(ctx context.Context, cardID string)) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{due: due, run: run, ctx: ctx, cancel: cancel, slots: make(chan struct{}, MaxConcurrent), claims: map[string]*claim{}}
}

// Start begins asking, now and every interval after.
func (s *Scheduler) Start(interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			s.Tick()
			select {
			case <-s.ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// Stop ends every run, drops those still waiting, and returns once all
// have finished. Nothing can be claimed after it.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	s.mu.Unlock()
	s.cancel()
	s.wg.Wait()
}

// SetPaused holds scheduled runs back, or lets them go again. Runs under
// way carry on, and a run asked for by hand still starts.
func (s *Scheduler) SetPaused(paused bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paused = paused
}

// Paused reports whether scheduled runs are held back.
func (s *Scheduler) Paused() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.paused
}

// Claimed is how many runs are waiting or under way.
func (s *Scheduler) Claimed() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.claims)
}

// IsClaimed reports whether an agent has a run waiting or under way.
func (s *Scheduler) IsClaimed(cardID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.claims[cardID] != nil
}

// Cancel ends an agent's claimed run. found says there was one; waiting
// says it had not started, so it will never report its own end.
func (s *Scheduler) Cancel(cardID string) (found, waiting bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.claims[cardID]
	if c == nil {
		return false, false
	}
	c.cancel()
	return true, !c.started
}

// Trigger runs an agent now, whatever its schedule says.
func (s *Scheduler) Trigger(cardID string) error {
	return s.claim(cardID)
}

// Tick asks which agents are due and claims a run for each.
func (s *Scheduler) Tick() {
	s.mu.Lock()
	idle := s.paused || s.stopped
	s.mu.Unlock()
	if idle {
		return
	}
	for _, cardID := range s.due() {
		_ = s.claim(cardID) // already claimed, or stopping: nothing to do
	}
}

// claim takes the one run an agent may have and starts it. Checking and
// taking happen under one lock: a tick and a request arriving together
// must not both run the agent.
func (s *Scheduler) claim(cardID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.stopped:
		return core.Errorf(core.ErrUnavailable, "the vault is closing")
	case s.claims[cardID] != nil:
		return core.Errorf(core.ErrConflict, "this agent is already running")
	}
	ctx, cancel := context.WithCancel(s.ctx)
	c := &claim{cancel: cancel}
	s.claims[cardID] = c
	s.wg.Add(1)
	go s.work(ctx, cardID, c)
	return nil
}

// work waits for a turn and runs one claimed agent. A run cancelled or
// stopped while waiting never starts.
func (s *Scheduler) work(ctx context.Context, cardID string, c *claim) {
	defer s.wg.Done()
	defer func() {
		c.cancel()
		s.mu.Lock()
		delete(s.claims, cardID)
		s.mu.Unlock()
		if s.Done != nil {
			s.Done(cardID)
		}
	}()
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-s.slots }()

	// The turn may have come in the instant the run was cancelled.
	s.mu.Lock()
	if ctx.Err() != nil {
		s.mu.Unlock()
		return
	}
	c.started = true
	s.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			slog.Error("agent run panicked", "card", cardID, "panic", r)
		}
	}()
	s.run(ctx, cardID)
}
