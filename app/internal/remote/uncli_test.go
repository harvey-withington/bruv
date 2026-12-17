package remote

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// uncliServer serves a stand-in for UNCLI that says which path it got.
func uncliServer(t *testing.T) *httptest.Server {
	t.Helper()
	core := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Uncli-Path", r.URL.Path)
		w.WriteHeader(http.StatusTeapot)
	})
	srv := httptest.NewServer(NewHandler(newService(t), Options{
		Auth:     StaticToken("secret"),
		Frontend: fstest.MapFS{"index.html": {Data: []byte("<html>bruv</html>")}},
		Uncli:    core,
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestUncliIsBehindAPairedDevicesToken(t *testing.T) {
	srv := uncliServer(t)
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		if resp, _ := do(t, method, srv.URL+"/uncli/events", "", "", ""); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without a token: %d, want 401", method, resp.StatusCode)
		}
		if resp, _ := do(t, method, srv.URL+"/uncli/events", "wrong", "", ""); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s with the wrong token: %d, want 401", method, resp.StatusCode)
		}
	}
	resp, _ := do(t, http.MethodPost, srv.URL+"/uncli/rpc", "secret", "", "{}")
	if resp.StatusCode != http.StatusTeapot || resp.Header.Get("X-Uncli-Path") != "/rpc" {
		t.Errorf("with the token: %d at %q, want UNCLI at /rpc", resp.StatusCode, resp.Header.Get("X-Uncli-Path"))
	}
}

func TestUncliAnswersItsOwnPreflightsAndSignedLinks(t *testing.T) {
	srv := uncliServer(t)
	for _, c := range []struct{ method, path, want string }{
		{http.MethodOptions, "/uncli/rpc", "/rpc"},
		{http.MethodGet, "/uncli/l/artifact?sig=x", "/l/artifact"},
	} {
		resp, _ := do(t, c.method, srv.URL+c.path, "", "http://wails.localhost", "")
		if resp.StatusCode != http.StatusTeapot || resp.Header.Get("X-Uncli-Path") != c.want {
			t.Errorf("%s %s with no token: %d at %q, want UNCLI at %s", c.method, c.path, resp.StatusCode, resp.Header.Get("X-Uncli-Path"), c.want)
		}
	}
}

func TestNoUncliLeavesItsPathToThePage(t *testing.T) {
	srv := newTestServer(t)
	if resp, body := do(t, http.MethodGet, srv.URL+"/uncli/events", "secret", "", ""); resp.StatusCode != http.StatusOK || body != "<html>bruv</html>" {
		t.Errorf("without UNCLI: %d %q, want the page", resp.StatusCode, body)
	}
}
