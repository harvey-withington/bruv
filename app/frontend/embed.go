// Package frontend is the built frontend (frontend/dist), for the
// programs that carry it: the desktop app and BRUV Server. Until it is
// built the folder holds only .gitkeep, and the programs serve nothing.
package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Dist is the built frontend, its index.html at the top.
var Dist = func() fs.FS {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err) // "dist" is a valid path: it can't fail
	}
	return dist
}()
