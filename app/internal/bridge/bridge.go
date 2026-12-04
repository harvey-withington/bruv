// Package bridge is the desktop app: the only package that imports Wails.
// It starts the service and its HTTP server on loopback, opens the window,
// and binds the Shell. The window's UI then talks to the server like any
// other client.
package bridge

import (
	"crypto/rand"
	"encoding/hex"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
)

// webviewOrigins are the origins Wails serves the window from, in a build
// and under `wails dev`.
var webviewOrigins = []string{"http://wails.localhost", "wails://wails.localhost", "http://localhost:34115", "http://wails.localhost:34115"}

// Run starts BRUV's desktop app and returns when its window closes.
func Run(frontend fs.FS) error {
	token, err := newToken()
	if err != nil {
		return err
	}
	data, err := datadir.Default()
	if err != nil {
		return err
	}
	svc, err := app.New(app.Options{Desktop: true, Data: data})
	if err != nil {
		return err
	}
	defer svc.Close()
	server, err := remote.Listen("127.0.0.1:0", remote.NewHandler(svc, remote.Options{
		Auth:     remote.StaticToken(token),
		Origins:  webviewOrigins,
		Frontend: frontend,
	}))
	if err != nil {
		return err
	}
	defer server.Close()

	shell := &Shell{local: LocalServer{URL: server.URL(), Token: token}}
	return wails.Run(&options.App{
		Title:       "BRUV",
		Width:       1280,
		Height:      800,
		MinWidth:    360,
		MinHeight:   480,
		AssetServer: &assetserver.Options{Assets: frontend},
		Bind:        []any{shell},
	})
}

// newToken makes the secret the window presents to the local server.
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
