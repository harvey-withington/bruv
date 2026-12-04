package capture

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// A capture fetches addresses that come from outside: the one the user
// shared, wherever it redirects, and the media links in a platform's
// answer. None of those may make the server fetch from itself or from
// the network it sits on (a router's admin page, another service on
// loopback, a machine on the tailnet). So the client refuses anything
// but http and https, and refuses to connect to an address that isn't
// on the public internet. The address is checked as the connection is
// made, after the name has been looked up, so a name that resolves to a
// private address is caught too, and so is every hop of a redirect.

const (
	maxRedirects   = 5
	connectTimeout = 10 * time.Second
)

var errNotPublic = errors.New("capture only fetches from the public internet")

// guardedHTTPClient is the client captures use outside tests.
func guardedHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: connectTimeout, Control: refuseNonPublic}
	return &http.Client{
		Transport: &http.Transport{
			// No proxy: the check is of the address connected to, and
			// behind a proxy that would be the proxy's.
			Proxy:                  nil,
			DialContext:            dialer.DialContext,
			TLSHandshakeTimeout:    connectTimeout,
			ResponseHeaderTimeout:  lookupTimeout,
			MaxResponseHeaderBytes: 64 << 10,
			MaxIdleConns:           8,
			IdleConnTimeout:        30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			return checkURL(req.URL)
		},
	}
}

// checkURL refuses an address that isn't plain http or https.
func checkURL(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("capture fetches http and https addresses, not %q", u.Scheme)
	}
	if u.Hostname() == "" {
		return errors.New("the address names no host")
	}
	return nil
}

// refuseNonPublic is the dialer's last word before it connects: address
// is the IP and port it is about to use.
func refuseNonPublic(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	if !isPublic(ip) {
		return fmt.Errorf("%w (not %s)", errNotPublic, ip)
	}
	return nil
}

// notPublic are the ranges the standard checks don't name: carrier-grade
// NAT (where a tailnet's addresses live), the protocol and benchmarking
// blocks, what is reserved, and the IPv6 ranges that wrap an IPv4
// address (an address inside one would dodge the IPv4 checks).
var notPublic = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

// isPublic reports whether an address is one on the public internet.
func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	for _, prefix := range notPublic {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
