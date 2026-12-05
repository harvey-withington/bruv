package remote

import (
	"net"
	"net/http"
	"strconv"
)

// The ports a server on the user's own machine is looked for on. The
// desktop app takes the first that is free, so that a program on the same
// machine (the clipper extension) can find it by trying each of them,
// rather than a port that changes with every start.
const (
	LocalPortFirst = 9870
	LocalPortLast  = 9879
)

// LocalAddrs are the loopback addresses the desktop app tries, in order:
// the port the user pinned (0 for none), then the ports it is looked for
// on, then whatever port is free.
func LocalAddrs(pinned int) []string {
	var addrs []string
	add := func(port int) { addrs = append(addrs, net.JoinHostPort("127.0.0.1", strconv.Itoa(port))) }
	if pinned > 0 {
		add(pinned)
	}
	for port := LocalPortFirst; port <= LocalPortLast; port++ {
		if port != pinned {
			add(port)
		}
	}
	add(0)
	return addrs
}

// ListenLocal serves handler on the first of LocalAddrs(pinned) that is
// free. A port another program holds is passed over, never waited for.
func ListenLocal(pinned int, handler http.Handler) (*Server, error) {
	var server *Server
	var err error
	for _, addr := range LocalAddrs(pinned) {
		if server, err = Listen(addr, handler); err == nil {
			return server, nil
		}
	}
	return nil, err
}
