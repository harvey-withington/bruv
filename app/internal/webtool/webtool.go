// Package webtool is the two read-only web tools a model is given:
// web_fetch (a page as text) and web_search (DuckDuckGo's results). They
// touch nothing in a vault, so a chat whose changes are reviewed first
// still runs them straight away.
//
// A page is whatever its author wrote, and a model can be talked into
// following it. So the default client only reaches public addresses: a
// fetched page can't send the model to the router, to another machine on
// the network, or to BRUV itself.
package webtool

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

const (
	maxBody   = 1 << 20 // read from a response
	maxText   = 4000    // characters handed to the model
	callTime  = 30 * time.Second
	userAgent = "BRUV/2.0"
	// searchURL is DuckDuckGo's page for clients without scripts.
	searchURL  = "https://html.duckduckgo.com/html/"
	maxResults = 10
)

// The tools' names.
const (
	Fetch  = "web_fetch"
	Search = "web_search"
)

// Doer sends an HTTP request; a test answers for the web with one.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Client runs the web tools.
type Client struct {
	http Doer
}

// New is a client that sends through doer; nil is one that reaches
// public addresses only.
func New(doer Doer) *Client {
	if doer == nil {
		doer = publicOnly()
	}
	return &Client{http: doer}
}

// publicOnly is an HTTP client that refuses to connect anywhere that
// isn't a public address. The check is made on the address dialled, after
// the name is resolved, so a name that points inwards is refused too,
// and so is each hop of a redirect.
func publicOnly() *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			addr, err := netip.ParseAddrPort(address)
			if err != nil || !public(addr.Addr()) {
				return fmt.Errorf("%s is not a public address", address)
			}
			return nil
		},
	}
	return &http.Client{Transport: &http.Transport{
		// No proxy: the address checked must be the one fetched.
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: callTime,
	}}
}

// sharedSpace is the range carriers and overlay networks (Tailscale)
// hand out: not public, though the standard library doesn't call it
// private.
var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

func public(addr netip.Addr) bool {
	addr = addr.Unmap()
	return addr.IsValid() && addr.IsGlobalUnicast() && !addr.IsPrivate() && !addr.IsLoopback() &&
		!addr.IsLinkLocalUnicast() && !sharedSpace.Contains(addr)
}

// Definitions is the two tools as a model is shown them.
func Definitions() []llm.ToolDef {
	return []llm.ToolDef{
		{
			Name:        Fetch,
			Description: "Fetch a URL and return its text content. Use for reading web pages, APIs, or data sources.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{"url": map[string]any{"type": "string", "description": "The URL to fetch"}},
				"required":   []string{"url"},
			},
		},
		{
			Name:        Search,
			Description: "Search the web and return the top results with titles, URLs and snippets.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{"query": map[string]any{"type": "string", "description": "The search query"}},
				"required":   []string{"query"},
			},
		},
	}
}

// Is reports whether name is one of the web tools.
func Is(name string) bool { return name == Fetch || name == Search }

// Call runs a web tool. text is what the model reads and summary the
// outcome in a line; a tool that failed says so in both. ok is false for
// a name that isn't a web tool.
func (c *Client) Call(ctx context.Context, name string, arguments map[string]any) (text, summary string, failed, ok bool) {
	var err error
	switch name {
	case Fetch:
		address, _ := arguments["url"].(string)
		text, err = c.Fetch(ctx, address)
		summary = "fetched " + address
	case Search:
		query, _ := arguments["query"].(string)
		text, err = c.Search(ctx, query)
		summary = "searched: " + query
	default:
		return "", "", false, false
	}
	if err != nil {
		text = "error: " + err.Error()
		return text, text, true, true
	}
	return text, summary, false, true
}

// Fetch returns a page's text: an HTML page without its markup, anything
// else as it is, cut to what a model can use.
func (c *Client) Fetch(ctx context.Context, address string) (string, error) {
	// One line for each call, so it can be seen whether a model fetched
	// a page or only said it had.
	slog.Info("web_fetch", "url", address)
	address = strings.TrimSpace(address)
	if address == "" {
		return "", errors.New("url is required")
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("%q is not an http or https URL", address)
	}
	body, contentType, err := c.send(ctx, http.MethodGet, address, nil, "")
	if err != nil {
		return "", err
	}
	if strings.Contains(contentType, "text/html") || strings.Contains(contentType, "application/xhtml") {
		body = textOf(body)
	}
	if r := []rune(body); len(r) > maxText {
		body = string(r[:maxText]) + "\n...(truncated)"
	}
	return body, nil
}

