package remote

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

// fakeAPI stands in for an API type, with one method of each shape.
type fakeAPI struct{}

func (fakeAPI) Add(a, b int) int                         { return a + b }
func (fakeAPI) Greet(_ context.Context, n string) string { return "hi " + n }
func (fakeAPI) Nothing() error                           { return nil }
func (fakeAPI) Missing() (string, error)                 { return "", core.Errorf(core.ErrNotFound, "no such card") }
func (fakeAPI) Broken() error                            { return errors.New("disk on fire") }
func (fakeAPI) Panics()                                  { panic("boom") }
func (fakeAPI) NoneListed() []string                     { return nil }
func (fakeAPI) NoneMapped() (map[string]int, error)      { return nil, nil }

func call(t *testing.T, h http.Handler, body string) rpcResponse {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/rpc", strings.NewReader(body)))
	var resp rpcResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response isn't JSON: %v: %s", err, rec.Body)
	}
	return resp
}

// A client is told a list is a list: with nothing in it, it must still
// be one, or the first `.filter` on it takes the page down.
func TestRPCSendsAnEmptyListNotNull(t *testing.T) {
	h := rpcHandler(func(*http.Request) (any, error) { return fakeAPI{}, nil })
	for method, want := range map[string]string{"NoneListed": "[]", "NoneMapped": "{}"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/rpc", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"`+method+`"}`)))
		var resp struct{ Result json.RawMessage }
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || string(resp.Result) != want {
			t.Errorf("%s: result = %s (%v), want %s", method, resp.Result, err, want)
		}
	}
}

func TestRPC(t *testing.T) {
	h := rpcHandler(func(*http.Request) (any, error) { return fakeAPI{}, nil })
	cases := []struct {
		name, body string
		result     any
		code       int
		kind       core.ErrorCode
	}{
		{"positional params", `{"jsonrpc":"2.0","id":1,"method":"Add","params":[2,3]}`, 5.0, 0, ""},
		{"context is supplied", `{"jsonrpc":"2.0","id":1,"method":"Greet","params":["bruv"]}`, "hi bruv", 0, ""},
		{"no result", `{"jsonrpc":"2.0","id":1,"method":"Nothing"}`, nil, 0, ""},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"Nope"}`, nil, errMethodNotFound, core.ErrUnsupported},
		{"wrong argument count", `{"jsonrpc":"2.0","id":1,"method":"Add","params":[2]}`, nil, errInvalidParams, ""},
		{"wrong argument type", `{"jsonrpc":"2.0","id":1,"method":"Add","params":["x",3]}`, nil, errInvalidParams, ""},
		{"an app error keeps its kind", `{"jsonrpc":"2.0","id":1,"method":"Missing"}`, nil, errApp, core.ErrNotFound},
		{"any other error is internal", `{"jsonrpc":"2.0","id":1,"method":"Broken"}`, nil, errApp, core.ErrInternal},
		{"a panic is contained", `{"jsonrpc":"2.0","id":1,"method":"Panics"}`, nil, errApp, core.ErrInternal},
		{"not JSON", `{`, nil, errParse, ""},
		{"not JSON-RPC", `{"method":"Add"}`, nil, errInvalidRequest, ""},
	}
	for _, c := range cases {
		resp := call(t, h, c.body)
		if c.code == 0 {
			if resp.Error != nil || resp.Result != c.result {
				t.Errorf("%s: result = %v, error = %+v", c.name, resp.Result, resp.Error)
			}
			continue
		}
		if resp.Error == nil || resp.Error.Code != c.code {
			t.Errorf("%s: error = %+v, want code %d", c.name, resp.Error, c.code)
			continue
		}
		if c.kind != "" && (resp.Error.Data == nil || resp.Error.Data.Code != c.kind) {
			t.Errorf("%s: kind = %+v, want %s", c.name, resp.Error.Data, c.kind)
		}
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	frontend := fstest.MapFS{
		"index.html":    {Data: []byte("<html>bruv</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	srv := httptest.NewServer(NewHandler(newService(t), Options{
		Auth:     StaticToken("secret"),
		Origins:  []string{"http://wails.localhost"},
		Frontend: frontend,
	}))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url, token, origin, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

const buildInfoCall = `{"jsonrpc":"2.0","id":1,"method":"GetBuildInfo"}`

func TestServerAuth(t *testing.T) {
	srv := newTestServer(t)
	if resp, _ := do(t, "POST", srv.URL+"/server/rpc", "", "", buildInfoCall); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("no token: status %d, want 401", resp.StatusCode)
	}
	if resp, _ := do(t, "POST", srv.URL+"/server/rpc", "wrong", "", buildInfoCall); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("wrong token: status %d, want 401", resp.StatusCode)
	}
	resp, body := do(t, "POST", srv.URL+"/server/rpc", "secret", "", buildInfoCall)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"version":"dev"`) {
		t.Errorf("paired: status %d, body %s", resp.StatusCode, body)
	}
}

func TestServerCORS(t *testing.T) {
	srv := newTestServer(t)
	resp, _ := do(t, "OPTIONS", srv.URL+"/server/rpc", "", "http://wails.localhost", "")
	if resp.StatusCode != http.StatusNoContent || resp.Header.Get("Access-Control-Allow-Origin") != "http://wails.localhost" {
		t.Errorf("known origin preflight: status %d, headers %v", resp.StatusCode, resp.Header)
	}
	resp, _ = do(t, "OPTIONS", srv.URL+"/server/rpc", "", "http://evil.example", "")
	if resp.StatusCode != http.StatusForbidden || resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("unknown origin preflight: status %d, headers %v", resp.StatusCode, resp.Header)
	}
}

func TestServerStatic(t *testing.T) {
	srv := newTestServer(t)
	resp, body := do(t, "GET", srv.URL+"/", "", "", "")
	if body != "<html>bruv</html>" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Errorf("page: %q, cache %q", body, resp.Header.Get("Cache-Control"))
	}
	resp, body = do(t, "GET", srv.URL+"/project/some-card", "", "", "")
	if body != "<html>bruv</html>" {
		t.Errorf("an app route should get the page, got %q (status %d)", body, resp.StatusCode)
	}
	resp, body = do(t, "GET", srv.URL+"/assets/app.js", "", "", "")
	if body != "console.log(1)" || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %q, cache %q", body, resp.Header.Get("Cache-Control"))
	}
}

func TestListen(t *testing.T) {
	s, err := Listen("127.0.0.1:0", NewHandler(newService(t), Options{Auth: StaticToken("secret")}))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	resp, body := do(t, "POST", s.URL()+"/server/rpc", "secret", "", buildInfoCall)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"result"`) {
		t.Errorf("status %d, body %s", resp.StatusCode, body)
	}
}

func newService(t *testing.T) *app.Service {
	t.Helper()
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	return svc
}
