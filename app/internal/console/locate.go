// Package console is how a program on the server's own computer (the
// `bruv pair` command, the tray) talks to the BRUV Server running there,
// as a paired device of its own: the machine's console.
//
// Being on that computer is the trust. The first time, the console pairs
// itself over loopback (/auth/local-pair, which takes no code and no
// token from this machine only) and keeps the device token in the calling
// user's own client data (clientdata/console.json), never in the
// server's data folder, which a service's account owns. Later runs use
// the token; if it has been revoked, the console pairs again.
//
//	url, err := console.Locate(flagURL, daemon.InstalledAddr)
//	data, err := datadir.Default()
//	client, err := console.Connect(ctx, data, url)
//	pairing, err := client.CreatePairing(ctx, "")
package console

import (
	"net"
	"net/url"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/connections"
	"github.com/harvey-withington/bruv/app/internal/core"
)

// DefaultURL is where the server is looked for when nothing says
// otherwise: the port an installed service listens on unless it was
// given another.
const DefaultURL = "http://127.0.0.1:9870"

// Locate is the address of the server to talk to: override, when given
// (--url); else the address the installed service listens on, as
// installedAddr reads it ("" when there is none; nil skips it); else
// DefaultURL. A server listening on every address (0.0.0.0:9871) is
// called on loopback, which local pairing needs.
func Locate(override string, installedAddr func() (string, error)) (string, error) {
	if strings.TrimSpace(override) != "" {
		return connections.CleanURL(override)
	}
	if installedAddr != nil {
		addr, err := installedAddr()
		if err != nil {
			return "", core.Errorf(core.ErrUnavailable, "couldn't read where the installed BRUV Server listens: %v", err)
		}
		if addr != "" {
			return URLForAddr(addr)
		}
	}
	return DefaultURL, nil
}

// URLForAddr is the URL a program on this machine calls a server
// listening on addr (host:port) at.
func URLForAddr(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", core.Errorf(core.ErrInvalid, "%q isn't host:port", addr)
	}
	// Every address, IPv6's included, answers on IPv4 loopback too.
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return (&url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}).String(), nil
}
