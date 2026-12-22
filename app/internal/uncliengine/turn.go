package uncliengine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// A turn run with no chat open: a card's agent on a CLI. It is a session
// of its own, made, asked once and deleted, through the same calls the
// page makes (UNCLI's RPC, in process). It runs unattended, so anything
// that would wait for the user is declined, with a note to the model.

// Turn is one question for a CLI, answered with no page open.
type Turn struct {
	// Provider is the CLI (claude, …); Model its model, "" for the
	// CLI's own.
	Provider string
	Model    string
	// Meta says what the session is for, as a chat's does
	// (AgentMeta), so its board tools can be found.
	Meta  string
	Title string
	// Prompt is the whole question: there is no system prompt of its own.
	Prompt string
}

// TurnResult is how the turn ended.
type TurnResult struct {
	Answer string
	// Failed is the CLI's or UNCLI's word on why the turn didn't finish;
	// "" when it did.
	Failed       string
	Model        string
	InputTokens  int
	OutputTokens int
	// CostUSD is what the CLI said the turn cost; 0 when it doesn't say.
	CostUSD float64
}

// turnCheck is how often a turn's page is looked at besides when UNCLI
// says the session went idle, so a missed word can't leave it waiting.
var turnCheck = 5 * time.Second

// Page statuses (UNCLI's store.Page.Status).
const (
	pageOpen        = "open"
	pageDone        = "done"
	pageInterrupted = "interrupted"
)

// idlers are the turns waiting for their session to go idle.
type idlers struct {
	mu   sync.Mutex
	wait map[string]chan struct{}
}

func (i *idlers) add(session string) chan struct{} {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.wait == nil {
		i.wait = map[string]chan struct{}{}
	}
	ch := make(chan struct{}, 1)
	i.wait[session] = ch
	return ch
}

func (i *idlers) remove(session string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.wait, session)
}

// idle is UNCLI's word that a session's turn ended.
func (i *idlers) idle(session string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if ch, ok := i.wait[session]; ok {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// RunTurn asks a CLI one question in a session of its own and waits for
// the answer, until ctx ends (the turn is then stopped). The session is
// deleted after.
func (e *Engine) RunTurn(ctx context.Context, t Turn) (TurnResult, error) {
	if e == nil || e.core == nil {
		return TurnResult{}, errors.New("BRUV's UNCLI isn't running")
	}
	var created struct {
		Session struct {
			ID string `json:"id"`
		} `json:"session"`
	}
	opts := map[string]string{"meta": t.Meta, "title": t.Title}
	if err := e.call(&created, "CreateSessionWith", "chat", "", t.Model, "", t.Provider, []string{}, opts); err != nil {
		return TurnResult{}, fmt.Errorf("couldn't start a session on the CLI: %w", err)
	}
	id := created.Session.ID
	defer func() { _ = e.call(nil, "Delete", id) }()
	if err := e.call(nil, "SetUnattended", id, true); err != nil {
		return TurnResult{}, err
	}
	idle := e.idlers.add(id)
	defer e.idlers.remove(id)
	if err := e.call(nil, "Send", id, t.Prompt, []any{}); err != nil {
		return TurnResult{}, fmt.Errorf("couldn't ask the CLI: %w", err)
	}
	tick := time.NewTicker(turnCheck)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = e.call(nil, "Interrupt", id)
			return TurnResult{}, ctx.Err()
		case <-idle:
		case <-tick.C:
		}
		if result, done, err := e.ended(id); err != nil || done {
			return result, err
		}
	}
}

// page is the part of UNCLI's store.Page a turn's result is read from.
type page struct {
	AnswerMD     string  `json:"answerMd"`
	Status       string  `json:"status"`
	Error        string  `json:"error"`
	Model        string  `json:"model"`
	InputTokens  int     `json:"inputTokens"`
	OutputTokens int     `json:"outputTokens"`
	CostUSD      float64 `json:"costUsd"`
	Origin       string  `json:"origin"`
}

// ended reads the session's question's page: done once it isn't open.
func (e *Engine) ended(session string) (TurnResult, bool, error) {
	var pages []page
	if err := e.call(&pages, "Pages", session); err != nil {
		return TurnResult{}, false, err
	}
	var asked *page
	for i := range pages {
		if pages[i].Origin == "" { // the question's, not one the CLI carried on with
			asked = &pages[i]
		}
	}
	if asked == nil || asked.Status == pageOpen {
		return TurnResult{}, false, nil
	}
	result := TurnResult{Answer: asked.AnswerMD, Model: asked.Model, InputTokens: asked.InputTokens, OutputTokens: asked.OutputTokens, CostUSD: asked.CostUSD}
	switch asked.Status {
	case pageDone:
	case pageInterrupted:
		result.Failed = "the CLI's turn was stopped"
	default:
		result.Failed = firstOf(asked.Error, "the CLI's turn failed")
	}
	return result, true, nil
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// call is one of UNCLI's RPC methods, in process: what the page calls.
func (e *Engine) call(out any, method string, params ...any) error {
	if params == nil {
		params = []any{}
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return err
	}
	req := httptest.NewRequest(http.MethodPost, "/rpc", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.core.Handler().ServeHTTP(rec, req)
	var res struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		return fmt.Errorf("%s: UNCLI answered %d: %s", method, rec.Code, bytes.TrimSpace(rec.Body.Bytes()))
	}
	if res.Error != nil {
		return errors.New(res.Error.Message)
	}
	if out != nil && len(res.Result) > 0 {
		return json.Unmarshal(res.Result, out)
	}
	return nil
}
