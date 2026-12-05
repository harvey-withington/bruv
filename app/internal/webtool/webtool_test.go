package webtool

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

// web answers for the internet: no test reaches it.
type web struct {
	status      int
	contentType string
	body        string
	seen        []*http.Request
	form        string
}

func (w *web) Do(req *http.Request) (*http.Response, error) {
	w.seen = append(w.seen, req)
	if req.Body != nil {
		raw, _ := io.ReadAll(req.Body)
		w.form = string(raw)
	}
	status := w.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {w.contentType}},
		Body:       io.NopCloser(strings.NewReader(w.body)),
	}, nil
}

func TestFetchReadsAPageAsText(t *testing.T) {
	page := &web{contentType: "text/html; charset=utf-8", body: `<html><head><title>Lisbon in May</title><style>p{color:red}</style></head>
		<body><script>track()</script><h1>Weather</h1><p>Warm   and <b>dry</b>.</p></body></html>`}
	text, err := New(page).Fetch(context.Background(), " https://example.com/lisbon ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "Title: Lisbon in May\n\n") || !strings.Contains(text, "Weather Warm and dry .") || strings.Contains(text, "track()") || strings.Contains(text, "color:red") {
		t.Errorf("text = %q", text)
	}
	if got := page.seen[0]; got.Method != http.MethodGet || got.URL.String() != "https://example.com/lisbon" || got.Header.Get("User-Agent") == "" {
		t.Errorf("request = %s %s", got.Method, got.URL)
	}

	// Anything that isn't HTML is handed over as it is, cut to size.
	long := &web{contentType: "application/json", body: strings.Repeat("é", maxText+50)}
	text, err = New(long).Fetch(context.Background(), "https://example.com/data.json")
	if err != nil || !strings.HasSuffix(text, "...(truncated)") || len([]rune(text)) != maxText+len("\n...(truncated)") {
		t.Errorf("a long body: %d runes, %v", len([]rune(text)), err)
	}
}

func TestFetchRefusesWhatIsNotAWebAddressAndSaysWhenAPageFails(t *testing.T) {
	client := New(&web{})
	for _, bad := range []string{"", "ftp://example.com/x", "file:///etc/passwd", "example.com", "http://"} {
		if _, err := client.Fetch(context.Background(), bad); err == nil {
			t.Errorf("fetching %q worked", bad)
		}
	}
	if _, err := New(&web{status: http.StatusNotFound}).Fetch(context.Background(), "https://example.com/gone"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a missing page: %v", err)
	}
}

func TestSearchListsTheResults(t *testing.T) {
	results := &web{contentType: "text/html", body: `
		<a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fa%3Fx%3D1&amp;rut=abc">First <b>hit</b></a>
		<a class="result__snippet" href="#">About the <b>first</b> hit</a>
		<a rel="nofollow" class="result__a" href="https://example.org/b">Second</a>`}
	client := New(results)
	text, err := client.Search(context.Background(), "lisbon weather")
	if err != nil {
		t.Fatal(err)
	}
	want := "1. First hit\n   URL: https://example.com/a?x=1\n   About the first hit\n\n2. Second\n   URL: https://example.org/b\n   \n\n"
	if text != want {
		t.Errorf("results =\n%q\nwant\n%q", text, want)
	}
	if got := results.seen[0]; got.Method != http.MethodPost || results.form != "q=lisbon+weather" {
		t.Errorf("the search was sent as %s %q", got.Method, results.form)
	}
	if text, _ := New(&web{body: "<html></html>"}).Search(context.Background(), "nothing"); !strings.HasPrefix(text, "No results found") {
		t.Errorf("no results: %q", text)
	}
	if _, err := client.Search(context.Background(), "  "); err == nil {
		t.Error("an empty search worked")
	}
}

func TestCallRunsAWebToolAndSaysWhatItDid(t *testing.T) {
	client := New(&web{contentType: "text/plain", body: "hello"})
	text, summary, failed, ok := client.Call(context.Background(), Fetch, map[string]any{"url": "https://example.com"})
	if !ok || failed || text != "hello" || summary != "fetched https://example.com" {
		t.Errorf("fetch: %q %q %v %v", text, summary, failed, ok)
	}
	if text, _, failed, ok := client.Call(context.Background(), Fetch, map[string]any{}); !ok || !failed || !strings.HasPrefix(text, "error: ") {
		t.Errorf("a failed fetch: %q %v %v", text, failed, ok)
	}
	if _, _, _, ok := client.Call(context.Background(), "set_card_title", nil); ok {
		t.Error("Call took a tool that isn't a web tool")
	}
	if !Is(Fetch) || !Is(Search) || Is("get_card") || len(Definitions()) != 2 {
		t.Error("the web tools are not exactly web_fetch and web_search")
	}
}

func TestOnlyPublicAddressesAreReached(t *testing.T) {
	for address, want := range map[string]bool{
		"93.184.216.34": true, "2606:2800:220:1:248:1893:25c8:1946": true,
		"127.0.0.1": false, "10.0.0.5": false, "192.168.1.1": false, "172.16.0.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "::1": false, "fe80::1": false, "fc00::1": false, "::ffff:127.0.0.1": false, "0.0.0.0": false,
	} {
		if got := public(netip.MustParseAddr(address)); got != want {
			t.Errorf("public(%s) = %v, want %v", address, got, want)
		}
	}
	// The real client refuses a server on this machine, by the address it
	// dials rather than by the name asked for.
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer local.Close()
	if text, err := New(nil).Fetch(context.Background(), local.URL); err == nil || !strings.Contains(err.Error(), "not a public address") {
		t.Errorf("fetching this machine: %q %v", text, err)
	}
}

func TestRequestSendsToAnAPIAndReturnsWhateverItAnswers(t *testing.T) {
	api := &web{status: http.StatusNotFound, contentType: "application/json", body: `{"error":"no such thing"}`}
	text, err := New(api).Request(context.Background(), "post", " https://api.example.com/things ", `{"name":"x"}`)
	if err != nil || text != "HTTP 404\n"+`{"error":"no such thing"}` {
		t.Fatalf("text = %q, %v", text, err)
	}
	got := api.seen[0]
	if got.Method != http.MethodPost || got.URL.String() != "https://api.example.com/things" || got.Header.Get("Content-Type") != "application/json" || api.form != `{"name":"x"}` {
		t.Errorf("request = %s %s %q", got.Method, got.URL, api.form)
	}
	for _, bad := range [][2]string{{"PATCH", "https://example.com"}, {"GET", "ftp://example.com"}, {"GET", ""}} {
		if _, err := New(api).Request(context.Background(), bad[0], bad[1], ""); err == nil {
			t.Errorf("%s %q was sent", bad[0], bad[1])
		}
	}
	if len(api.seen) != 1 {
		t.Errorf("%d requests were sent", len(api.seen))
	}
}
