package remote

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/devices"
)

// The routes a device gets in by, the devices API over HTTP, and what a
// device that is thrown out sees.

type testClock struct{ t time.Time }

func (c *testClock) now() time.Time { return c.t }

// accessServer is a server authenticating with its own paired devices.
func accessServer(t *testing.T, opts Options) (*httptest.Server, *app.Service) {
	t.Helper()
	svc := newService(t)
	srv := httptest.NewServer(NewHandler(svc, opts))
	t.Cleanup(srv.Close)
	return srv, svc
}

func connectionToken(t *testing.T, svc *app.Service) string {
	t.Helper()
	raw, err := os.ReadFile(svc.Devices().BootstrapPath())
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(raw))
}

// send makes a request with the headers given ("Host" sets the host).
func send(t *testing.T, method, url string, headers map[string]string, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range headers {
		if name == "Host" {
			req.Host = value
			continue
		}
		req.Header.Set(name, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func postJSON(t *testing.T, url, body string) (*http.Response, string) {
	t.Helper()
	return send(t, http.MethodPost, url, map[string]string{"Content-Type": "application/json"}, body)
}

func decodePaired(t *testing.T, body string) paired {
	t.Helper()
	var p paired
	if err := json.Unmarshal([]byte(body), &p); err != nil || p.DeviceToken == "" || p.DeviceID == "" {
		t.Fatalf("not a pairing reply: %s (%v)", body, err)
	}
	return p
}

// rpc calls a ServerAPI method as a paired device and decodes its result.
func rpc(t *testing.T, srv *httptest.Server, token, method, params string, result any) *rpcError {
	t.Helper()
	resp, body := send(t, http.MethodPost, srv.URL+"/server/rpc", map[string]string{"Authorization": "Bearer " + token},
		`{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":[`+params+`]}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: status %d: %s", method, resp.StatusCode, body)
	}
	var reply struct {
		Result json.RawMessage `json:"result"`
		Error  *rpcError       `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &reply); err != nil {
		t.Fatalf("%s: %v: %s", method, err, body)
	}
	if reply.Error == nil && result != nil {
		if err := json.Unmarshal(reply.Result, result); err != nil {
			t.Fatalf("%s: %v: %s", method, err, body)
		}
	}
	return reply.Error
}

func TestEnrolWithTheConnectionToken(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	bootstrap := connectionToken(t, svc)

	resp, body := postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"`+bootstrap+`","device_name":"Laptop"}`)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, cache %q: %s", resp.StatusCode, resp.Header.Get("Cache-Control"), body)
	}
	got := decodePaired(t, body)
	if got.DeviceName != "Laptop" {
		t.Errorf("reply = %+v", got)
	}

	// The device's token reaches the API; the connection token never does.
	var list []devices.Device
	if err := rpc(t, srv, got.DeviceToken, "ListDevices", "", &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != got.DeviceID || !list[0].Current {
		t.Fatalf("devices = %+v", list)
	}
	if resp, _ := do(t, http.MethodPost, srv.URL+"/server/rpc", bootstrap, "", buildInfoCall); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("the connection token on the API: status %d", resp.StatusCode)
	}

	// 1.0's clients put the token in the header; that is enough.
	resp, body = send(t, http.MethodPost, srv.URL+"/auth/enrol", map[string]string{"Content-Type": "application/json", "Authorization": "Bearer " + bootstrap}, `{"device_name":"Old client"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("header only: status %d: %s", resp.StatusCode, body)
	}
	// A device with no name still gets one.
	_, body = postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"`+bootstrap+`"}`)
	if decodePaired(t, body).DeviceName != "Unnamed device" {
		t.Errorf("unnamed: %s", body)
	}
}

func TestEnrolRefusesWhatIsNotTheConnectionToken(t *testing.T) {
	clock := &testClock{t: time.Now()}
	srv, svc := accessServer(t, Options{Now: clock.now})
	bootstrap := connectionToken(t, svc)

	resp, body := postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"wrong","device_name":"x"}`)
	if resp.StatusCode != http.StatusUnauthorized || strings.Contains(body, bootstrap) {
		t.Fatalf("wrong token: status %d: %s", resp.StatusCode, body)
	}
	if resp, _ := send(t, http.MethodPost, srv.URL+"/auth/enrol", map[string]string{"Content-Type": "text/plain"}, `{"bootstrap_token":"`+bootstrap+`"}`); resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("not sent as JSON: status %d", resp.StatusCode)
	}
	if resp, _ := postJSON(t, srv.URL+"/auth/enrol", `{`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("broken JSON: status %d", resp.StatusCode)
	}
	if resp, _ := postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"`+bootstrap+`","device_name":"`+strings.Repeat("x", maxPairBody)+`"}`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("an oversized body: status %d", resp.StatusCode)
	}
	if resp, _ := send(t, http.MethodGet, srv.URL+"/auth/enrol?bootstrap_token="+bootstrap, nil, ""); resp.StatusCode == http.StatusOK && len(svc.Devices().List()) > 0 {
		t.Fatal("a GET must not enrol")
	}

	// Guessing is paused, and stays paused even for the right token.
	for i := 1; i < maxBadEnrol; i++ {
		postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"wrong"}`)
	}
	if resp, _ := postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"`+bootstrap+`"}`); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("after %d wrong tokens: status %d", maxBadEnrol, resp.StatusCode)
	}
	clock.t = clock.t.Add(limitWindow)
	if resp, _ := postJSON(t, srv.URL+"/auth/enrol", `{"bootstrap_token":"`+bootstrap+`"}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("a minute later: status %d", resp.StatusCode)
	}
}

