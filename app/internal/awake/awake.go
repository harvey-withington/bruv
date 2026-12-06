// Package awake keeps the computer from sleeping while the desktop app
// shares its server: a laptop left by the pool would otherwise sleep, and
// the phone would lose it. Closing a laptop's lid still does what the
// power settings say.
package awake

import (
	"context"
	"sync"
	"time"

	"github.com/harvey-withington/bruv/app/internal/settings"
)

// checkEvery is how often the power source is looked at again: a laptop
// unplugged while awake goes back to sleeping as usual within it.
const checkEvery = 30 * time.Second

// Keeper holds the computer awake as its mode says, until it is closed.
type Keeper struct {
	modes  chan string
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
}

// power is what the keeper needs of the system.
type power interface {
	// onMains says whether the computer runs from the wall; a desktop
	// without a battery always does.
	onMains() bool
	// hold asks the system not to sleep, or stops asking. It is called
	// from one goroutine, locked to its thread.
	hold(bool)
}

// New starts a keeper that holds nothing until Set says otherwise.
func New() *Keeper { return start(system{}) }

func start(p power) *Keeper {
	ctx, cancel := context.WithCancel(context.Background())
	k := &Keeper{modes: make(chan string, 1), cancel: cancel, done: make(chan struct{})}
	go k.run(ctx, p)
	return k
}

// Set changes the mode: settings.AwakeNever, AwakePluggedIn or AwakeAlways.
func (k *Keeper) Set(mode string) {
	select {
	case <-k.done:
		return
	default:
	}
	// Only the latest mode matters: one waiting is replaced.
	select {
	case <-k.modes:
	default:
	}
	k.modes <- mode
}

// Close stops holding the computer awake, and the keeper.
func (k *Keeper) Close() {
	k.once.Do(func() {
		k.cancel()
		<-k.done
	})
}

// Wanted says whether the computer should be held awake in a mode, from
// what it runs on.
func Wanted(mode string, onMains bool) bool {
	return mode == settings.AwakeAlways || (mode == settings.AwakePluggedIn && onMains)
}

func (k *Keeper) run(ctx context.Context, p power) {
	defer close(k.done)
	lockThread()
	mode, holding := settings.AwakeNever, false
	apply := func() {
		if want := Wanted(mode, p.onMains()); want != holding {
			p.hold(want)
			holding = want
		}
	}
	tick := time.NewTicker(checkEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			if holding {
				p.hold(false)
			}
			return
		case mode = <-k.modes:
			apply()
		case <-tick.C:
			apply()
		}
	}
}
