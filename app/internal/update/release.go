package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ReleasesURL lists BRUV 2's releases, newest first. A var so tests can
// point it at a server of their own.
var ReleasesURL = "https://api.github.com/repos/harvey-withington/bruv/releases?per_page=20"

// A release's installers, as scripts/release.mjs names them: the same in
// every release, so a link to the latest one stays good. Each install
// updates from its own (Kind.Setup).
const (
	// DesktopSetup installs the desktop app for one user.
	DesktopSetup = "bruv-amd64-installer.exe"
	// ServerSetup installs BRUV Server for every user.
	ServerSetup = "bruv-server-amd64-installer.exe"
)

// SumsName is the checksum file a release carries beside its installer.
const SumsName = "SHA256SUMS.txt"

// Release is a release that can be installed: its version, its page, and
// one of its installers with the checksum file beside it.
type Release struct {
	// Version is without the v: 2.0.0-alpha.1.
	Version string `json:"version"`
	// URL is its page on GitHub, where its notes are.
	URL string `json:"url"`
	// Published is when it was published (RFC 3339).
	Published string `json:"published"`
	setup     string
	setupURL  string
	setupSize int64
	sumsURL   string
}

type ghRelease struct {
	Tag       string    `json:"tag_name"`
	Draft     bool      `json:"draft"`
	URL       string    `json:"html_url"`
	Published string    `json:"published_at"`
	Assets    []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

const userAgent = "BRUV-2-updater"

// Latest is the newest release that has the installer called setup and
// its checksums. Pre-releases count; drafts don't.
func Latest(ctx context.Context, c *http.Client, url, setup string) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)
	res, err := c.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("couldn't reach GitHub: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub answered %s", res.Status)
	}
	var list []ghRelease
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&list); err != nil {
		return Release{}, fmt.Errorf("GitHub sent something unexpected: %w", err)
	}
	var best Release
	for _, r := range list {
		v := strings.TrimPrefix(r.Tag, "v")
		if r.Draft || !Valid(v) || (best.Version != "" && Compare(v, best.Version) <= 0) {
			continue
		}
		rel := Release{Version: v, URL: r.URL, Published: r.Published, setup: setup}
		for _, a := range r.Assets {
			switch a.Name {
			case setup:
				rel.setupURL, rel.setupSize = a.URL, a.Size
			case SumsName:
				rel.sumsURL = a.URL
			}
		}
		if rel.setupURL != "" && rel.sumsURL != "" {
			best = rel
		}
	}
	if best.Version == "" {
		return Release{}, fmt.Errorf("no release with %s was found", setup)
	}
	return best, nil
}

// Download fetches a release's installer into dir and checks it against
// the release's SHA256SUMS.txt; a file that doesn't match is deleted.
// progress, if set, is told how far it has got (0 to 100).
func Download(ctx context.Context, c *http.Client, r Release, dir string, progress func(int)) (string, error) {
	sums, err := fetch(ctx, c, r.sumsURL, 1<<20)
	if err != nil {
		return "", fmt.Errorf("couldn't get the checksums: %w", err)
	}
	want, ok := sumFor(string(sums), r.setup)
	if !ok {
		return "", fmt.Errorf("%s doesn't list %s", SumsName, r.setup)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, r.setup)
	tmp := path + ".part"
	_ = os.Remove(tmp)
	res, err := get(ctx, c, r.setupURL)
	if err != nil {
		return "", fmt.Errorf("couldn't download %s: %w", r.setup, err)
	}
	defer res.Body.Close()
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	total := res.ContentLength
	if total <= 0 {
		total = r.setupSize
	}
	w := &counter{w: io.MultiWriter(f, h), total: total, progress: progress}
	_, err = io.Copy(w, io.LimitReader(res.Body, maxSetup+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && w.n > maxSetup {
		err = errors.New("the installer is far larger than expected")
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != want {
		err = fmt.Errorf("%s doesn't match its SHA-256 in %s, so it wasn't kept", r.setup, SumsName)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	_ = os.Remove(path)
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}

// maxSetup is far above an installer's size (about 15 MB): a bound on
// what a download may write.
const maxSetup = 256 << 20

type counter struct {
	w        io.Writer
	n, total int64
	last     int
	progress func(int)
}

func (c *counter) Write(p []byte) (int, error) {
	k, err := c.w.Write(p)
	c.n += int64(k)
	if c.progress != nil && c.total > 0 {
		if pc := int(c.n * 100 / c.total); pc != c.last && pc <= 100 {
			c.last = pc
			c.progress(pc)
		}
	}
	return k, err
}

func get(ctx context.Context, c *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, errors.New(res.Status)
	}
	return res, nil
}

func fetch(ctx context.Context, c *http.Client, url string, limit int64) ([]byte, error) {
	res, err := get(ctx, c, url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

// sumFor finds a file's SHA-256 in a SHA256SUMS.txt ("<hex>  <name>"
// lines, a "*" before the name for binary mode).
func sumFor(sums, name string) (string, bool) {
	for _, line := range strings.Split(strings.ReplaceAll(sums, "\r\n", "\n"), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && len(f[0]) == 64 {
			return strings.ToLower(f[0]), true
		}
	}
	return "", false
}
