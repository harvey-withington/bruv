package main

import (
	"os"

	"github.com/harvey-withington/bruv/app/build/windows"
	"github.com/harvey-withington/bruv/app/frontend"
	"github.com/harvey-withington/bruv/app/internal/bridge"
	"github.com/harvey-withington/bruv/app/internal/launch"
)

// One program, several ways to run it: see internal/launch. This is the
// desktop app's, with its window; cmd/bruv-server is BRUV Server's,
// without one.
func main() {
	os.Exit(launch.Main(os.Args[1:], launch.Assets{
		Name:     "bruv",
		Frontend: frontend.Dist,
		TrayIcon: windows.Icon,
		Desktop:  bridge.Run,
	}))
}
