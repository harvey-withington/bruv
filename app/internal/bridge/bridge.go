// Package bridge is the desktop app: the only package that imports Wails.
// It starts the service and its HTTP server on loopback, opens the window,
// and binds the Shell. The window's UI then talks to the server like any
// other client.
package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/checkout"
	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/device"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/locallink"
	"github.com/harvey-withington/bruv/app/internal/logging"
	"github.com/harvey-withington/bruv/app/internal/remote"
	"github.com/harvey-withington/bruv/app/internal/settings"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// windowDevice is the name the desktop window is paired under.
const windowDevice = "Desktop app"

// Run starts BRUV's desktop app and returns when it is quit. trayIcon is
// the icon it shows in the system tray, where there is one; inTray starts
// it there, with no window.
func Run(frontend fs.FS, trayIcon []byte, inTray bool) error {
	data, err := datadir.Default()
	if err != nil {
		return err
	}
	defer logging.Begin(data, app.Version)()
	// The desktop app is on the computer its user sits at, so the "system"
	// channel is that computer's own notifications. A headless server has
	// nobody at its screen: it reaches phones by web push instead.
	svc, err := app.New(app.Options{Desktop: true, Data: data, SystemNotify: device.Notify, Updater: app.ProgramUpdater()})
	if err != nil {
		return err
	}
	defer svc.Close()
	svc.OpenVaults()
	svc.WatchUpdates()
	// The window is a paired device like any other, enrolled here in
	// process: its token is kept in this device's own zone, so the same
	// device comes back at each start.
	tokenPath, err := data.Client("device-token.txt")
	if err != nil {
		return err
	}
	token, err := svc.Devices().SelfEnrol(tokenPath, windowDevice)
	if err != nil {
		return err
	}
	ui, err := settings.OpenUI(data)
	if err != nil {
		return err
	}
	prefs, err := ui.Get()
	if err != nil {
		return err
	}
	// The chat engine that drives this computer's CLIs, for the window's
	// chats whichever server it shows (decision 0011).
	// Its sessions' board tools are the shell's to find, made below.
	var window atomic.Pointer[Shell]
	engine := uncliengine.Start(uncliengine.Options{
		DataDir:  filepath.Join(data.Root(), "uncli"),
		Computer: svc.Name(),
		Origins:  remote.DesktopOrigins,
		// A session another device made through the server API (when the
		// AI settings share this computer's CLIs) is the service's; the
		// rest are the window's.
		MCPServers: func(session string) map[string]uncliengine.MCPServer {
			if svc.UncliOwns(session) {
				return svc.UncliServers(session)
			}
			if s := window.Load(); s != nil {
				return s.uncliServers(session)
			}
			return nil
		},
		Decide: func(call uncliengine.ToolCall) uncliengine.Decision {
			if svc.UncliOwns(call.Session) {
				return svc.UncliDecide(call)
			}
			if s := window.Load(); s != nil {
				return s.uncliDecide(call)
			}
			return uncliengine.Decision{Decision: uncliengine.DecisionDeny, Reason: "BRUV is still starting."}
		},
		Waiting: func(session, what string) {
			if svc.UncliOwns(session) {
				svc.NotifyChatWaiting(what)
				return
			}
			if s := window.Load(); s != nil {
				s.uncliWaiting(what)
			}
		},
	})
	defer engine.Close()
	if err := svc.UseUncli(engine); err != nil {
		return err
	}
	owner, _ := svc.Devices().Authenticate(token)
	chatsPath, err := data.Client("uncli_chats.json")
	if err != nil {
		return err
	}
	handler := remote.NewHandler(svc, remote.Options{
		Origins:    remote.DesktopOrigins,
		Frontend:   frontend,
		LocalPair:  true, // the clipper extension pairs itself
		Uncli:      engine.Handler(),
		UncliOwner: owner.ID,
	})
	sharing, err := newSharer(data, svc, handler)
	if err != nil {
		return err
	}
	// On a port the clipper extension can find: the one the user pinned,
	// else the first free of the few it looks on.
	server, err := remote.ListenLocal(prefs.LocalServerPort, sharing.gate(handler))
	if err != nil {
		return err
	}
	defer server.Close()
	svc.SetListenAddress(server.Addr())
	sharing.local = server.Addr()
	sharing.start()
	defer sharing.close()

	slog.Info("BRUV is running", "version", app.Version, "url", server.URL(), "data", data.Root())
	servers, err := connections.Open(data)
	if err != nil {
		return err
	}
	linkLocalServer(data, servers, len(svc.Server().ListRepos()) > 0)
	copies, err := checkout.Open(data)
	if err != nil {
		return err
	}
	shell := &Shell{local: localServer{URL: server.URL(), Token: token}, servers: servers, copies: copies, ui: ui, svc: svc, data: data, sharing: sharing, uncli: engine, uncliChats: uncliengine.OpenChats(chatsPath)}
	window.Store(shell)
	svc.CarryOnUncliChats(prefs.ChatEngine == llm.EngineUncli && prefs.UncliCarryOn)
	store, err := openBounds(data)
	if err != nil {
		return err
	}
	// The window's browser keeps its profile in this data folder, not in
	// %APPDATA%\bruv.exe, which is where BRUV 1.0's is (the same program
	// name): the two must not share one, nor one data folder's window
	// another's.
	profile, err := data.Client("webview")
	if err != nil {
		return err
	}
	life := &lifecycle{keeper: newKeeper(store)}
	life.keeper.tray = inTray
	width, height, hidden := life.keeper.opening()
	// Stops what runs beside the window (the tray, the keeper's watch).
	var stop context.CancelFunc
	return wails.Run(&options.App{
		Title:       "BRUV",
		Width:       width,
		Height:      height,
		MinWidth:    360,
		MinHeight:   480,
		StartHidden: hidden,
		AssetServer: &assetserver.Options{Assets: frontend},
		Bind:        []any{shell},
		Windows:     &windows.Options{WebviewUserDataPath: profile},
		// One desktop app for each data folder: started again, it brings
		// this window forward instead of opening the same vaults twice.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               instanceID(data.Root()),
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { go life.raise() },
		},
		OnStartup: func(ctx context.Context) {
			var running context.Context
			running, stop = context.WithCancel(ctx)
			win := wailsFrame{ctx: ctx}
			shell.pick = win
			life.start(win, startTray(running, trayIcon, trayActions{
				show:        win.raise,
				quit:        life.quit,
				dataFolder:  shell.ApplyDataFolderOpen,
				pauseAgents: func(paused bool) { pauseAgents(svc, paused) },
				unread:      func() int { return unreadNotifications(svc) },
			}))
			go life.keeper.watch(running, rememberEvery)
		},
		OnDomReady: func(ctx context.Context) {
			guardFocus()
			life.keeper.restore(wailsFrame{ctx: ctx})
		},
		OnBeforeClose: func(context.Context) bool { return life.closing() },
		OnShutdown: func(context.Context) {
			if stop != nil {
				stop()
			}
		},
	})
}

// linkLocalLimit bounds linking with the server on this computer at
// start: it is on loopback, and answers at once or not at all.
const linkLocalLimit = 10 * time.Second

// linkLocalServer has the app use the BRUV Server installed on its
// computer, at its first start with one there (internal/locallink).
// Failing that, the app starts on its own server, as it would have
// anyway, and tries again at the next start.
func linkLocalServer(data datadir.Dir, servers *connections.Store, hasOwnVaults bool) {
	ctx, cancel := context.WithTimeout(context.Background(), linkLocalLimit)
	defer cancel()
	linked, err := locallink.NewLinker(servers).AtStart(ctx, locallink.Start{
		Data:         data,
		Locate:       locallink.InstalledURL,
		HasOwnVaults: hasOwnVaults,
	})
	switch {
	case err != nil:
		slog.Warn("couldn't link with the BRUV Server on this computer", "error", err)
	case linked:
		slog.Info("linked with the BRUV Server on this computer", "in use", !hasOwnVaults)
	}
}

// instanceID names the running desktop app to a second one started on
// the same data folder. Another data folder is another BRUV, and may run
// beside it.
func instanceID(dataRoot string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dataRoot))))
	return "bruv-2-desktop-" + hex.EncodeToString(sum[:8])
}
