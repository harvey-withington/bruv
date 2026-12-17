package uncliengine

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// started is a real UNCLI in a scratch folder, served as BRUV mounts it.
func started(t *testing.T) (*Engine, *httptest.Server) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("UNCLI runs on Windows only")
	}
	e := Start(Options{DataDir: filepath.Join(t.TempDir(), "uncli"), Origins: []string{"http://wails.localhost"}})
	t.Cleanup(e.Close)
	if !e.Status().Ready {
		t.Fatalf("not started: %+v", e.Status())
	}
	mux := http.NewServeMux()
	mux.Handle("/uncli/", http.StripPrefix("/uncli", e.Handler()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return e, srv
}

// call asks UNCLI something harmless, as a page from origin would.
func call(t *testing.T, srv *httptest.Server, origin string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/uncli/rpc", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"Containers","params":[]}`)))
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestTheEngineServesTheWindowAndItsOwnPagesOnly(t *testing.T) {
	_, srv := started(t)
	for origin, want := range map[string]int{
		"http://wails.localhost": http.StatusOK, // the desktop window
		srv.URL:                  http.StatusOK, // a page this server served
		"":                       http.StatusOK, // not a page at all
		"https://evil.example":   http.StatusForbidden,
	} {
		if got := call(t, srv, origin); got != want {
			t.Errorf("origin %q: %d, want %d", origin, got, want)
		}
	}
}

func TestAnEngineThatCouldNotStartSaysWhy(t *testing.T) {
	var none *Engine
	if s := none.Status(); s.Ready || s.Reason != ReasonFailed {
		t.Errorf("no engine: %+v", s)
	}
	if none.Handler() != nil {
		t.Error("no engine serves something")
	}
	none.Close()

	// A data folder that can't be made: a file is where it would go.
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e := Start(Options{DataDir: filepath.Join(blocked, "uncli")})
	if s := e.Status(); s.Ready || s.Reason != ReasonFailed || s.Detail == "" || e.Handler() != nil {
		t.Errorf("a folder that can't be made: %+v", s)
	}
}

func TestSameHost(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "http://ripped.example:9870/uncli/rpc", nil)
	for origin, want := range map[string]bool{
		"http://ripped.example:9870":  true,
		"https://ripped.example:9870": true,
		"http://ripped.example":       false,
		"http://other.example:9870":   false,
		"file://ripped.example:9870":  false,
		"not a url\x7f":               false,
	} {
		if got := sameHost(origin, r); got != want {
			t.Errorf("sameHost(%q) = %v, want %v", origin, got, want)
		}
	}
}
