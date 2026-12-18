package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGitHub answers the releases list that list makes, and each
// release's SHA256SUMS.txt (with setup's sum) and installer (setup).
func fakeGitHub(t *testing.T, setup []byte, list func(base string) []ghRelease) *httptest.Server {
	t.Helper()
	sum := sha256.Sum256(setup)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/releases":
			_ = json.NewEncoder(w).Encode(list(srv.URL))
		case strings.HasSuffix(r.URL.Path, "/"+SumsName):
			fmt.Fprintf(w, "%s  %s\n%s  %s\n", hex.EncodeToString(sum[:]), DesktopSetup, hex.EncodeToString(sum[:]), ServerSetup)
		case strings.HasSuffix(r.URL.Path, "/"+DesktopSetup), strings.HasSuffix(r.URL.Path, "/"+ServerSetup):
			_, _ = w.Write(setup)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func rel(base, v string, draft, assets bool) ghRelease {
	r := ghRelease{Tag: "v" + v, Draft: draft, URL: base + "/page/" + v}
	if assets {
		r.Assets = []ghAsset{
			{Name: DesktopSetup, URL: base + "/dl/" + v + "/" + DesktopSetup, Size: 9},
			{Name: SumsName, URL: base + "/dl/" + v + "/" + SumsName},
		}
	}
	return r
}

func TestLatestPicksTheNewestInstallableRelease(t *testing.T) {
	srv := fakeGitHub(t, []byte("installer"), func(base string) []ghRelease {
		return []ghRelease{
			rel(base, "2.1.0-alpha", true, true),   // a draft
			rel(base, "2.0.1-alpha", false, false), // no installer yet
			rel(base, "2.0.0-alpha.1", false, true),
			rel(base, "2.0.0-alpha.2", false, true), // out of order
			{Tag: "nightly"},
		}
	})
	r, err := Latest(context.Background(), srv.Client(), srv.URL+"/releases", DesktopSetup)
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "2.0.0-alpha.2" || r.URL != srv.URL+"/page/2.0.0-alpha.2" {
		t.Errorf("latest = %+v", r)
	}
}

func TestLatestWithNothingInstallable(t *testing.T) {
	srv := fakeGitHub(t, nil, func(base string) []ghRelease { return []ghRelease{rel(base, "2.0.0", false, false)} })
	if _, err := Latest(context.Background(), srv.Client(), srv.URL+"/releases", DesktopSetup); err == nil {
		t.Fatal("found a release with no installer")
	}
}

func TestDownloadChecksTheInstaller(t *testing.T) {
	setup := []byte("the real installer")
	srv := fakeGitHub(t, setup, func(base string) []ghRelease { return []ghRelease{rel(base, "2.0.0", false, true)} })
	r, err := Latest(context.Background(), srv.Client(), srv.URL+"/releases", DesktopSetup)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var seen []int
	path, err := Download(context.Background(), srv.Client(), r, dir, func(p int) { seen = append(seen, p) })
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(setup) || filepath.Base(path) != DesktopSetup {
		t.Errorf("downloaded %s: %q", path, got)
	}
	if len(seen) == 0 || seen[len(seen)-1] != 100 {
		t.Errorf("progress = %v", seen)
	}

	// A file that doesn't match its checksum isn't kept.
	bad := fakeGitHub(t, []byte("tampered"), func(base string) []ghRelease { return []ghRelease{rel(base, "2.0.0", false, true)} })
	r2, _ := Latest(context.Background(), bad.Client(), bad.URL+"/releases", DesktopSetup)
	r2.sumsURL = srv.URL + "/dl/2.0.0/" + SumsName // the real file's sum
	dir2 := t.TempDir()
	if _, err := Download(context.Background(), bad.Client(), r2, dir2, nil); err == nil || !strings.Contains(err.Error(), "doesn't match its SHA-256") {
		t.Fatalf("tampered: %v", err)
	}
	if left, _ := os.ReadDir(dir2); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestSumFor(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	sums := sum + "  other.exe\r\n" + strings.ToUpper(sum) + " *" + DesktopSetup + "\n"
	if got, ok := sumFor(sums, DesktopSetup); !ok || got != sum {
		t.Errorf("sum = %q, %v", got, ok)
	}
	if _, ok := sumFor(sums, "missing.exe"); ok {
		t.Error("found a missing file")
	}
}

func TestLatestLooksForTheInstallerAsked(t *testing.T) {
	srv := fakeGitHub(t, []byte("installer"), func(base string) []ghRelease {
		withServer := rel(base, "2.0.1", false, true)
		withServer.Assets = append(withServer.Assets, ghAsset{Name: ServerSetup, URL: base + "/dl/2.0.1/" + ServerSetup, Size: 9})
		return []ghRelease{rel(base, "2.0.2", false, true), withServer}
	})
	r, err := Latest(context.Background(), srv.Client(), srv.URL+"/releases", ServerSetup)
	if err != nil || r.Version != "2.0.1" {
		t.Fatalf("Latest = %+v, %v; want 2.0.1, the newest with the server's installer", r, err)
	}
	path, err := Download(context.Background(), srv.Client(), r, t.TempDir(), nil)
	if err != nil || filepath.Base(path) != ServerSetup {
		t.Fatalf("Download = %q, %v", path, err)
	}
}
