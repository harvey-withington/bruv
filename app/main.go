package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/harvey-withington/bruv-2.0/app/internal/bridge"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	if err := bridge.Run(dist); err != nil {
		log.Fatal(err)
	}
}
