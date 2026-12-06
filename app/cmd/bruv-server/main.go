// Command bruv-server is BRUV Server: the server, its service, its tray
// and its command lines (internal/launch), without the desktop app, so
// without Wails or WebView2. It is what a server install runs, and with
// -frontend it serves a frontend being worked on.
package main

import (
	"os"

	"github.com/harvey-withington/bruv/app/build/windows"
	"github.com/harvey-withington/bruv/app/frontend"
	"github.com/harvey-withington/bruv/app/internal/launch"
)

func main() {
	os.Exit(launch.Main(os.Args[1:], launch.Assets{
		Name:     "bruv-server",
		Frontend: frontend.Dist,
		TrayIcon: windows.Icon,
	}))
}
