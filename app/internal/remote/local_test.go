package remote

import (
	"net"
	"net/http"
	"strconv"
	"testing"
)

func TestLocalAddrsTryThePinnedPortThenTheKnownOnesThenAnyPort(t *testing.T) {
	got := LocalAddrs(0)
	if len(got) != 11 || got[0] != "127.0.0.1:9870" || got[9] != "127.0.0.1:9879" || got[10] != "127.0.0.1:0" {
		t.Fatalf("LocalAddrs(0) = %v", got)
	}
	pinned := LocalAddrs(4321)
	if len(pinned) != 12 || pinned[0] != "127.0.0.1:4321" || pinned[1] != "127.0.0.1:9870" {
		t.Fatalf("LocalAddrs(4321) = %v", pinned)
	}
	// A pinned port that is one of the known ones is tried once, first.
	inRange := LocalAddrs(9875)
	if len(inRange) != 11 || inRange[0] != "127.0.0.1:9875" || inRange[1] != "127.0.0.1:9870" {
		t.Fatalf("LocalAddrs(9875) = %v", inRange)
	}
}

func TestListenLocalPassesOverAPortThatIsTaken(t *testing.T) {
	// Hold a port of our own, pin the server to it, and see it go elsewhere.
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	taken := held.Addr().(*net.TCPAddr).Port

	server, err := ListenLocal(taken, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if server.URL() == "http://127.0.0.1:"+strconv.Itoa(taken) {
		t.Fatalf("served on the port another listener holds: %s", server.URL())
	}
}