// Methods are the HTTP methods Request sends.
var Methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}

// Request sends an HTTP request to an API and returns its status and
// what it answered, cut to what a model can use. A body is sent as JSON.
// An answer that says the request failed (404, 500) is still an answer:
// an API says what went wrong in it.
func (c *Client) Request(ctx context.Context, method, address, body string) (string, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	address = strings.TrimSpace(address)
	slog.Info("http_request", "method", method, "url", address)
	if !slices.Contains(Methods, method) {
		return "", fmt.Errorf("method must be one of %s", strings.Join(Methods, ", "))
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("%q is not an http or https URL", address)
	}
	ctx, cancel := context.WithTimeout(ctx, callTime)
	defer cancel()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, reader)
	if err != nil {
		return "", fmt.Errorf("invalid request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	text := string(raw)
	if r := []rune(text); len(r) > maxText {
		text = string(r[:maxText]) + "\n...(truncated)"
	}
	return fmt.Sprintf("HTTP %d\n%s", resp.StatusCode, text), nil
}

// Search returns the top results for a query, each with its title, URL
// and snippet.
func (c *Client) Search(ctx context.Context, query string) (string, error) {
	slog.Info("web_search", "query", query)
	query = strings.TrimSpace(query)
	if query == "" {
		return "", errors.New("query is required")
	}
	form := url.Values{"q": {query}}.Encode()
	body, _, err := c.send(ctx, http.MethodPost, searchURL, strings.NewReader(form), "application/x-www-form-urlencoded")
	if err != nil {
		return "", err
	}
	results := searchResults(body)
	if len(results) == 0 {
		return "No results found. Try using web_fetch with a specific URL instead.", nil
	}
	var sb strings.Builder
	for i, r := range results {
		fmt.Fprintf(&sb, "%d. %s\n   URL: %s\n   %s\n\n", i+1, r.title, r.url, r.snippet)
	}
	return sb.String(), nil
}

func (c *Client) send(ctx context.Context, method, address string, body io.Reader, contentType string) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, callTime)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return "", "", fmt.Errorf("invalid url: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return "", "", fmt.Errorf("read response: %w", err)
	}
	return string(raw), resp.Header.Get("Content-Type"), nil
}

var (
	tagRe     = regexp.MustCompile(`<[^>]*>`)
	spaceRe   = regexp.MustCompile(`\s{2,}`)
	titleRe   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	hiddenRe  = regexp.MustCompile(`(?is)<(script|style|noscript)[^>]*>.*?</(script|style|noscript)>`)
	linkRe    = regexp.MustCompile(`(?is)<a[^>]*class="result__a"[^>]*href="([^"]*)"[^>]*>(.*?)</a>`)
	snippetRe = regexp.MustCompile(`(?is)<a[^>]*class="result__snippet"[^>]*>(.*?)</a>`)
)

// textOf is an HTML page as text: its title, then what it says.
func textOf(html string) string {
	title := ""
	if m := titleRe.FindStringSubmatch(html); m != nil {
		title = strings.TrimSpace(stripTags(m[1]))
	}
	text := strings.TrimSpace(spaceRe.ReplaceAllString(tagRe.ReplaceAllString(hiddenRe.ReplaceAllString(html, ""), " "), " "))
	if title != "" {
		text = "Title: " + title + "\n\n" + text
	}
	return text
}

func stripTags(s string) string { return strings.TrimSpace(tagRe.ReplaceAllString(s, "")) }

type result struct{ title, url, snippet string }

// searchResults reads DuckDuckGo's results page.
func searchResults(html string) []result {
	links := linkRe.FindAllStringSubmatch(html, maxResults)
	snippets := snippetRe.FindAllStringSubmatch(html, maxResults)
	results := make([]result, 0, len(links))
	for i, link := range links {
		r := result{title: stripTags(link[2]), url: strings.ReplaceAll(link[1], "&amp;", "&")}
		if i < len(snippets) {
			r.snippet = stripTags(snippets[i][1])
		}
		// A result's link goes through a redirect that carries the real
		// address.
		if u, err := url.Parse(r.url); err == nil {
			if actual := u.Query().Get("uddg"); actual != "" {
				r.url = actual
			}
		}
		results = append(results, r)
	}
	return results
}
