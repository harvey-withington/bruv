package main

import (
	"embed"
	"io/fs"
	"log"
	"os"

	"github.com/harvey-withington/bruv-2.0/app/internal/launch"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIcon []byte

// One program, several ways to run it: see internal/launch.
func main() {
	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(launch.Main(os.Args[1:], launch.Assets{Frontend: dist, TrayIcon: trayIcon}))
}
