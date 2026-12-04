package app

import (
	"context"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/devices"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

func TestDevicesAreListedRenamedAndUnpaired(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	laptop, _, err := svc.Devices().Add("Laptop")
	if err != nil {
		t.Fatal(err)
	}
	phone, phoneToken, err := svc.Devices().Add("Phone")
	if err != nil {
		t.Fatal(err)
	}
	asLaptop := devices.WithCaller(context.Background(), laptop)

	list := api.ListDevices(asLaptop)
	if len(list) != 2 {
		t.Fatalf("devices = %+v", list)
	}
	for _, d := range list {
		if d.Current != (d.ID == laptop.ID) {
			t.Errorf("current is wrong on %+v", d)
		}
	}
	// A caller no transport named (the desktop shell, a test) marks none.
	for _, d := range api.ListDevices(context.Background()) {
		if d.Current {
			t.Errorf("no caller, yet %+v is current", d)
		}
	}

	renamed, err := api.UpdateDevice(asLaptop, phone.ID, DeviceEdit{Name: ptr("Pixel")})
	if err != nil || renamed.Name != "Pixel" || renamed.Current {
		t.Fatalf("rename = %+v, %v", renamed, err)
	}
	mine, err := api.UpdateDevice(asLaptop, laptop.ID, DeviceEdit{})
	if err != nil || mine.Name != "Laptop" || !mine.Current {
		t.Fatalf("an empty edit should change nothing: %+v, %v", mine, err)
	}
	_, err = api.UpdateDevice(asLaptop, phone.ID, DeviceEdit{Name: ptr("  ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = api.UpdateDevice(asLaptop, "nope", DeviceEdit{})
	wantCode(t, err, core.ErrNotFound)

	if err := api.DeleteDevice(phone.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := svc.Devices().Authenticate(phoneToken); ok {
		t.Fatal("an unpaired device's token still works")
	}
	wantCode(t, api.DeleteDevice(phone.ID), core.ErrNotFound)
}

func TestPairingThroughTheAPI(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	sub := svc.ServerEvents().Subscribe(events.Cursor{})
	defer sub.Close()

	pairing, err := api.CreatePairing(PairingDraft{Address: "https://bruv.example"})
	if err != nil || pairing.Code == "" || pairing.URL == "" || pairing.QR == "" {
		t.Fatalf("pairing = %+v, %v", pairing, err)
	}
	_, err = api.CreatePairing(PairingDraft{Address: "not an address"})
	wantCode(t, err, core.ErrInvalid)

	// That failed attempt opened nothing, and the first code still works.
	id, claim, err := svc.Pairer().Request("203.0.113.9", pairing.Code, "Pixel", false)
	if err != nil {
		t.Fatal(err)
	}
	if ev := <-sub.Events; ev.Topic != devices.TopicPairingChanged {
		t.Fatalf("event = %+v", ev)
	}
	waiting := api.ListPairingRequests()
	if len(waiting) != 1 || waiting[0].ID != id || waiting[0].Name != "Pixel" {
		t.Fatalf("waiting = %+v", waiting)
	}

	device, err := api.ApplyPairingRequest(id)
	if err != nil || device.Name != "Pixel" {
		t.Fatalf("allow = %+v, %v", device, err)
	}
	if ev := <-sub.Events; ev.Topic != devices.TopicDevicesChanged {
		t.Fatalf("event = %+v", ev)
	}
	if ev := <-sub.Events; ev.Topic != devices.TopicPairingChanged {
		t.Fatalf("event = %+v", ev)
	}
	if got, token, err := svc.Pairer().Claim(context.Background(), id, claim); err != nil || got.ID != device.ID || token == "" {
		t.Fatalf("claim = %+v, %v", got, err)
	}
	// Answered and collected: it can't be answered again.
	_, err = api.ApplyPairingRequest(id)
	wantCode(t, err, core.ErrConflict)
	wantCode(t, api.DeletePairingRequest("nope"), core.ErrNotFound)

	// A code that is closed stops working.
	closed, err := api.CreatePairing(PairingDraft{})
	if err != nil || closed.URL != "" {
		t.Fatalf("pairing with no address = %+v, %v", closed, err)
	}
	if err := api.DeletePairing(); err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.Pairer().Request("203.0.113.9", closed.Code, "Late", false)
	wantCode(t, err, core.ErrUnauthorized)
}

func TestDenyingAPairingRequest(t *testing.T) {
	svc, _ := newService(t)
	api := svc.Server()
	pairing, _ := api.CreatePairing(PairingDraft{})
	id, _, err := svc.Pairer().Request("a", pairing.Code, "Stranger", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := api.DeletePairingRequest(id); err != nil {
		t.Fatal(err)
	}
	if len(api.ListPairingRequests()) != 0 || len(api.ListDevices(context.Background())) != 0 {
		t.Fatal("a denied request left something behind")
	}
}
