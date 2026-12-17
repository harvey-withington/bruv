package app

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// withUncli is a service given a real UNCLI in a scratch folder, listening
// on every address.
func withUncli(t *testing.T) *Service {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("UNCLI runs on Windows only")
	}
	svc, data := newService(t)
	engine := uncliengine.Start(uncliengine.Options{DataDir: filepath.Join(data.Root(), "uncli")})
	t.Cleanup(engine.Close)
	if !engine.Status().Ready {
		t.Fatalf("UNCLI didn't start: %+v", engine.Status())
	}
	if err := svc.UseUncli(engine); err != nil {
		t.Fatal(err)
	}
	svc.SetListenAddress("0.0.0.0:9870")
	return svc
}

func shareUncli(t *testing.T, svc *Service) {
	t.Helper()
	if _, err := svc.Server().UpdateLLMConfig(llm.LLMConfigEdit{ChatEngine: ptr(llm.EngineUncli)}); err != nil {
		t.Fatal(err)
	}
}

func TestAServerWithNoUncliOffersNone(t *testing.T) {
	svc, _ := newService(t)
	got, err := svc.Server().GetUncli()
	if err != nil || got.Offered || got.Ready || got.Reason != uncliengine.ReasonFailed {
		t.Errorf("GetUncli = %+v, %v; want not offered, not running", got, err)
	}
	if svc.UncliShared() || svc.UncliOwns("s1") || svc.UncliServers("s1") != nil {
		t.Error("a service with no UNCLI shares none and owns no session")
	}
	_, err = svc.Server().GetUncliChat("bruv/r1/card/c1")
	wantCode(t, err, core.ErrUnavailable)

	// Chosen in the settings, it is offered, and says why it can't run.
	shareUncli(t, svc)
	if got, _ := svc.Server().GetUncli(); !got.Offered || got.Ready || got.Detail == "" {
		t.Errorf("chosen with no UNCLI: %+v, want offered, not running, with why", got)
	}
	if svc.UncliShared() {
		t.Error("an UNCLI that doesn't run isn't shared")
	}
}

func TestTheSettingsShareTheServersUncli(t *testing.T) {
	svc := withUncli(t)
	if got, _ := svc.Server().GetUncli(); got.Offered || !got.Ready {
		t.Errorf("before the setting: %+v, want running but not offered", got)
	}
	wantCode(t, svc.Server().UpdateUncliChat("bruv/r1/card/c1", "s1"), core.ErrUnavailable)

	shareUncli(t, svc)
	if got, _ := svc.Server().GetUncli(); !got.Offered {
		t.Errorf("after the setting: %+v, want offered", got)
	}
	if !svc.UncliShared() {
		t.Error("UncliShared after the setting: false")
	}
}

func TestAChatOnTheServersUncliIsRecordedAndHasItsBoardTools(t *testing.T) {
	svc := withUncli(t)
	shareUncli(t, svc)
	wantCode(t, svc.Server().UpdateUncliChat("bruv/r1/agent/a1", "s1"), core.ErrInvalid)

	if err := svc.Server().UpdateUncliChat("bruv/r1/card/c1", "s1"); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.Server().GetUncliChat("bruv/r1/card/c1"); err != nil || got != "s1" {
		t.Errorf("GetUncliChat = %q, %v; want s1", got, err)
	}
	if !svc.UncliOwns("s1") || svc.UncliOwns("s2") {
		t.Error("the service owns the sessions it recorded, and only those")
	}

	board := svc.UncliServers("s1")[uncliengine.BoardServer]
	if board.URL != "http://127.0.0.1:9870/repos/r1/mcp/chat/card/c1" {
		t.Errorf("board tools at %q, want this server's, over loopback", board.URL)
	}
	token, ok := strings.CutPrefix(board.Headers["Authorization"], "Bearer ")
	if !ok {
		t.Fatalf("no token: %v", board.Headers)
	}
	device, ok := svc.Devices().Authenticate(token)
	if !ok || device.Name != uncliDevice {
		t.Errorf("token's device = %+v, %v; want the CLIs' own", device, ok)
	}
	again := svc.UncliServers("s1")[uncliengine.BoardServer]
	if again.Headers["Authorization"] != board.Headers["Authorization"] {
		t.Error("the CLIs' device should be enrolled once")
	}

	if err := svc.Server().UpdateUncliChat("bruv/r1/card/c1", ""); err != nil {
		t.Fatal(err)
	}
	if svc.UncliOwns("s1") {
		t.Error("a forgotten session is still owned")
	}
}

func TestAChatThatDoesntExistIsRefusedItsTools(t *testing.T) {
	svc := withUncli(t)
	shareUncli(t, svc)
	if err := svc.Server().UpdateUncliChat("bruv/r1/card/c1", "s1"); err != nil {
		t.Fatal(err)
	}
	for _, session := range []string{"s1", "unknown"} {
		d := svc.UncliDecide(uncliengine.ToolCall{Session: session, Server: uncliengine.BoardServer, Tool: "set_card_title"})
		if d.Decision != uncliengine.DecisionDeny || d.Reason == "" {
			t.Errorf("%s: %+v, want refused with a reason", session, d)
		}
	}
}

func TestLoopbackIsTheAddressListenedOn(t *testing.T) {
	svc, _ := newService(t)
	if _, ok := svc.loopback(); ok {
		t.Error("no address yet should give none")
	}
	for addr, want := range map[string]string{
		"0.0.0.0:9870":    "http://127.0.0.1:9870",
		"[::]:9870":       "http://127.0.0.1:9870",
		":9870":           "http://127.0.0.1:9870",
		"127.0.0.1:9870":  "http://127.0.0.1:9870",
		"100.64.0.5:9870": "http://100.64.0.5:9870",
		"[fd7a::1]:9870":  "http://[fd7a::1]:9870",
	} {
		svc.SetListenAddress(addr)
		if got, ok := svc.loopback(); !ok || got != want {
			t.Errorf("%s: %q %v, want %q", addr, got, ok, want)
		}
	}
}
