package awake

import (
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/settings"
)

func TestWhenTheComputerIsHeldAwake(t *testing.T) {
	cases := []struct {
		mode    string
		onMains bool
		want    bool
	}{
		{settings.AwakeNever, true, false},
		{settings.AwakePluggedIn, true, true},
		{settings.AwakePluggedIn, false, false},
		{settings.AwakeAlways, false, true},
		{"", true, false},
	}
	for _, c := range cases {
		if got := Wanted(c.mode, c.onMains); got != c.want {
			t.Errorf("Wanted(%q, mains %v) = %v", c.mode, c.onMains, got)
		}
	}
}

// fakePower records what the keeper asked for.
type fakePower struct {
	mu    sync.Mutex
	mains bool
	holds []bool
}

func (p *fakePower) onMains() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mains
}

func (p *fakePower) hold(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.holds = append(p.holds, on)
}

func (p *fakePower) seen() []bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]bool(nil), p.holds...)
}

func waitFor(t *testing.T, p *fakePower, want ...bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if got := p.seen(); len(got) == len(want) {
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("holds = %v, want %v", got, want)
				}
			}
			return
		}
	}
	t.Fatalf("holds = %v, want %v", p.seen(), want)
}

func TestTheKeeperHoldsAsItsModeSaysAndLetsGoWhenClosed(t *testing.T) {
	p := &fakePower{mains: true}
	k := start(p)
	k.Set(settings.AwakePluggedIn)
	waitFor(t, p, true)
	k.Set(settings.AwakeAlways) // already held: nothing new asked
	k.Set(settings.AwakeNever)
	waitFor(t, p, true, false)
	k.Set(settings.AwakeAlways)
	waitFor(t, p, true, false, true)
	k.Close()
	waitFor(t, p, true, false, true, false)
	k.Set(settings.AwakeAlways) // closed: ignored, and doesn't block
	k.Close()
}
