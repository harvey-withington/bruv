package capture

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// One client makes every request a capture needs, so the user agent, the
// time limits and the size caps are in one place.

// userAgent is a desktop browser's. Several of these endpoints (Reddit
// above all) refuse a library's default agent and serve a browser's. It
// is fixed, not rotated: this is one person's capture tool, not a
// crawler.
const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

const (
	// Timeout is how long one capture may take, media included.
	Timeout = 60 * time.Second
	// lookupTimeout is how long one JSON lookup or redirect may take.
	lookupTimeout = 20 * time.Second
	// maxJSONBytes caps a platform's JSON answer; the largest real one (a
	// long Reddit thread) is well under it.
	maxJSONBytes = 8 << 20
	// MaxMediaBytes caps one media file. A post's pictures are a few MB
	// and its videos tens; this keeps real posts and stops one share from
	// swelling the vault.
	MaxMediaBytes = 64 << 20
)

// Client fetches for a capture. Make one with NewClient, or NewClientWith
// to say where requests go.
type Client struct {
	http *http.Client
}

// NewClient returns a client that reaches the public internet and
// nothing else (see guard.go).
func NewClient() *Client { return &Client{http: guardedHTTPClient()} }

// NewClientWith returns a client that sends its requests through h. It
// is how tests answer for the platforms; nothing guards h but the caller.
func NewClientWith(h *http.Client) *Client { return &Client{http: h} }

func (c *Client) get(ctx context.Context, rawURL string) (*http.Response, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if err := checkURL(parsed); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "*/*")
	return c.http.Do(req)
}

// GetJSON fetches a URL and decodes its JSON into v.
func (c *Client) GetJSON(ctx context.Context, rawURL string, v any) error {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	res, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: HTTP %d", rawURL, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxJSONBytes))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("GET %s: decode: %w", rawURL, err)
	}
	return nil
}

// FinalURL follows a URL's redirects and returns where it ends up: how a
// share link (redd.it, reddit.com/r/…/s/…) becomes the post's address.
func (c *Client) FinalURL(ctx context.Context, rawURL string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	res, err := c.get(ctx, rawURL)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	// Read a little of the page so the connection can be used again.
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 400 {
		return "", fmt.Errorf("GET %s: HTTP %d", rawURL, res.StatusCode)
	}
	return res.Request.URL.String(), nil
}

// Download fetches a media file into memory and returns its bytes and
// its content type. A file over MaxMediaBytes is refused, before reading
// it when the server says how big it is. The time it may take is the
// context's: a video takes as long as the capture has left.
func (c *Client) Download(ctx context.Context, rawURL string) ([]byte, string, error) {
	res, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("GET %s: HTTP %d", rawURL, res.StatusCode)
	}
	tooBig := fmt.Errorf("GET %s: the file is over the %d MB a capture stores", rawURL, MaxMediaBytes>>20)
	if res.ContentLength > MaxMediaBytes {
		return nil, "", tooBig
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, MaxMediaBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > MaxMediaBytes {
		return nil, "", tooBig
	}
	return data, res.Header.Get("Content-Type"), nil
}
