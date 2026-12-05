// Command bruv-server is BRUV without a window, and without the frontend
// built in: the server for development, pointed at a built frontend with
// -frontend. What is installed on a server is the desktop binary, which
// does the same with --server and carries its frontend.
package main

import (
	"os"

	"github.com/harvey-withington/bruv-2.0/app/internal/repocli"
	"github.com/harvey-withington/bruv-2.0/app/internal/serve"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "repo" {
		os.Exit(repocli.Run(os.Args[2:], os.Stdout, os.Stderr))
	}
	os.Exit(serve.Main(serve.Binary{Name: "bruv-server"}, os.Args[1:]))
}
