package tailnet

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const running = `{"BackendState":"Running","Self":{"DNSName":"laptop.tail1.ts.net."}}`

// fake answers tailscale's commands from canned output, and records what it ran.
type fake struct {
	status, serving string
	serveErr        string
	ran             []string
}

func (f *fake) run(_ context.Context, args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	f.ran = append(f.ran, line)
	switch {
	case line == "status --json":
		return []byte(f.status), nil
	case line == "serve status --json":
		return []byte(f.serving), nil
	case strings.HasPrefix(line, "serve --bg"):
		if f.serveErr != "" {
			return []byte(f.serveErr), errors.New("exit status 1")
		}
		return nil, nil
	}
	return nil, errors.New("unexpected " + line)
}

func TestNoTailscaleIsNotAnError(t *testing.T) {
	tn := With(func(context.Context, ...string) ([]byte, error) { return nil, ErrNotInstalled })
	got, err := tn.Inspect(context.Background(), 9870)
	if err != nil || got != (TailscaleStatus{}) {
		t.Fatalf("Inspect = %+v, %v", got, err)
	}
	if _, err := tn.Serve(context.Background(), 9870); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("Serve = %v", err)
	}
}

func TestInspectFindsTheAddressAlreadyServingThePort(t *testing.T) {
	f := &fake{status: running, serving: `{"TCP":{"443":{"HTTPS":true}},"Web":{"laptop.tail1.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:9870"}}}}}`}
	got, err := With(f.run).Inspect(context.Background(), 9870)
	if err != nil || got != (TailscaleStatus{Installed: true, Running: true, URL: "https://laptop.tail1.ts.net"}) {
		t.Fatalf("Inspect = %+v, %v", got, err)
	}
	other, _ := With(f.run).Inspect(context.Background(), 9871)
	if other.URL != "" {
		t.Fatalf("another port's address = %q", other.URL)
	}
}

func TestASignedOutTailscaleIsInstalledButNotRunning(t *testing.T) {
	tn := With(func(_ context.Context, args ...string) ([]byte, error) {
		return []byte(`{"BackendState":"NeedsLogin","Self":{}}`), errors.New("exit status 1")
	})
	got, err := tn.Inspect(context.Background(), 9870)
	if err != nil || got != (TailscaleStatus{Installed: true}) {
		t.Fatalf("Inspect = %+v, %v", got, err)
	}
	if _, err := tn.Serve(context.Background(), 9870); err == nil || !strings.Contains(err.Error(), "isn't connected") {
		t.Fatalf("Serve = %v", err)
	}
}

func TestServeTakes443WhenFreeAndTheNextPortWhenNot(t *testing.T) {
	f := &fake{status: running, serving: `{}`}
	url, err := With(f.run).Serve(context.Background(), 9870)
	if err != nil || url != "https://laptop.tail1.ts.net" || f.ran[len(f.ran)-1] != "serve --bg --https=443 http://127.0.0.1:9870" {
		t.Fatalf("Serve = %q, %v after %v", url, err, f.ran)
	}

	busy := &fake{status: running, serving: `{"TCP":{"443":{"HTTPS":true}},"Web":{"laptop.tail1.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:9000"}}}}}`}
	url, err = With(busy.run).Serve(context.Background(), 9870)
	if err != nil || url != "https://laptop.tail1.ts.net:8443" || busy.ran[len(busy.ran)-1] != "serve --bg --https=8443 http://127.0.0.1:9870" {
		t.Fatalf("Serve = %q, %v after %v", url, err, busy.ran)
	}
}

func TestServeKeepsAnAddressThatIsAlreadyThere(t *testing.T) {
	f := &fake{status: running, serving: `{"TCP":{"8443":{"HTTPS":true}},"Web":{"laptop.tail1.ts.net:8443":{"Handlers":{"/":{"Proxy":"localhost:9870"}}}}}`}
	url, err := With(f.run).Serve(context.Background(), 9870)
	if err != nil || url != "https://laptop.tail1.ts.net:8443" {
		t.Fatalf("Serve = %q, %v", url, err)
	}
	for _, line := range f.ran {
		if strings.HasPrefix(line, "serve --bg") {
			t.Fatalf("served again: %v", f.ran)
		}
	}
}

func TestServeSaysWhatTailscaleSaid(t *testing.T) {
	f := &fake{status: running, serving: `{}`, serveErr: "Serve is not enabled on your tailnet.\nTo enable, visit:\n\n         https://login.tailscale.com/f/serve?node=abc\n"}
	_, err := With(f.run).Serve(context.Background(), 9870)
	if err == nil || !strings.Contains(err.Error(), "https://login.tailscale.com/f/serve?node=abc") {
		t.Fatalf("Serve = %v", err)
	}
}
