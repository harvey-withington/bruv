// Command bruv-server is BRUV without a window: the same service and HTTP
// server the desktop app runs, for a machine other devices connect to.
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9870", "address to listen on")
	frontend := flag.String("frontend", "", "folder holding the built frontend (app/frontend/dist)")
	flag.Parse()

	opts := remote.Options{Auth: remote.StaticToken(os.Getenv("BRUV_TOKEN"))}
	if *frontend != "" {
		opts.Frontend = os.DirFS(*frontend)
	}
	server, err := remote.Listen(*addr, remote.NewHandler(app.New(app.Options{}), opts))
	if err != nil {
		log.Fatal(err)
	}
	defer server.Close()
	log.Printf("BRUV Server listening on %s", server.URL())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}
