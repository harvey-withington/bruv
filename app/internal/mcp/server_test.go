package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// served is the fixture's vault behind the handler.
func served(f *fixture) http.Handler {
	return Handler(func(*http.Request) (*app.Tools, error) { return f.vault, nil }, "1.2.3")
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))
	return rec
}

// reply is a JSON-RPC response with its result still raw.
type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func decodeReply(t *testing.T, rec *httptest.ResponseRecorder) reply {
	t.Helper()
	var r reply
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("status %d, body isn't a response: %v: %s", rec.Code, err, rec.Body)
	}
	if r.JSONRPC != "2.0" {
		t.Errorf("jsonrpc = %q", r.JSONRPC)
	}
	return r
}

func TestInitialize(t *testing.T) {
	f := newFixture(t)
	h := served(f)
	cases := []struct{ asked, want string }{
		{"2025-06-18", "2025-06-18"},
		{"2025-03-26", "2025-03-26"},
		{"2024-11-05", "2024-11-05"},
		{"1999-01-01", "2025-06-18"}, // one this server doesn't speak
		{"", "2025-06-18"},
	}
	for _, c := range cases {
		rec := post(h, `{"jsonrpc":"2.0","id":"a","method":"initialize","params":{"protocolVersion":"`+c.asked+`","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
		}
		if rec.Header().Get("Mcp-Session-Id") == "" {
			t.Error("initialize gave no session id")
		}
		r := decodeReply(t, rec)
		if string(r.ID) != `"a"` {
			t.Errorf("id = %s, want it echoed as it came", r.ID)
		}
		var got struct {
			ProtocolVersion string                    `json:"protocolVersion"`
			Capabilities    map[string]map[string]any `json:"capabilities"`
			ServerInfo      map[string]string         `json:"serverInfo"`
			Instructions    string                    `json:"instructions"`
		}
		if err := json.Unmarshal(r.Result, &got); err != nil {
			t.Fatal(err)
		}
		if got.ProtocolVersion != c.want {
			t.Errorf("asked %q, got %q, want %q", c.asked, got.ProtocolVersion, c.want)
		}
		if len(got.Capabilities) != 1 || got.Capabilities["tools"] == nil {
			t.Errorf("capabilities = %v, want tools alone", got.Capabilities)
		}
		if got.ServerInfo["name"] != "BRUV — Home" || got.ServerInfo["version"] != "1.2.3" {
			t.Errorf("serverInfo = %v", got.ServerInfo)
		}
		if got.Instructions != Instructions("Home") {
			t.Errorf("instructions = %q", got.Instructions)
		}
	}
}

func TestListAndCallOverHTTP(t *testing.T) {
	f := newFixture(t)
	h := served(f)

	r := decodeReply(t, post(h, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	var listed struct {
		Tools []Tool `json:"tools"`
	}
	if err := json.Unmarshal(r.Result, &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) != len(registry) {
		t.Errorf("tools/list has %d tools, want %d", len(listed.Tools), len(registry))
	}
	if strings.Contains(string(r.Result), `&`) || strings.Contains(string(r.Result), `"required":null`) {
		t.Error("tools/list isn't the JSON a client expects")
	}

	r = decodeReply(t, post(h, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"create_card","arguments":{"title":"Salt & pepper"}}}`))
	var result Result
	if err := json.Unmarshal(r.Result, &result); err != nil {
		t.Fatal(err)
	}
	if string(r.ID) != "2" || result.IsError || !strings.Contains(result.Content[0].Text, `"title": "Salt & pepper"`) {
		t.Errorf("tools/call = %s", r.Result)
	}

	// A tool that fails, or bad params, is a result, not a JSON-RPC error.
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_card","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"no_such_tool"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_card","arguments":"nope"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call"}`,
	} {
		r = decodeReply(t, post(h, body))
		if err := json.Unmarshal(r.Result, &result); err != nil || r.Error != nil || !result.IsError || len(result.Content) != 1 {
			t.Errorf("%s -> result %s, error %+v", body, r.Result, r.Error)
		}
	}
}

func TestTheRestOfTheProtocol(t *testing.T) {
	f := newFixture(t)
	h := served(f)

	if r := decodeReply(t, post(h, `{"jsonrpc":"2.0","id":7,"method":"ping"}`)); string(r.Result) != "{}" || r.Error != nil {
		t.Errorf("ping = %s, %+v", r.Result, r.Error)
	}
	if r := decodeReply(t, post(h, `{"jsonrpc":"2.0","id":7,"method":"resources/list"}`)); r.Error == nil || r.Error.Code != errMethodNotFound {
		t.Errorf("an unknown method = %+v, want -32601", r.Error)
	}
	if r := decodeReply(t, post(h, `{`)); r.Error == nil || r.Error.Code != errParse {
		t.Errorf("not JSON = %+v, want -32700", r.Error)
	}
	if r := decodeReply(t, post(h, "  ")); r.Error == nil || r.Error.Code != errInvalidRequest {
		t.Errorf("an empty body = %+v, want -32600", r.Error)
	}
	if r := decodeReply(t, post(h, strings.Repeat(" ", maxBody+1))); r.Error == nil || r.Error.Code != errParse {
		t.Errorf("a body over the limit = %+v, want -32700", r.Error)
	}

	// A notification has no id and gets no answer.
	if rec := post(h, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
		t.Errorf("a notification: status %d, body %q", rec.Code, rec.Body)
	}

	// A batch answers each call, in order, and no notification.
	rec := post(h, `[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","id":"b","method":"nope"}]`)
	var batch []reply
	if err := json.Unmarshal(rec.Body.Bytes(), &batch); err != nil || len(batch) != 2 {
		t.Fatalf("batch = %s (%v)", rec.Body, err)
	}
	if string(batch[0].ID) != "1" || batch[0].Error != nil || string(batch[1].ID) != `"b"` || batch[1].Error == nil {
		t.Errorf("batch = %s", rec.Body)
	}
	if rec := post(h, `[{"jsonrpc":"2.0","method":"notifications/initialized"}]`); rec.Code != http.StatusAccepted {
		t.Errorf("a batch of notifications: status %d", rec.Code)
	}
	if r := decodeReply(t, post(h, `[{]`)); r.Error == nil || r.Error.Code != errParse {
		t.Errorf("a broken batch = %+v", r.Error)
	}
}

func TestMethodsAndMissingVaults(t *testing.T) {
	f := newFixture(t)
	h := served(f)
	do := func(h http.Handler, method string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, "/mcp", nil))
		return rec
	}
	if rec := do(h, http.MethodDelete); rec.Code != http.StatusNoContent {
		t.Errorf("DELETE: status %d, want 204", rec.Code)
	}
	// No stream is ever started from this side.
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		if rec := do(h, method); rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST, DELETE" {
			t.Errorf("%s: status %d, Allow %q", method, rec.Code, rec.Header().Get("Allow"))
		}
	}

	for kind, want := range map[core.ErrorCode]int{
		core.ErrNotFound:    http.StatusNotFound,
		core.ErrUnavailable: http.StatusNotFound, // turned off: not there, to an assistant
		core.ErrInternal:    http.StatusInternalServerError,
	} {
		gone := Handler(func(*http.Request) (*app.Tools, error) { return nil, core.Errorf(kind, "secret detail") }, "")
		rec := post(gone, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
		if rec.Code != want || strings.Contains(rec.Body.String(), "secret detail") {
			t.Errorf("%s: status %d, body %q; want %d and no detail", kind, rec.Code, rec.Body, want)
		}
	}
}
