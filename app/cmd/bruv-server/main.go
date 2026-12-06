// Command bruv-server is BRUV without a window, and without the frontend
// built in: the server for development, pointed at a built frontend with
// -frontend. What is installed on a server is the desktop binary, which
// does the same with --server and carries its frontend.
package main

import (
	"os"

	"github.com/harvey-withington/bruv/app/internal/paircli"
	"github.com/harvey-withington/bruv/app/internal/repocli"
	"github.com/harvey-withington/bruv/app/internal/serve"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "repo" {
		os.Exit(repocli.Run(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "pair" {
		os.Exit(paircli.Run(os.Args[2:], os.Stdin, os.Stdout, os.Stderr, false))
	}
	os.Exit(serve.Main(serve.Binary{Name: "bruv-server"}, os.Args[1:]))
}