func TestATokenIsOnlyEverReadFromTheHeader(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	_, token, err := svc.Devices().Add("phone")
	if err != nil {
		t.Fatal(err)
	}
	for name, headers := range map[string]map[string]string{
		"in the URL":     nil,
		"as a cookie":    {"Cookie": "token=" + token},
		"as Basic":       {"Authorization": "Basic " + token},
		"lower-case":     {"Authorization": "bearer " + token},
		"an empty token": {"Authorization": "Bearer "},
	} {
		resp, body := send(t, http.MethodPost, srv.URL+"/server/rpc?token="+token, headers, buildInfoCall)
		if resp.StatusCode != http.StatusUnauthorized || strings.Contains(body, token) {
			t.Errorf("%s: status %d: %s", name, resp.StatusCode, body)
		}
	}
}

func TestLocalPair(t *testing.T) {
	listed := "http://localhost:5173"
	srv, svc := accessServer(t, Options{
		LocalPair:        true,
		Origins:          []string{listed, "http://localhost:34115", "https://bruv.example"},
		LocalPairOrigins: []string{listed, "http://wails.localhost", "https://bruv.example"},
	})
	own := srv.URL // http://127.0.0.1:port
	url := srv.URL + "/auth/local-pair"
	local := func(headers map[string]string) (*http.Response, string) {
		headers["Content-Type"] = "application/json"
		return send(t, http.MethodPost, url, headers, `{"device_name":"Clipper"}`)
	}

	refused := map[string]map[string]string{
		"no origin (not a browser)":             {},
		"a web page":                            {"Origin": "https://evil.example"},
		"another local page":                    {"Origin": "http://localhost:8080"},
		"https on loopback":                     {"Origin": "https://localhost:5173"},
		"a listed origin off this machine":      {"Origin": "https://bruv.example"},
		"a listed origin that only looks local": {"Origin": "http://wails.localhost"},
		"null origin":                           {"Origin": "null"},
		"through a proxy":                       {"Origin": own, "X-Forwarded-For": "203.0.113.9"},
		"through a proxy (Forwarded)":           {"Origin": own, "Forwarded": "for=203.0.113.9"},
		"a rebound DNS name":                    {"Origin": own, "Host": "evil.example"},
		"a rebound name with our port":          {"Origin": "http://evil.example:80", "Host": "evil.example:80"},
	}
	for name, headers := range refused {
		if resp, body := local(headers); resp.StatusCode != http.StatusForbidden || strings.Contains(body, "device_token") {
			t.Errorf("%s: status %d: %s", name, resp.StatusCode, body)
		}
	}
	if n := len(svc.Devices().List()); n != 0 {
		t.Fatalf("%d devices were paired by refused requests", n)
	}

	allowed := map[string]map[string]string{
		"a Chrome extension":    {"Origin": "chrome-extension://abcdefghijklmnop"},
		"a Firefox extension":   {"Origin": "moz-extension://0b0e7d0c-4f0f"},
		"the server's own page": {"Origin": own},
		"a listed local page":   {"Origin": listed},
	}
	for name, headers := range allowed {
		resp, body := local(headers)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d: %s", name, resp.StatusCode, body)
		}
		got := decodePaired(t, body)
		if _, ok := svc.Devices().Authenticate(got.DeviceToken); !ok || got.DeviceName != "Clipper" {
			t.Errorf("%s: reply %+v doesn't work", name, got)
		}
	}
	resp, body := send(t, http.MethodPost, url, map[string]string{"Origin": own, "Content-Type": "application/json"}, `{}`)
	if resp.StatusCode != http.StatusOK || decodePaired(t, body).DeviceName != "Local device" {
		t.Fatalf("unnamed: status %d: %s", resp.StatusCode, body)
	}

	// Five a minute: a looping script can't fill the list.
	if resp, _ := local(map[string]string{"Origin": own}); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("the sixth in a minute: status %d", resp.StatusCode)
	}
}

