package app

import (
	"net"
	"os"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/devices"
)

// Where a new device is sent: the "Address devices use" setting
// (settings.Preferences.DeviceAddress), and the addresses BRUV can see
// for this machine, for someone choosing that setting. Nothing here knows
// any particular network product: a VPN's or a proxy's address is one an
// operator types, or one of the machine's interfaces like any other.

// What a DeviceAddress's Kind may be.
const (
	// AddressSaved is the "Address devices use" setting.
	AddressSaved = "saved"
	// AddressHost is the machine's name with the server's port.
	AddressHost = "host"
	// AddressNetwork is one of the machine's network addresses with the
	// server's port.
	AddressNetwork = "network"
)

// DeviceAddress is an address other devices may be able to reach this
// server at.
type DeviceAddress struct {
	// URL is what a device would open ("http://192.168.1.20:9870").
	URL string `json:"url"`
	// Kind is where it came from: AddressSaved, AddressHost or
	// AddressNetwork.
	Kind string `json:"kind"`
	// Interface is the network an AddressNetwork address is on, as the
	// system names it ("Ethernet", "Wi-Fi").
	Interface string `json:"interface,omitempty"`
}

// SetListenAddress tells the service where its HTTP server listens
// (host:port, as the listener has it), so it can say which addresses
// devices might reach it at. A host that has no server never sets it.
func (s *Service) SetListenAddress(addr string) {
	s.listen.Store(&addr)
}

// ListDeviceAddresses lists the addresses a new device might open to
// reach this server, for choosing the "Address devices use" setting: the
// setting first, when there is one, then the machine's name and its
// network addresses with the port the server listens on. A server that
// listens on loopback only can't be reached by another device directly,
// so it lists none of its own; one behind a proxy is reached at the
// proxy's address, which only the operator knows.
func (a *ServerAPI) ListDeviceAddresses() ([]DeviceAddress, error) {
	prefs, err := a.svc.settings.Preferences()
	if err != nil {
		return nil, err
	}
	listen := ""
	if addr := a.svc.listen.Load(); addr != nil {
		listen = *addr
	}
	host, _ := os.Hostname()
	return deviceAddresses(prefs.DeviceAddress, listen, host, machineInterfaces()), nil
}

// netInterface is one of the machine's networks and its addresses.
type netInterface struct {
	name string
	ips  []net.IP
}

// machineInterfaces is this machine's networks that are up, loopback
// left out.
func machineInterfaces() []netInterface {
	list, err := net.Interfaces()
	if err != nil {
		return nil
	}
	out := []netInterface{}
	for _, iface := range list {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		found := netInterface{name: iface.Name}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				found.ips = append(found.ips, ipnet.IP)
			}
		}
		out = append(out, found)
	}
	return out
}

// deviceAddresses is the list ListDeviceAddresses gives: saved first,
// then the host's name, then its IPv4 addresses, then (when the server
// listens on IPv6 too) its IPv6 ones; each once.
func deviceAddresses(saved, listen, hostname string, ifaces []netInterface) []DeviceAddress {
	out := []DeviceAddress{}
	seen := map[string]bool{}
	add := func(a DeviceAddress) {
		if !seen[a.URL] {
			seen[a.URL] = true
			out = append(out, a)
		}
	}
	if saved != "" {
		add(DeviceAddress{URL: saved, Kind: AddressSaved})
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return out
	}
	at := func(host string) string { return "http://" + net.JoinHostPort(host, port) }
	bound := net.ParseIP(host)
	switch {
	case host != "" && bound == nil:
		// Listening on a name: that name, unless it is this machine's own.
		if !strings.EqualFold(host, "localhost") {
			add(DeviceAddress{URL: at(host), Kind: AddressHost})
		}
		return out
	case bound != nil && bound.IsLoopback():
		return out
	case bound != nil && !bound.IsUnspecified():
		// Listening on one address only: that is the one that answers.
		add(DeviceAddress{URL: at(bound.String()), Kind: AddressNetwork, Interface: interfaceOf(bound, ifaces)})
		return out
	}
	if name := strings.ToLower(strings.TrimSpace(hostname)); name != "" {
		add(DeviceAddress{URL: at(name), Kind: AddressHost})
	}
	// 0.0.0.0 is IPv4's every address; "" and :: take IPv6 as well.
	withIPv6 := bound == nil || bound.To4() == nil
	for _, v4 := range []bool{true, false} {
		if !v4 && !withIPv6 {
			break
		}
		for _, iface := range ifaces {
			for _, ip := range iface.ips {
				if (ip.To4() != nil) == v4 && reachable(ip) {
					add(DeviceAddress{URL: at(ip.String()), Kind: AddressNetwork, Interface: iface.name})
				}
			}
		}
	}
	return out
}

// reachable says whether another device could call an address: not
// loopback, not link-local (which needs a zone to be dialled), not
// multicast.
func reachable(ip net.IP) bool {
	return !ip.IsLoopback() && !ip.IsUnspecified() && !ip.IsLinkLocalUnicast() && !ip.IsMulticast() && !ip.IsInterfaceLocalMulticast()
}

func interfaceOf(ip net.IP, ifaces []netInterface) string {
	for _, iface := range ifaces {
		for _, have := range iface.ips {
			if have.Equal(ip) {
				return iface.name
			}
		}
	}
	return ""
}

// pairingAddress is the address a pairing code's link is built on: the
// one the device showing the code gave, else the "Address devices use"
// setting.
func (a *ServerAPI) pairingAddress(given string) (string, error) {
	if strings.TrimSpace(given) != "" {
		return given, nil
	}
	prefs, err := a.svc.settings.Preferences()
	if err != nil {
		return "", err
	}
	return prefs.DeviceAddress, nil
}

// cleanDeviceAddress tidies the "Address devices use" setting, or
// refuses it. Empty is allowed: it forgets the address.
func cleanDeviceAddress(address *string) error {
	if address == nil {
		return nil
	}
	clean, err := devices.CleanAddress(*address)
	if err != nil {
		return err
	}
	*address = clean
	return nil
}
