package app

import (
	"net"
	"reflect"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// A machine with a LAN, a VPN and the addresses no other device can use.
var machine = []netInterface{
	{name: "Ethernet", ips: []net.IP{net.ParseIP("192.168.1.20"), net.ParseIP("fe80::1"), net.ParseIP("2001:db8::20")}},
	{name: "VPN", ips: []net.IP{net.ParseIP("100.64.0.7")}},
	{name: "Odd", ips: []net.IP{net.ParseIP("169.254.3.4"), net.ParseIP("127.0.0.2")}},
}

func urls(list []DeviceAddress) []string {
	out := []string{}
	for _, a := range list {
		out = append(out, a.URL)
	}
	return out
}

func TestDeviceAddressesOfAServerOnEveryAddress(t *testing.T) {
	got := deviceAddresses("", "0.0.0.0:9871", "RIPPED", machine)
	want := []DeviceAddress{
		{URL: "http://ripped:9871", Kind: AddressHost},
		{URL: "http://192.168.1.20:9871", Kind: AddressNetwork, Interface: "Ethernet"},
		{URL: "http://100.64.0.7:9871", Kind: AddressNetwork, Interface: "VPN"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	// Listening on IPv6 too, its addresses come after IPv4's.
	got = deviceAddresses("", "[::]:9870", "RIPPED", machine)
	if want := []string{"http://ripped:9870", "http://192.168.1.20:9870", "http://100.64.0.7:9870", "http://[2001:db8::20]:9870"}; !reflect.DeepEqual(urls(got), want) {
		t.Errorf("got %v, want %v", urls(got), want)
	}
}

func TestDeviceAddressesPutTheSettingFirstAndOnce(t *testing.T) {
	got := deviceAddresses("http://192.168.1.20:9871", "0.0.0.0:9871", "", machine)
	if want := []string{"http://192.168.1.20:9871", "http://100.64.0.7:9871"}; !reflect.DeepEqual(urls(got), want) {
		t.Errorf("got %v, want %v", urls(got), want)
	}
	if got[0].Kind != AddressSaved {
		t.Errorf("first = %+v", got[0])
	}
}

func TestDeviceAddressesOfAServerOnOneAddress(t *testing.T) {
	// Loopback only: no other device reaches it except through something
	// in front, whose address only the operator knows.
	if got := deviceAddresses("", "127.0.0.1:9870", "RIPPED", machine); len(got) != 0 {
		t.Errorf("loopback = %v", got)
	}
	if got := deviceAddresses("https://bruv.example", "127.0.0.1:9870", "RIPPED", machine); !reflect.DeepEqual(urls(got), []string{"https://bruv.example"}) {
		t.Errorf("loopback with a setting = %v", got)
	}
	got := deviceAddresses("", "192.168.1.20:9870", "RIPPED", machine)
	if want := []DeviceAddress{{URL: "http://192.168.1.20:9870", Kind: AddressNetwork, Interface: "Ethernet"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("one address = %+v", got)
	}
	if got := deviceAddresses("", "", "RIPPED", machine); len(got) != 0 {
		t.Errorf("not listening = %v", got)
	}
}

func TestListDeviceAddressesUsesWhereTheServerListens(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	got, err := api.ListDeviceAddresses()
	if err != nil || len(got) != 0 {
		t.Fatalf("before listening = %v, %v", got, err)
	}
	svc.SetListenAddress("0.0.0.0:9897")
	got, err = api.ListDeviceAddresses()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range got {
		if !strings.HasSuffix(a.URL, ":9897") {
			t.Errorf("%+v isn't on the server's port", a)
		}
	}
}

func TestTheAddressDevicesUseIsCheckedAndUsedForPairing(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	for _, bad := range []string{"ripped:9871", "ftp://ripped", "http://", "https://ripped/?x=1"} {
		_, err := api.UpdatePreferences(settings.PreferencesEdit{DeviceAddress: ptr(bad)})
		wantCode(t, err, core.ErrInvalid)
	}
	prefs, err := api.UpdatePreferences(settings.PreferencesEdit{DeviceAddress: ptr(" https://ripped.example:8443/ ")})
	if err != nil || prefs.DeviceAddress != "https://ripped.example:8443" {
		t.Fatalf("saved %q, %v", prefs.DeviceAddress, err)
	}

	pairing, err := api.CreatePairing(PairingDraft{})
	if err != nil || pairing.URL != "https://ripped.example:8443/#/pair/"+pairing.Code || pairing.QR == "" {
		t.Fatalf("with the setting = %+v, %v", pairing, err)
	}
	// The device showing the code knows best where it reached the server.
	pairing, err = api.CreatePairing(PairingDraft{Address: "http://192.168.1.20:9871"})
	if err != nil || !strings.HasPrefix(pairing.URL, "http://192.168.1.20:9871/#/pair/") {
		t.Fatalf("with an address = %+v, %v", pairing, err)
	}

	if prefs, err = api.UpdatePreferences(settings.PreferencesEdit{DeviceAddress: ptr("")}); err != nil || prefs.DeviceAddress != "" {
		t.Fatalf("forgetting = %q, %v", prefs.DeviceAddress, err)
	}
	if pairing, err = api.CreatePairing(PairingDraft{}); err != nil || pairing.URL != "" || pairing.QR != "" {
		t.Fatalf("with neither = %+v, %v", pairing, err)
	}
}
