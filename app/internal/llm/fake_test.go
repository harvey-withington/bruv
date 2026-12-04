package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// reply is one answer a fake provider gives.
type reply struct {
	status int
	header map[string]string
	body   string
	err    error // returned in place of an answer
}

func ok(body string) reply { return reply{status: http.StatusOK, body: body} }

func stream(body string) reply {
	return reply{status: http.StatusOK, header: map[string]string{"Content-Type": "text/event-stream; charset=utf-8"}, body: body}
}

func failure(status int, body string, header ...string) reply {
	r := reply{status: status, body: body, header: map[string]string{}}
	for i := 0; i+1 < len(header); i += 2 {
		r.header[header[i]] = header[i+1]
	}
	return r
}

// sent is one request a fake provider received.
type sent struct {
	method string
	url    string
	header http.Header
	// body is the request's JSON, decoded; nil when it had none.
	body map[string]any
}

// fakeDoer answers for a provider: its replies in order, the last one
// again once they run out.
type fakeDoer struct {
	t       *testing.T
	replies []reply
	sent    []sent
}

func provider(t *testing.T, replies ...reply) *fakeDoer {
	t.Helper()
	return &fakeDoer{t: t, replies: replies}
}

func (f *fakeDoer) Do(req *http.Request) (*http.Response, error) {
	f.t.Helper()
	got := sent{method: req.Method, url: req.URL.String(), header: req.Header.Clone()}
	if req.Body != nil {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			f.t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &got.body); err != nil {
			f.t.Fatalf("the request body isn't JSON: %v\n%s", err, raw)
		}
	}
	f.sent = append(f.sent, got)
	if len(f.replies) == 0 {
		f.t.Fatalf("an unexpected request: %s %s", got.method, got.url)
	}
	next := f.replies[min(len(f.sent), len(f.replies))-1]
	if next.err != nil {
		return nil, next.err
	}
	resp := &http.Response{StatusCode: next.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(next.body)), Request: req}
	for name, value := range next.header {
		resp.Header.Set(name, value)
	}
	return resp, nil
}

// only is the one request made.
func (f *fakeDoer) only() sent {
	f.t.Helper()
	if len(f.sent) != 1 {
		f.t.Fatalf("%d requests were made, want 1", len(f.sent))
	}
	return f.sent[0]
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// jsonOf is v as JSON decodes it, for comparing with a request body.
func jsonOf(t *testing.T, text string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("the expectation isn't JSON: %v\n%s", err, text)
	}
	return v
}

// wantJSON fails unless got is the JSON in want.
func wantJSON(t *testing.T, what string, got any, want string) {
	t.Helper()
	if expected := jsonOf(t, want); !reflect.DeepEqual(got, expected) {
		encoded, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("%s =\n%s\nwant\n%s", what, encoded, want)
	}
}

func wantEqual[T any](t *testing.T, what string, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %+v, want %+v", what, got, want)
	}
}

// wantFailure fails unless err is a provider failure of the given kind.
func wantFailure(t *testing.T, err error, kind ErrorKind) *Error {
	t.Helper()
	failed := AsError(err)
	if failed == nil || failed.Kind != kind {
		t.Fatalf("error = %v, want a provider failure of kind %s", err, kind)
	}
	return failed
}

func mustProvider(t *testing.T, kind ProviderKind, key, baseURL string, opts Options) Provider {
	t.Helper()
	p, err := NewProvider(kind, key, baseURL, opts)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A conversation that has used a tool: what every adapter has to shape.
var toolConversation = Request{
	System: "You keep a board.",
	Model:  "the-model",
	Messages: []Message{
		{Role: RoleUser, Content: "Retitle the card."},
		{Role: RoleAssistant, Content: "On it.", ToolCalls: []ToolCall{
			{ID: "call_1", Name: "set_card_title", Arguments: map[string]any{"title": "New"}},
			{ID: "call_2", Name: "list_card_types"},
		}},
		{Role: RoleTool, ToolCallID: "call_1", Content: "done"},
		{Role: RoleTool, ToolCallID: "call_2", Content: "note, task"},
		{Role: RoleUser, Content: "Thanks."},
	},
	Tools: []ToolDef{{
		Name:        "set_card_title",
		Description: "Rename a card.",
		Parameters:  map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}}},
	}},
}

var background = context.Background()