func TestLocalPairRefusesAnotherMachine(t *testing.T) {
	svc := newService(t)
	h := NewHandler(svc, Options{LocalPair: true})
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9870/auth/local-pair", strings.NewReader(`{}`))
	req.RemoteAddr = "203.0.113.9:50000"
	req.Header.Set("Origin", "chrome-extension://abc")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(svc.Devices().List()) != 0 {
		t.Fatalf("from another machine: status %d: %s", rec.Code, rec.Body)
	}
}

func TestLocalPairIsOffUnlessAsked(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	resp, _ := send(t, http.MethodPost, srv.URL+"/auth/local-pair", map[string]string{"Origin": srv.URL, "Content-Type": "application/json"}, `{}`)
	if resp.StatusCode == http.StatusOK || len(svc.Devices().List()) != 0 {
		t.Fatalf("status %d with local pairing off", resp.StatusCode)
	}
}

func TestPairingByCodeOverHTTP(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	_, laptop, err := svc.Devices().Add("Laptop")
	if err != nil {
		t.Fatal(err)
	}
	feed := stream(t, srv.URL+"/server/events", laptop, "")
	if m := feed(); m.event != eventReady {
		t.Fatalf("server feed starts with %+v", m)
	}

	// The laptop shows a code.
	var pairing devices.Pairing
	if err := rpc(t, srv, laptop, "CreatePairing", `{"address":"https://bruv.example"}`, &pairing); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(pairing.URL, "/#/pair/"+pairing.Code) || pairing.QR == "" {
		t.Fatalf("pairing = %+v", pairing)
	}

	// The phone sends it, and is told to wait.
	if resp, _ := postJSON(t, srv.URL+"/pair/request", `{"code":"WRONGCODE2","name":"Pixel"}`); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a wrong code: status %d", resp.StatusCode)
	}
	resp, body := postJSON(t, srv.URL+"/pair/request", `{"code":"`+pairing.Code+`","name":"Pixel"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("request: status %d: %s", resp.StatusCode, body)
	}
	var asked struct{ ID, Claim string }
	if err := json.Unmarshal([]byte(body), &asked); err != nil || asked.ID == "" || asked.Claim == "" {
		t.Fatalf("request reply: %s", body)
	}
	if m := feed(); m.event != devices.TopicPairingChanged {
		t.Fatalf("the laptop should hear a device is asking, got %+v", m)
	}

	// The laptop sees who is asking, and allows it.
	var waiting []devices.PairingRequest
	if err := rpc(t, srv, laptop, "ListPairingRequests", "", &waiting); err != nil {
		t.Fatal(err)
	}
	if len(waiting) != 1 || waiting[0].ID != asked.ID || waiting[0].Name != "Pixel" || !waiting[0].Local {
		t.Fatalf("waiting = %+v", waiting)
	}
	var allowed devices.Device
	if err := rpc(t, srv, laptop, "ApplyPairingRequest", `"`+asked.ID+`"`, &allowed); err != nil {
		t.Fatal(err)
	}

	// The phone collects its token.
	claim := `{"id":"` + asked.ID + `","claim":"` + asked.Claim + `"}`
	resp, body = postJSON(t, srv.URL+"/pair/claim", claim)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("claim: status %d: %s", resp.StatusCode, body)
	}
	phone := decodePaired(t, body)
	if phone.DeviceID != allowed.ID || phone.DeviceName != "Pixel" {
		t.Fatalf("claimed %+v, allowed %+v", phone, allowed)
	}
	// Asking again straight away (the reply could have been lost) gets
	// the same answer, not a second device.
	if resp, body := postJSON(t, srv.URL+"/pair/claim", claim); resp.StatusCode != http.StatusOK || decodePaired(t, body).DeviceToken != phone.DeviceToken {
		t.Fatalf("a second claim: status %d", resp.StatusCode)
	}

	var list []devices.Device
	if err := rpc(t, srv, phone.DeviceToken, "ListDevices", "", &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("devices = %+v", list)
	}
	for _, d := range list {
		if d.Current != (d.ID == phone.DeviceID) {
			t.Errorf("current is wrong on %+v", d)
		}
	}
}

func TestPairingByCodeWaitingDeniedAndUnknown(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	pairing, err := svc.Pairer().Start("")
	if err != nil {
		t.Fatal(err)
	}
	if resp, _ := postJSON(t, srv.URL+"/pair/request", `{"code":"`+pairing.Code+`","name":""}`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("no name: status %d", resp.StatusCode)
	}
	_, body := postJSON(t, srv.URL+"/pair/request", `{"code":"`+pairing.Code+`","name":"Pixel"}`)
	var asked struct{ ID, Claim string }
	if err := json.Unmarshal([]byte(body), &asked); err != nil || asked.ID == "" {
		t.Fatalf("request reply: %s", body)
	}
	claim := `{"id":"` + asked.ID + `","claim":"` + asked.Claim + `"}`

	// Still waiting: the claim is cut short here by its own deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/pair/claim", strings.NewReader(claim))
	req.Header.Set("Content-Type", "application/json")
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("an unanswered claim should wait; got status %d", resp.StatusCode)
	}

	if _, err := svc.Server().ListPairingRequests(), svc.Server().DeletePairingRequest(asked.ID); err != nil {
		t.Fatal(err)
	}
	if resp, body := postJSON(t, srv.URL+"/pair/claim", claim); resp.StatusCode != http.StatusForbidden || strings.Contains(body, "device_token") {
		t.Fatalf("denied: status %d: %s", resp.StatusCode, body)
	}
	if resp, _ := postJSON(t, srv.URL+"/pair/claim", `{"id":"nope","claim":"nope"}`); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown: status %d", resp.StatusCode)
	}
	if len(svc.Devices().List()) != 0 {
		t.Fatal("a denied device was paired")
	}
}

func TestAPairingClaimSaysNotYetAfterItsWait(t *testing.T) {
	// The real wait is 25 s; the status is what matters here, so ask the
	// writer directly.
	rec := httptest.NewRecorder()
	writePairError(rec, devices.ErrPending)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("pending = %d, want 202", rec.Code)
	}
	rec = httptest.NewRecorder()
	writePairError(rec, os.ErrPermission)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "permission") {
		t.Fatalf("an internal failure must say nothing of itself: %d %s", rec.Code, rec.Body)
	}
}

func TestDevicesAreManagedOverRPC(t *testing.T) {
	srv, svc := accessServer(t, Options{})
	_, laptop, _ := svc.Devices().Add("Laptop")
	phoneDevice, phone, _ := svc.Devices().Add("Phone")
	feed := stream(t, srv.URL+"/server/events", laptop, "")
	feed() // ready

	var renamed devices.Device
	if err := rpc(t, srv, laptop, "UpdateDevice", `"`+phoneDevice.ID+`",{"name":"Pixel"}`, &renamed); err != nil || renamed.Name != "Pixel" || renamed.Current {
		t.Fatalf("rename = %+v, %+v", renamed, err)
	}
	if m := feed(); m.event != devices.TopicDevicesChanged {
		t.Fatalf("a rename should be heard, got %+v", m)
	}
	if err := rpc(t, srv, laptop, "UpdateDevice", `"nope",{"name":"x"}`, nil); err == nil || err.Data.Code != "not_found" {
		t.Fatalf("renaming a device that isn't there = %+v", err)
	}

	// The phone is listening to the server; revoking it ends that at
	// once and refuses its next call.
	ended := untilClosed(t, srv.URL+"/server/events", phone)
	if err := rpc(t, srv, laptop, "DeleteDevice", `"`+phoneDevice.ID+`"`, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("a revoked device's stream stayed open")
	}
	if resp, _ := do(t, http.MethodGet, srv.URL+"/server/events", phone, "", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a revoked device reconnecting: status %d", resp.StatusCode)
	}
	if resp, _ := do(t, http.MethodPost, srv.URL+"/server/rpc", phone, "", buildInfoCall); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a revoked device calling: status %d", resp.StatusCode)
	}
}

// untilClosed opens a feed, waits until it is live, and returns a channel
// closed when the server ends it.
func untilClosed(t *testing.T, url, token string) <-chan struct{} {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("opening the feed: %v (%v)", err, resp)
	}
	t.Cleanup(func() { resp.Body.Close() })
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() && lines.Text() != "event: "+eventReady {
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		for lines.Scan() {
		}
		if ctx.Err() != nil {
			<-make(chan struct{}) // our own timeout isn't the server ending it
		}
	}()
	return ended
}

func TestVersionHealthAndManifestNeedNoToken(t *testing.T) {
	srv, _ := accessServer(t, Options{Frontend: fstest.MapFS{"index.html": {Data: []byte("<html>bruv</html>")}}})

	resp, body := do(t, http.MethodGet, srv.URL+"/version", "", "https://anywhere.example", "")
	var v map[string]any
	if err := json.Unmarshal([]byte(body), &v); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("version: status %d: %s", resp.StatusCode, body)
	}
	for _, field := range []string{"version", "os", "arch", "go_version", "protocol", "capabilities", "desktop"} {
		if _, ok := v[field]; !ok {
			t.Errorf("version has no %s: %s", field, body)
		}
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("version headers = %v", resp.Header)
	}

	if resp, body := do(t, http.MethodGet, srv.URL+"/healthz", "", "", ""); resp.StatusCode != http.StatusOK || strings.TrimSpace(body) != `{"ok":true}` {
		t.Errorf("healthz: status %d: %s", resp.StatusCode, body)
	}

	resp, body = send(t, http.MethodGet, srv.URL+"/manifest.webmanifest", map[string]string{"Host": "laptop.tail1234.ts.net"}, "")
	var m webManifest
	if err := json.Unmarshal([]byte(body), &m); err != nil || resp.Header.Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("manifest: %q: %s", resp.Header.Get("Content-Type"), body)
	}
	if m.Name != "BRUV - laptop" || m.ShortName != "BRUV laptop" || m.StartURL != "/" || m.Display != "standalone" || m.ShareTarget.Method != "GET" || len(m.Icons) == 0 {
		t.Errorf("manifest = %+v", m)
	}
	if !slices.ContainsFunc(m.Icons, func(icon manifestIcon) bool { return icon.Type == "image/png" && icon.Sizes == "512x512" }) {
		t.Errorf("Chrome installs an app only with a PNG icon of at least 144 px: %+v", m.Icons)
	}
	_, body = do(t, http.MethodGet, srv.URL+"/manifest.webmanifest", "", "", "")
	if json.Unmarshal([]byte(body), &m); m.Name != "BRUV" {
		t.Errorf("on an IP address the app is plain BRUV, got %q", m.Name)
	}

	// The page may not be framed by another site.
	if resp, _ := do(t, http.MethodGet, srv.URL+"/", "", "", ""); resp.Header.Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("page headers = %v", resp.Header)
	}
}

func TestMachineName(t *testing.T) {
	for host, want := range map[string]string{
		"laptop.tail1234.ts.net":     "laptop",
		"laptop.tail1234.ts.net:443": "laptop",
		"homebox":                    "homebox",
		"127.0.0.1:9870":             "",
		"100.66.105.59":              "",
		"localhost:9870":             "",
		"[::1]:9870":                 "",
		"":                           "",
	} {
		if got := machineName(host); got != want {
			t.Errorf("machineName(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestPairingRoutesAnswerOnlyListedOrigins(t *testing.T) {
	srv, _ := accessServer(t, Options{Origins: []string{"http://wails.localhost"}})
	resp, _ := do(t, http.MethodOptions, srv.URL+"/pair/request", "", "http://wails.localhost", "")
	if resp.StatusCode != http.StatusNoContent || resp.Header.Get("Access-Control-Allow-Origin") != "http://wails.localhost" {
		t.Errorf("a listed origin's preflight: status %d, %v", resp.StatusCode, resp.Header)
	}
	for _, path := range []string{"/pair/request", "/pair/claim", "/auth/enrol", "/auth/local-pair"} {
		resp, _ := do(t, http.MethodOptions, srv.URL+path, "", "https://evil.example", "")
		if resp.StatusCode != http.StatusForbidden || resp.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: another site's preflight: status %d, %v", path, resp.StatusCode, resp.Header)
		}
	}
}

func TestStaticTokenAndEither(t *testing.T) {
	if _, ok := StaticToken("").Authenticate(""); ok {
		t.Error("an unset static token must allow nothing")
	}
	if _, ok := StaticToken("secret").Authenticate("secre"); ok {
		t.Error("a prefix is not the token")
	}
	svc := newService(t)
	_, token, _ := svc.Devices().Add("phone")
	both := Either{svc.Devices(), StaticToken("dev")}
	if d, ok := both.Authenticate(token); !ok || d.Name != "phone" {
		t.Errorf("a paired device through Either: %+v %v", d, ok)
	}
	if d, ok := both.Authenticate("dev"); !ok || both.Revoked(d.ID) != nil {
		t.Errorf("the static token through Either: %+v %v", d, ok)
	}
	if _, ok := both.Authenticate("nope"); ok {
		t.Error("Either allowed a token neither knows")
	}
}

func TestLimiter(t *testing.T) {
	clock := &testClock{t: time.Unix(1000, 0)}
	l := newLimiter(2, time.Minute, clock.now)
	if !l.take("a") || !l.take("a") || l.take("a") {
		t.Fatal("two a minute, no more")
	}
	if !l.take("b") {
		t.Fatal("one caller's count must not hold up another")
	}
	if !l.over("a") || l.over("b") {
		t.Fatal("over is wrong")
	}
	clock.t = clock.t.Add(time.Minute)
	if l.over("a") || len(l.hits) != 0 {
		t.Fatalf("a minute on everything is forgotten, still have %v", l.hits)
	}
	l.add("a")
	l.add("a")
	if !l.over("a") {
		t.Fatal("add counts")
	}
}

func TestHeartbeatsKeepAnIdleStreamAlive(t *testing.T) {
	old := heartbeat
	heartbeat = 20 * time.Millisecond
	t.Cleanup(func() { heartbeat = old })
	srv, svc := accessServer(t, Options{})
	_, token, _ := svc.Devices().Add("phone")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/server/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		if strings.HasPrefix(lines.Text(), ":") {
			return // a comment line: the heartbeat
		}
	}
	t.Fatalf("no heartbeat before the stream ended: %v", lines.Err())
}

func TestShutdownEndsOpenStreamsAndWaitingClaims(t *testing.T) {
	svc := newService(t)
	_, token, _ := svc.Devices().Add("phone")
	s, err := Listen("127.0.0.1:0", NewHandler(svc, Options{}))
	if err != nil {
		t.Fatal(err)
	}
	ended := untilClosed(t, s.URL()+"/server/events", token)

	started := time.Now()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > shutdownGrace/2 {
		t.Errorf("shutdown took %v: an open stream held it up", took)
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Error("the stream outlived the server")
	}
	if _, err := http.Get(s.URL() + "/healthz"); err == nil {
		t.Error("the server still answers after Close")
	}
}

func TestProxiedRequestsSayWhereTheyCameFrom(t *testing.T) {
	direct := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9870/healthz", nil)
	named := httptest.NewRequest(http.MethodGet, "http://localhost:9870/healthz", nil)
	viaHeader := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9870/healthz", nil)
	viaHeader.Header.Set("X-Forwarded-For", "100.64.0.7")
	viaHost := httptest.NewRequest(http.MethodGet, "http://laptop.tail1.ts.net/healthz", nil)
	for _, c := range []struct {
		name string
		r    *http.Request
		want bool
	}{{"direct", direct, false}, {"by name", named, false}, {"forwarded", viaHeader, true}, {"another host", viaHost, true}} {
		if got := Proxied(c.r); got != c.want {
			t.Errorf("%s: Proxied = %v", c.name, got)
		}
	}
}
