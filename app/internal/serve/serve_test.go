package serve

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/devices"
	"github.com/harvey-withington/bruv-2.0/app/internal/remote"
)

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestParseConfigDefaults(t *testing.T) {
	c, err := Parse(Binary{Name: "bruv-server"}, nil, env(nil), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if c.addr != DefaultAddr || !c.localPair || c.token != "" || c.data != "" {
		t.Errorf("defaults = %+v", c)
	}
	if !slices.Equal(c.origins, remote.DesktopOrigins) {
		t.Errorf("origins = %v, want the desktop app's", c.origins)
	}
}

func TestParseConfigFlagsWinOverTheEnvironment(t *testing.T) {
	vars := map[string]string{envAddr: "0.0.0.0:1", envOrigins: "https://env.example", envToken: "dev"}
	c, err := Parse(Binary{Name: "bruv-server"}, nil, env(vars), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if c.addr != "0.0.0.0:1" || !slices.Contains(c.origins, "https://env.example") || c.token != "dev" {
		t.Errorf("from the environment = %+v", c)
	}

	c, err = Parse(Binary{Name: "bruv-server"}, []string{"-addr", "127.0.0.1:2", "-origins", " https://a.example/ , https://b.example,https://a.example", "-config", "D:/data", "-repo", "D:/vault", "-frontend", "dist", "-local-pair=false"}, env(vars), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if c.addr != "127.0.0.1:2" || c.data != "D:/data" || c.repo != "D:/vault" || c.frontend != "dist" || c.localPair {
		t.Errorf("from flags = %+v", c)
	}
	want := append(slices.Clone(remote.DesktopOrigins), "https://a.example", "https://b.example")
	if !slices.Equal(c.origins, want) {
		t.Errorf("origins = %v, want %v", c.origins, want)
	}
}

func TestParseConfigRefusesWhatItCannotUse(t *testing.T) {
	for name, args := range map[string][]string{
		"an address with no port":  {"-addr", "localhost"},
		"a wildcard origin":        {"-origins", "*"},
		"an origin with no scheme": {"-origins", "bruv.example"},
		"a stray argument":         {"serve"},
		"an unknown flag":          {"-nope"},
	} {
		if _, err := Parse(Binary{Name: "bruv-server"}, args, env(nil), io.Discard); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRunServesPairsAndStops(t *testing.T) {
	data := t.TempDir()
	vault := filepath.Join(t.TempDir(), "vault")
	if err := os.MkdirAll(vault, 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := Parse(Binary{Name: "bruv-server"}, []string{"-addr", "127.0.0.1:0", "-data", data}, env(nil), io.Discard)
	if err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	urls := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- Run(c, stop, func(url string) { urls <- url }) }()

	var url string
	select {
	case url = <-urls:
	case err := <-done:
		t.Fatalf("run ended early: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("the server never came up")
	}

	resp, err := http.Get(url + "/version")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("version: %v (%v)", err, resp)
	}
	resp.Body.Close()

	// The connection token is on disk for the operator, and enrols.
	raw, err := os.ReadFile(filepath.Join(data, devices.BootstrapFile))
	if err != nil {
		t.Fatal(err)
	}
	resp, err = http.Post(url+"/auth/enrol", "application/json", strings.NewReader(`{"bootstrap_token":"`+strings.TrimSpace(string(raw))+`","device_name":"First"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("enrol: %v (%v)", err, resp)
	}
	resp.Body.Close()

	close(stop)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server never stopped")
	}
	if _, err := http.Get(url + "/version"); err == nil {
		t.Error("the server still answers after it stopped")
	}
}

func TestRunSaysWhenTheAddressIsTaken(t *testing.T) {
	c, _ := Parse(Binary{Name: "bruv-server"}, []string{"-addr", "127.0.0.1:0", "-data", t.TempDir()}, env(nil), io.Discard)
	stop := make(chan struct{})
	urls := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- Run(c, stop, func(url string) { urls <- url }) }()
	url := <-urls
	defer func() { close(stop); <-done }()

	second, _ := Parse(Binary{Name: "bruv-server"}, []string{"-addr", strings.TrimPrefix(url, "http://"), "-data", t.TempDir()}, env(nil), io.Discard)
	err := Run(second, make(chan struct{}), nil)
	if err == nil || !strings.Contains(err.Error(), "already in use") {
		t.Fatalf("a taken address = %v", err)
	}
}
