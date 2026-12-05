// Package bridge is the desktop app: the only package that imports Wails.
// It starts the service and its HTTP server on loopback, opens the window,
// and binds the Shell. The window's UI then talks to the server like any
// other client.
package bridge

import (
	"context"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/logging"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

// windowDevice is the name the desktop window is paired under.
const windowDevice = "Desktop app"

// Run starts BRUV's desktop app and returns when its window closes.
func Run(frontend fs.FS) error {
	data, err := datadir.Default()
	if err != nil {
		return err
	}
	stopLog, err := logging.Start(data, os.Stderr, time.Now())
	if err != nil {
		slog.Warn("the log is not being kept in a file", "error", err)
	}
	defer stopLog()
	svc, err := app.New(app.Options{Desktop: true, Data: data})
	if err != nil {
		return err
	}
	defer svc.Close()
	svc.OpenVaults()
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
	// On a port the clipper extension can find: the one the user pinned,
	// else the first free of the few it looks on.
	server, err := remote.ListenLocal(prefs.LocalServerPort, remote.NewHandler(svc, remote.Options{
		Origins:   remote.DesktopOrigins,
		Frontend:  frontend,
		LocalPair: true, // the clipper extension pairs itself
	}))
	if err != nil {
		return err
	}
	defer server.Close()

	slog.Info("BRUV is running", "version", app.Version, "url", server.URL(), "data", data.Root())
	shell := &Shell{local: LocalServer{URL: server.URL(), Token: token}, ui: ui, svc: svc, data: data}
	return wails.Run(&options.App{
		Title:       "BRUV",
		Width:       1280,
		Height:      800,
		MinWidth:    360,
		MinHeight:   480,
		AssetServer: &assetserver.Options{Assets: frontend},
		Bind:        []any{shell},
		OnStartup: func(ctx context.Context) {
			shell.pick = wailsPicker{ctx: ctx}
		},
	})
}
