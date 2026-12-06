package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"runtime/debug"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

// JSON-RPC 2.0 over POST, dispatched by reflection to the exported methods
// of an API type from internal/app. Those types carry nothing but the
// contract, so the type is the allowlist. Params are positional, in the
// method's own order; a leading context.Context is supplied here.

type rpcRequest struct {
	JSONRPC string            `json:"jsonrpc"`
	Method  string            `json:"method"`
	Params  []json.RawMessage `json:"params,omitempty"`
	ID      json.RawMessage   `json:"id,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  any             `json:"result"`
	Error   *rpcError       `json:"error,omitempty"`
	ID      json.RawMessage `json:"id"`
}

type rpcError struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    *rpcErrorData `json:"data,omitempty"`
}

// rpcErrorData carries the app's own error kind beside JSON-RPC's number.
type rpcErrorData struct {
	Code core.ErrorCode `json:"code"`
}

// Error codes: JSON-RPC's own, and one for a method that ran and failed.
const (
	errParse          = -32700
	errInvalidRequest = -32600
	errMethodNotFound = -32601
	errInvalidParams  = -32602
	errApp            = -32000
)

// maxRPCBody caps a request: a card with pasted images still fits.
const maxRPCBody = 16 << 20

var (
	errorType   = reflect.TypeFor[error]()
	contextType = reflect.TypeFor[context.Context]()
)

// rpcHandler serves JSON-RPC calls to the exported methods of the API
// type that resolve picks for the request.
func rpcHandler(resolve func(*http.Request) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		// A body that trickles in is cut off rather than waited on; the
		// call itself may then take as long as it needs.
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(bodyTime))
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRPCBody)).Decode(&req)
		_ = rc.SetReadDeadline(time.Time{})
		if err != nil {
			writeRPC(w, rpcResponse{Error: &rpcError{Code: errParse, Message: "the request isn't valid JSON"}})
			return
		}
		if req.JSONRPC != "2.0" || req.Method == "" {
			writeRPC(w, rpcResponse{ID: req.ID, Error: &rpcError{Code: errInvalidRequest, Message: "the request isn't a JSON-RPC 2.0 call"}})
			return
		}
		target, err := resolve(r)
		if err != nil {
			writeRPC(w, rpcResponse{ID: req.ID, Error: appError(err)})
			return
		}
		result, rpcErr := dispatch(r.Context(), target, req.Method, req.Params)
		writeRPC(w, rpcResponse{ID: req.ID, Result: result, Error: rpcErr})
	})
}

func writeRPC(w http.ResponseWriter, resp rpcResponse) {
	resp.JSONRPC = "2.0"
	if resp.ID == nil {
		resp.ID = json.RawMessage("null")
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("rpc: writing the response", "err", err)
	}
}

// dispatch calls the named method on target with the positional params.
func dispatch(ctx context.Context, target any, method string, raw []json.RawMessage) (result any, rpcErr *rpcError) {
	fn := reflect.ValueOf(target).MethodByName(method)
	if !fn.IsValid() {
		return nil, &rpcError{Code: errMethodNotFound, Message: "this BRUV doesn't offer " + method, Data: &rpcErrorData{Code: core.ErrUnsupported}}
	}
	ft := fn.Type()
	first := 0
	args := make([]reflect.Value, 0, ft.NumIn())
	if ft.NumIn() > 0 && ft.In(0) == contextType {
		first = 1
		args = append(args, reflect.ValueOf(ctx))
	}
	if want := ft.NumIn() - first; len(raw) != want {
		return nil, &rpcError{Code: errInvalidParams, Message: fmt.Sprintf("%s takes %d arguments, got %d", method, want, len(raw))}
	}
	for i, p := range raw {
		arg := reflect.New(ft.In(first + i))
		if err := json.Unmarshal(p, arg.Interface()); err != nil {
			return nil, &rpcError{Code: errInvalidParams, Message: fmt.Sprintf("%s: argument %d isn't what it expects", method, i+1)}
		}
		args = append(args, arg.Elem())
	}

	// A panic in one call must not take the server down with it.
	defer func() {
		if p := recover(); p != nil {
			slog.Error("rpc: panic", "method", method, "panic", p, "stack", string(debug.Stack()))
			result, rpcErr = nil, appError(core.Errorf(core.ErrInternal, "%s hit a problem inside BRUV", method))
		}
	}()

	out := fn.Call(args)
	if n := len(out); n > 0 && ft.Out(n-1) == errorType {
		if err, _ := out[n-1].Interface().(error); err != nil {
			if core.CodeOf(err) == core.ErrInternal {
				slog.Error("rpc: call failed", "method", method, "err", err)
			}
			return nil, appError(err)
		}
		out = out[:n-1]
	}
	if len(out) == 0 {
		return nil, nil
	}
	return listNotNull(out[0]), nil
}

// listNotNull is a call's result as it goes out. The contract types a
// list as a list and a map as a map, never null, so one that is nil in
// Go (nothing to list) goes out empty.
func listNotNull(result reflect.Value) any {
	switch result.Kind() {
	case reflect.Slice:
		if result.IsNil() {
			return reflect.MakeSlice(result.Type(), 0, 0).Interface()
		}
	case reflect.Map:
		if result.IsNil() {
			return reflect.MakeMap(result.Type()).Interface()
		}
	}
	return result.Interface()
}

func appError(err error) *rpcError {
	return &rpcError{Code: errApp, Message: err.Error(), Data: &rpcErrorData{Code: core.CodeOf(err)}}
}
