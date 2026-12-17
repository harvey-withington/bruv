// Package mcp is BRUV as a Model Context Protocol server: one vault, as
// tools an outside assistant (Claude and the like) can call.
//
//   - Streamable HTTP, answered in the response: one JSON-RPC message, or
//     a batch, per POST. The server never starts a stream of its own, so a
//     GET is refused.
//   - Tools only: no resources, prompts or sampling.
//   - One server per vault. Which vault is the caller's business (the
//     route's); no tool takes a vault, so an assistant cannot write to the
//     wrong one.
//   - Who may call is the caller's business too: the handler expects to be
//     mounted behind the transport's own authentication.
//
// This is the server. BRUV calling other MCP servers for a model is a
// different thing, and not in this package.
package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/core"
)

// maxBody caps one POST. A card and a handful of blocks is small; the
// largest thing sent is an attachment (see maxAttachmentBytes).
const maxBody = 5 << 20

// bodyTime is the longest a request's body may take to arrive.
const bodyTime = 60 * time.Second

// sessionHeader carries the session id a client is given on initialize.
// No state is kept under it.
const sessionHeader = "Mcp-Session-Id"

// Handler serves the MCP endpoint of the vault resolve picks for each
// request. version is what the server says it is on initialize.
func Handler(resolve func(*http.Request) (*app.Tools, error), version string) http.Handler {
	return newHandler(func(r *http.Request) (endpoint, error) {
		vault, err := resolve(r)
		if err != nil {
			return nil, err
		}
		return vaultEndpoint{vault}, nil
	}, version)
}

func newHandler(resolve func(*http.Request) (endpoint, error), version string) http.Handler {
	if version == "" {
		version = "dev"
	}
	return &handler{resolve: resolve, version: version}
}

// endpoint is what one MCP endpoint serves: a whole vault's tools, or
// one chat's (chat_endpoint.go).
type endpoint interface {
	// serverName names the server on initialize.
	serverName() string
	instructions() string
	tools() []Tool
	call(name string, arguments map[string]any) Result
	// extra answers a method of BRUV's own, beside MCP's; false when the
	// endpoint has no such method.
	extra(method string, params json.RawMessage) (any, bool)
}

// vaultEndpoint is the whole vault, for an outside assistant.
type vaultEndpoint struct{ vault *app.Tools }

func (v vaultEndpoint) serverName() string   { return v.vault.VaultName() }
func (v vaultEndpoint) instructions() string { return Instructions(v.vault.VaultName()) }
func (v vaultEndpoint) tools() []Tool        { return Definitions(v.vault) }
func (v vaultEndpoint) call(name string, arguments map[string]any) Result {
	return Call(v.vault, name, arguments)
}
func (v vaultEndpoint) extra(string, json.RawMessage) (any, bool) { return nil, false }

type handler struct {
	resolve func(*http.Request) (endpoint, error)
	version string
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Expose-Headers", sessionHeader)
	vault, err := h.resolve(r)
	if err != nil {
		// A vault that is turned off is, to an assistant, not there.
		status := http.StatusInternalServerError
		switch core.CodeOf(err) {
		case core.ErrNotFound, core.ErrUnavailable:
			status = http.StatusNotFound
		case core.ErrInvalid:
			status = http.StatusBadRequest
		default:
			slog.Error("mcp: opening the vault", "err", err)
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	switch r.Method {
	case http.MethodPost:
	case http.MethodDelete:
		// The end of a session, of which nothing was kept.
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		w.Header().Set("Allow", "POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(bodyTime))
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	_ = rc.SetReadDeadline(time.Time{})
	if err != nil {
		writeJSON(w, failure(nil, errParse, "the request couldn't be read, or is over 5 MB"))
		return
	}
	body := bytes.TrimSpace(raw)
	switch {
	case len(body) == 0:
		writeJSON(w, failure(nil, errInvalidRequest, "empty request body"))
	case body[0] == '[':
		h.serveBatch(w, vault, body)
	default:
		var req request
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, failure(nil, errParse, "the request isn't valid JSON"))
			return
		}
		if req.Method == "initialize" {
			w.Header().Set(sessionHeader, uuid.NewString())
		}
		if resp := h.dispatch(vault, req); resp != nil {
			writeJSON(w, resp)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}
}

// serveBatch answers an array of messages with an array of responses.
// Notifications get none, so a batch of only those is just accepted.
func (h *handler) serveBatch(w http.ResponseWriter, vault endpoint, body []byte) {
	var reqs []request
	if err := json.Unmarshal(body, &reqs); err != nil {
		writeJSON(w, failure(nil, errParse, "the request isn't valid JSON"))
		return
	}
	out := make([]*response, 0, len(reqs))
	for _, req := range reqs {
		if resp := h.dispatch(vault, req); resp != nil {
			out = append(out, resp)
		}
	}
	if len(out) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	writeJSON(w, out)
}

// dispatch answers one message; nil for a notification, which has no id
// and gets no answer.
func (h *handler) dispatch(vault endpoint, req request) *response {
	if len(req.ID) == 0 {
		return nil
	}
	resp := &response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = h.initialize(vault, req.Params)
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": vault.tools()}
	case "tools/call":
		resp.Result = callParams(vault, req.Params)
	default:
		if result, ok := vault.extra(req.Method, req.Params); ok {
			resp.Result = result
			break
		}
		resp.Error = &rpcError{Code: errMethodNotFound, Message: "method not found: " + req.Method}
	}
	return resp
}

// initialize is the handshake's reply: the protocol revision the client
// asked for if this server speaks it, and the vault's name, so someone
// with several BRUV connectors can tell them apart.
func (h *handler) initialize(vault endpoint, params json.RawMessage) map[string]any {
	var asked struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &asked)
	version := protocolVersion
	if slices.Contains(protocolVersions, asked.ProtocolVersion) {
		version = asked.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "BRUV — " + vault.serverName(), "version": h.version},
		"instructions":    vault.instructions(),
	}
}

// callParams runs the tool a tools/call names. Params that can't be read
// are the model's to fix, so they come back as a failed result.
func callParams(vault endpoint, params json.RawMessage) Result {
	var p struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return textResult("invalid tools/call params: "+err.Error(), true)
		}
	}
	return vault.call(p.Name, p.Arguments)
}

// Call runs one tool on a vault. A tool that fails, or that isn't there,
// answers with IsError and the reason as text.
//
// This is the one door every call comes through, so it is where a chat
// whose changes are reviewed first would stage a write instead of making
// it (see IsWrite).
func Call(vault *app.Tools, name string, arguments map[string]any) (result Result) {
	t, ok := registry[name]
	if !ok {
		return textResult("unknown tool: "+name, true)
	}
	// A panic in one call must not take the server down with it.
	defer func() {
		if p := recover(); p != nil {
			slog.Error("mcp: panic", "tool", name, "panic", p, "stack", string(debug.Stack()))
			result = textResult("error: "+name+" hit a problem inside BRUV", true)
		}
	}()
	out, err := t.run(vault, args(arguments))
	if err != nil {
		return textResult("error: "+err.Error(), true)
	}
	if rich, ok := out.(Result); ok {
		return rich
	}
	text, err := prettyJSON(out)
	if err != nil {
		return textResult("error: "+err.Error(), true)
	}
	return textResult(text, false)
}

// prettyJSON is v as indented JSON. HTML escaping is off: "&" stays "&"
// rather than "&", which models copy back into card text.
func prettyJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return string(bytes.TrimSuffix(buf.Bytes(), []byte("\n"))), nil
}

func failure(id json.RawMessage, code int, message string) *response {
	return &response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("mcp: writing the response", "err", err)
	}
}
