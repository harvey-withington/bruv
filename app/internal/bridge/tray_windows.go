//go:build windows

package bridge

import (
	"context"
	"log/slog"
	"runtime"
	"time"

	"github.com/energye/systray"

	"github.com/harvey-withington/bruv/app/internal/servertray"
)

// trayRefresh is how often the tooltip's unread count is brought up to date.
const trayRefresh = 15 * time.Second

// startTray puts BRUV's icon in the system tray, with its menu, until ctx
// ends. It reports whether there is a tray: with one, closing the window
// only hides it, so agents keep running.
func startTray(ctx context.Context, icon []byte, actions trayActions) bool {
	if len(icon) == 0 {
		return false
	}
	go func() {
		// The tray's message loop must stay on the thread that made it.
		runtime.LockOSThread()
		systray.Run(func() { buildTray(ctx, icon, actions) }, func() {})
	}()
	go func() {
		<-ctx.Done()
		systray.Quit()
	}()
	return true
}

func buildTray(ctx context.Context, icon []byte, actions trayActions) {
	systray.SetIcon(icon)
	systray.SetTitle(trayTitle)
	systray.SetTooltip(tooltip(actions.unread()))

	// Whatever a click does runs off the message loop, which it would
	// otherwise hold up.
	systray.SetOnClick(func(systray.IMenu) { go actions.show() })
	systray.SetOnDClick(func(systray.IMenu) { go actions.show() })
	// Asked for by hand: in a windowed program the library's own right
	// click doesn't reliably bring the menu up.
	systray.SetOnRClick(func(menu systray.IMenu) { _ = menu.ShowMenu() })

	systray.AddMenuItem(trayShow, trayShowHint).Click(func() { go actions.show() })
	systray.AddSeparator()
	pause := systray.AddMenuItemCheckbox(trayPause, trayPauseHint, false)
	pause.Click(func() {
		paused := !pause.Checked()
		if paused {
			pause.Check()
		} else {
			pause.Uncheck()
		}
		go actions.pauseAgents(paused)
	})
	// A BRUV Server installed on this computer is controlled from here
	// too, so it needs no tray of its own (internal/servertray).
	if servertray.Installed() {
		systray.AddSeparator()
		servertray.AddItems(ctx, false)
	}
	systray.AddSeparator()
	systray.AddMenuItem(trayDataFolder, trayDataHint).Click(func() {
		go func() {
			if err := actions.dataFolder(); err != nil {
				slog.Warn("the tray couldn't open the data folder", "error", err)
			}
		}()
	})
	systray.AddSeparator()
	systray.AddMenuItem(trayQuit, trayQuitHint).Click(func() { go actions.quit() })

	go func() {
		ticker := time.NewTicker(trayRefresh)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				systray.SetTooltip(tooltip(actions.unread()))
			}
		}
	}()
}
