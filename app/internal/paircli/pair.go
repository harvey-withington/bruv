package paircli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/console"
	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// chooseAddress is the address to build the link on: --address (saved
// first with --save); "" when the server's setting will do; else the one
// the person here picks or types, which they may save. With nobody to
// ask, it is "" and the code has no link.
func (c *Command) chooseAddress(ctx context.Context, client *console.Client, o options) (string, error) {
	if o.address != "" {
		address, err := devices.CleanAddress(o.address)
		if err != nil || !o.save {
			return address, err
		}
		return "", c.saveAddress(ctx, client, address)
	}
	prefs, err := client.GetPreferences(ctx)
	if err != nil || prefs.DeviceAddress != "" {
		return "", err
	}
	if !c.Interactive {
		fmt.Fprintln(c.Out, `The "Address devices use" setting isn't set, so the code comes without a link or QR code. Give --address (and --save to keep it).`)
		return "", nil
	}
	found, err := client.ListDeviceAddresses(ctx)
	if err != nil {
		return "", err
	}
	address, err := c.pick(ctx, found)
	if err != nil || address == "" {
		return address, err
	}
	answer, _, err := c.ask(ctx, fmt.Sprintf("Save %s as the address devices use, so this isn't asked again? [Y/n] ", address))
	if err != nil {
		return "", err
	}
	if answer != "" && !yes(answer) {
		return address, nil
	}
	return "", c.saveAddress(ctx, client, address)
}

func (c *Command) saveAddress(ctx context.Context, client *console.Client, address string) error {
	if _, err := client.UpdatePreferences(ctx, settings.PreferencesEdit{DeviceAddress: &address}); err != nil {
		return err
	}
	fmt.Fprintf(c.Out, "Saved: new devices open %s. Change it in BRUV's settings.\n", address)
	return nil
}

// pick asks which address the new device will open: one of those found,
// by number, or another typed in full. "" (nothing typed, and nothing
// found to default to) is no link.
func (c *Command) pick(ctx context.Context, found []app.DeviceAddress) (string, error) {
	if len(found) == 0 {
		fmt.Fprintln(c.Out, "BRUV can't see an address another device could use: this server listens on this computer only.")
	} else {
		fmt.Fprintln(c.Out, "Which address will the new device open? These are the ones BRUV can see:")
		table := tabwriter.NewWriter(c.Out, 0, 0, 2, ' ', 0)
		for i, a := range found {
			fmt.Fprintf(table, "  %d\t%s\t%s\n", i+1, a.URL, describe(a))
		}
		_ = table.Flush()
	}
	for {
		question := "Type the address the new device opens (an HTTPS one in front of BRUV, say), or press Enter for none: "
		if len(found) > 0 {
			question = "Type a number, or another address (an HTTPS one in front of BRUV, say). Enter for 1: "
		}
		answer, ok, err := c.ask(ctx, question)
		if err != nil {
			return "", err
		}
		if answer == "" || !ok {
			if len(found) > 0 && ok {
				return found[0].URL, nil
			}
			return "", nil
		}
		if n, err := strconv.Atoi(answer); err == nil {
			if n >= 1 && n <= len(found) {
				return found[n-1].URL, nil
			}
			fmt.Fprintf(c.Out, "There is no %d.\n", n)
			continue
		}
		if !strings.Contains(answer, "://") {
			answer = "http://" + answer
		}
		address, err := devices.CleanAddress(answer)
		if err != nil {
			fmt.Fprintln(c.Out, err)
			continue
		}
		return address, nil
	}
}

func describe(a app.DeviceAddress) string {
	switch a.Kind {
	case app.AddressSaved:
		return "(saved)"
	case app.AddressHost:
		return "(this computer's name)"
	}
	if a.Interface != "" {
		return "(" + a.Interface + ")"
	}
	return ""
}

// pair opens the code, shows it, and answers the device that uses it.
func (c *Command) pair(ctx context.Context, client *console.Client, address string) int {
	watching, stopWatching := context.WithCancel(ctx)
	defer stopWatching()
	changes := client.Watch(watching, devices.TopicPairingChanged)
	// Listening before the code is out, so no request is missed; a feed
	// that won't connect is tried again meanwhile.
	select {
	case <-changes:
	case <-time.After(10 * time.Second):
	}

	pairing, err := client.CreatePairing(ctx, address)
	if err != nil {
		return c.fail(err)
	}
	c.show(pairing)

	expired := time.NewTimer(time.Until(pairing.ExpiresAt))
	defer expired.Stop()
	for {
		select {
		case <-ctx.Done():
			c.cancel(client, "")
			return c.fail(ctx.Err())
		case <-expired.C:
			fmt.Fprintln(c.Err, "The code ran out before a device used it. Run bruv pair again for a new one.")
			return 1
		case _, open := <-changes:
			if !open {
				changes = nil // ctx is done: the next turn says so
				continue
			}
		}
		waiting, err := client.ListPairingRequests(ctx)
		if err != nil {
			return c.fail(err)
		}
		if len(waiting) == 0 {
			continue
		}
		// The code works once: this is the device that used it.
		return c.answer(ctx, client, waiting[0])
	}
}

// show prints the code, its link and the link as a QR code.
func (c *Command) show(pairing devices.Pairing) {
	fmt.Fprintln(c.Out)
	if pairing.URL != "" {
		if qr, err := qrcode.New(pairing.URL, qrcode.Low); err == nil {
			// Light on dark, as a terminal usually is; the code's own
			// quiet border keeps it apart from the text around it.
			fmt.Fprint(c.Out, qr.ToSmallString(false))
		}
		fmt.Fprintf(c.Out, "Scan this on the new device, or open:\n  %s\n\n", pairing.URL)
	}
	fmt.Fprintf(c.Out, "Or open BRUV on the new device, choose to pair with a code, and type:\n  %s\n\n", pairing.Code)
	fmt.Fprintf(c.Out, "The code works once, until %s. Waiting for the device... (Ctrl+C cancels)\n", pairing.ExpiresAt.Local().Format("15:04"))
}

// answer asks whether to allow the device that used the code.
func (c *Command) answer(ctx context.Context, client *console.Client, request devices.PairingRequest) int {
	from := request.Address
	if request.Local {
		from = "this computer"
	}
	reply, _, err := c.ask(ctx, fmt.Sprintf("\nAllow %s (from %s)? [y/N] ", request.Label(), from))
	if err != nil {
		c.cancel(client, request.ID)
		return c.fail(err)
	}
	// Ctrl+C may have ended the wait for the answer: the calls that
	// follow still have to be made.
	done := context.WithoutCancel(ctx)
	if !yes(reply) {
		if err := client.DeletePairingRequest(done, request.ID); err != nil {
			return c.fail(err)
		}
		fmt.Fprintf(c.Out, "%s was turned away.\n", request.Name)
		return 1
	}
	device, err := client.ApplyPairingRequest(done, request.ID)
	if err != nil {
		return c.fail(err)
	}
	fmt.Fprintf(c.Out, "%s is paired.\n", device.Name)
	return 0
}

// cancel closes the code, and turns away a device that was being asked
// about, after Ctrl+C.
func (c *Command) cancel(client *console.Client, request string) {
	done, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	_ = client.DeletePairing(done)
	if request != "" {
		_ = client.DeletePairingRequest(done, request)
	}
}
