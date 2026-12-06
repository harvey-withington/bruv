//go:build windows

package servertray

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"sync"

	"github.com/energye/systray"
	"golang.org/x/sys/windows"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/logging"
)

// instanceName is the tray's lock: one a signed-in user (Local\ is the
// session's own).
const instanceName = `Local\BRUV-2-server-tray`

// Run is `bruv tray`: BRUV Server's icon in the tray, until Quit tray.
// A second start while one is running does nothing.
func Run(icon []byte) error {
	name, err := windows.UTF16PtrFromString(instanceName)
	if err != nil {
		return err
	}
	lock, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return nil
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(lock)

	data, err := datadir.Default()
	if err != nil {
		return err
	}
	defer logging.Begin(data, app.Version)()
	slog.Info("BRUV Server's tray is running", "version", app.Version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The tray's message loop must stay on the thread that made it.
	runtime.LockOSThread()
	systray.Run(func() {
		systray.SetIcon(icon)
		systray.SetTitle(trayTitle)
		systray.SetTooltip(trayTooltip)
		// It has no window: either click brings the menu up.
		showMenu := func(menu systray.IMenu) { _ = menu.ShowMenu() }
		systray.SetOnClick(showMenu)
		systray.SetOnRClick(showMenu)
		AddItems(ctx, true)
		systray.AddSeparator()
		systray.AddMenuItem(itemQuit, itemQuitHint).Click(systray.Quit)
	}, cancel)
	return nil
}

// AddItems adds BRUV Server's items to the tray's menu being built, and
// keeps them current until ctx ends. Standalone (`bruv tray`) adds Open
// BRUV and the server's folders too; the desktop app is BRUV already,
// and has a data folder of its own.
func AddItems(ctx context.Context, standalone bool) {
	m := NewMonitor()
	it := &items{shown: map[*systray.MenuItem]bool{}}
	it.status = it.add(statusStopped, "")
	it.status.Disable()
	it.start = it.add(itemStart, itemStartHint)
	it.stop = it.add(itemStop, itemStopHint)
	it.restart = it.add(itemRestart, itemRestartHint)
	systray.AddSeparator()
	if standalone {
		it.open = it.add(itemOpen, itemOpenHint)
	}
	it.pair = it.add(itemPair, itemPairHint)
	for i := range requestSlots {
		it.allow[i] = it.add("", "")
		it.deny[i] = it.add("", "")
		it.allow[i].Click(func() { it.answer(i, m.Allow) })
		it.deny[i].Click(func() { it.answer(i, m.Deny) })
	}
	it.more = it.add("", "")
	it.more.Disable()
	if standalone {
		systray.AddSeparator()
		it.add(itemLogs, itemLogsHint).Click(func() { go m.OpenLogs() })
		it.add(itemData, itemDataHint).Click(func() { go m.OpenData() })
		it.open.Click(func() { go m.OpenBRUV() })
	}
	it.start.Click(func() { go m.Start() })
	it.stop.Click(func() { go m.Stop() })
	it.restart.Click(func() { go m.Restart() })
	it.pair.Click(func() { go m.PairDevice() })

	it.apply(MenuFor(m.Snapshot()))
	go m.Run(ctx)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.Changed():
				it.apply(MenuFor(m.Snapshot()))
			}
		}
	}()
}

// items are the server's items in the menu.
type items struct {
	status, start, stop, restart, open, pair, more *systray.MenuItem
	allow, deny                                    [requestSlots]*systray.MenuItem

	mu sync.Mutex
	// requests are the waiting devices the slots stand for.
	requests []RequestItem
	shown    map[*systray.MenuItem]bool
}

func (it *items) add(title, hint string) *systray.MenuItem {
	item := systray.AddMenuItem(title, hint)
	it.shown[item] = true
	return item
}

// answer runs Allow or Deny for the device in a slot, off the menu's
// message loop.
func (it *items) answer(slot int, act func(id, name string)) {
	it.mu.Lock()
	defer it.mu.Unlock()
	if slot < len(it.requests) {
		r := it.requests[slot]
		go act(r.ID, r.Name)
	}
}

// apply brings the items in line with a menu.
func (it *items) apply(menu Menu) {
	it.mu.Lock()
	defer it.mu.Unlock()
	it.status.SetTitle(menu.Status)
	enable(it.start, menu.Start)
	enable(it.stop, menu.Stop)
	enable(it.restart, menu.Restart)
	enable(it.pair, menu.Pair)
	if it.open != nil {
		enable(it.open, menu.Open)
	}
	it.requests = menu.Requests
	for i := range requestSlots {
		used := i < len(menu.Requests)
		if used {
			r := menu.Requests[i]
			it.allow[i].SetTitle(r.Allow)
			it.allow[i].SetTooltip(fmt.Sprintf(itemAllowHint, r.Name))
			it.deny[i].SetTitle(r.Deny)
			it.deny[i].SetTooltip(fmt.Sprintf(itemDenyHint, r.Name))
		}
		it.show(it.allow[i], used)
		it.show(it.deny[i], used)
	}
	if menu.More != "" {
		it.more.SetTitle(menu.More)
	}
	it.show(it.more, menu.More != "")
}

// show shows or hides an item; the library adds and removes it from the
// menu, so each is done only when it changes.
func (it *items) show(item *systray.MenuItem, visible bool) {
	if it.shown[item] == visible {
		return
	}
	it.shown[item] = visible
	if visible {
		item.Show()
	} else {
		item.Hide()
	}
}

func enable(item *systray.MenuItem, on bool) {
	if on == !item.Disabled() {
		return
	}
	if on {
		item.Enable()
	} else {
		item.Disable()
	}
}
