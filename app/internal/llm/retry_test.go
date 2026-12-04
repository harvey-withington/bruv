package llm

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestRetryDelay(t *testing.T) {
	limited := func(wait time.Duration) error {
		return &Error{Provider: Anthropic, Kind: ErrRateLimit, Status: 429, RetryAfter: wait, Message: "slow down"}
	}
	cases := []struct {
		name        string
		err         error
		backoffMins int
		retry       int
		want        time.Duration
	}{
		{"any other failure waits the backoff times the retry", errors.New("the card is gone"), 10, 3, 30 * time.Minute},
		{"with no backoff set, five minutes", errors.New("boom"), 0, 2, 10 * time.Minute},
		{"a provider failure that isn't a limit is like any other", &Error{Kind: ErrAuth, Status: 401}, 4, 1, 4 * time.Minute},
		{"a rate limit waits as long as it was told, and a tenth", limited(2 * time.Minute), 10, 1, 2*time.Minute + 12*time.Second},
		{"with nothing said, fifteen minutes and a tenth", limited(0), 10, 1, 15*time.Minute + 90*time.Second},
		{"doubling with each retry", limited(0), 10, 3, 66 * time.Minute},
		{"up to two hours", limited(0), 10, 9, 132 * time.Minute},
		{"overloaded counts as a limit", &Error{Kind: ErrOverloaded, Status: 529}, 1, 2, 33 * time.Minute},
		{"a wrapped limit is still one", fmt.Errorf("the run failed: %w", limited(time.Minute)), 1, 1, 66 * time.Second},
		{"a limit known only by its words", errors.New("upstream said: 429 Too Many Requests"), 1, 1, 15*time.Minute + 90*time.Second},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantEqual(t, "delay", RetryDelay(c.err, c.backoffMins, c.retry), c.want)
		})
	}
}

// A run records its error as text; the delay worked out from the text is
// the one worked out from the error.
func TestRetryDelayFromARecordedError(t *testing.T) {
	for _, err := range []error{
		&Error{Provider: Anthropic, Kind: ErrRateLimit, Status: 429, RetryAfter: 90 * time.Second, Message: "slow down"},
		&Error{Provider: OpenAI, Kind: ErrRateLimit, Status: 429, Message: "Rate limit reached"},
		&Error{Provider: Anthropic, Kind: ErrOverloaded, Status: 529, Message: "Overloaded"},
		&Error{Provider: Ollama, Kind: ErrServer, Status: 500, Message: "runner died"},
	} {
		for retry := 1; retry <= 3; retry++ {
			wantEqual(t, err.Error(), RetryDelayForText(err.Error(), 7, retry), RetryDelay(err, 7, retry))
		}
	}
	wantEqual(t, "a hint that isn't a duration", retryAfterInText("rate limit (HTTP 429, retry after a while): x"), 0)
	wantEqual(t, "no hint", retryAfterInText("rate limit (HTTP 429): x"), 0)
}

// noWait is a Sleep that records how long it was asked to wait.
type noWait struct{ waits []time.Duration }

func (n *noWait) sleep(_ context.Context, wait time.Duration) error {
	n.waits = append(n.waits, wait)
	return nil
}

// Each adapter's own way of saying "try again" is one Retrying acts on.
func TestRetryingTriesAgainForEachProvider(t *testing.T) {
	cases := []struct {
		kind    ProviderKind
		baseURL string
		first   reply
		then    reply
		waited  time.Duration
	}{
		{Anthropic, "", failure(529, `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`), stream(fixture(t, "anthropic_text.sse")), time.Second},
		{Anthropic, "", failure(429, `{"type":"error","error":{"type":"rate_limit_error","message":"slow"}}`, "Retry-After", "3"), stream(fixture(t, "anthropic_text.sse")), 3 * time.Second},
		{OpenAI, "", failure(429, `{"error":{"message":"Rate limit reached"}}`, "Retry-After", "2"), ok(fixture(t, "openai_text.json")), 2 * time.Second},
		{OpenAI, "", failure(500, `{"error":{"message":"The server had an error"}}`), ok(fixture(t, "openai_text.json")), time.Second},
		{OpenAICompatible, "http://localhost:1234/v1", reply{err: errors.New("connection reset by peer")}, ok(fixture(t, "openai_text.json")), time.Second},
		{Ollama, "", failure(503, `{"error":"server busy, please try again"}`), ok(fixture(t, "ollama_text.json")), time.Second},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s after %d", c.kind, c.first.status), func(t *testing.T) {
			api := provider(t, c.first, c.then)
			clock := &noWait{}
			p := Retrying(mustProvider(t, c.kind, "k", c.baseURL, Options{HTTP: api}),
				RetryPolicy{Attempts: 3, Base: time.Second, Max: time.Minute, Sleep: clock.sleep})

			resp, err := p.Complete(background, Request{Model: "m"})
			if err != nil {
				t.Fatal(err)
			}
			wantEqual(t, "content", resp.Content, "Hello, board keeper.")
			wantEqual(t, "requests", len(api.sent), 2)
			wantEqual(t, "waits", clock.waits, []time.Duration{c.waited})
			wantEqual(t, "kind", p.Kind(), c.kind)
		})
	}
}

func TestRetryingGivesUp(t *testing.T) {
	busy := failure(500, `{"error":{"message":"The server had an error"}}`)
	policy := func(clock *noWait) RetryPolicy {
		return RetryPolicy{Attempts: 3, Base: time.Second, Max: 10 * time.Second, Sleep: clock.sleep}
	}

	t.Run("after its attempts, waiting twice as long each time", func(t *testing.T) {
		api, clock := provider(t, busy), &noWait{}
		_, err := Retrying(mustProvider(t, OpenAI, "k", "", Options{HTTP: api}), policy(clock)).Complete(background, Request{Model: "m"})
		wantFailure(t, err, ErrServer)
		wantEqual(t, "requests", len(api.sent), 3)
		wantEqual(t, "waits", clock.waits, []time.Duration{time.Second, 2 * time.Second})
	})

	t.Run("at once on a failure that won't pass", func(t *testing.T) {
		api, clock := provider(t, failure(401, `{"error":{"message":"Incorrect API key provided"}}`)), &noWait{}
		_, err := Retrying(mustProvider(t, OpenAI, "k", "", Options{HTTP: api}), policy(clock)).Complete(background, Request{Model: "m"})
		wantFailure(t, err, ErrAuth)
		wantEqual(t, "requests", len(api.sent), 1)
	})

	t.Run("at once when asked to wait longer than is worth it", func(t *testing.T) {
		api, clock := provider(t, failure(429, `{"error":{"message":"Rate limit reached"}}`, "Retry-After", "600")), &noWait{}
		_, err := Retrying(mustProvider(t, OpenAI, "k", "", Options{HTTP: api}), policy(clock)).Complete(background, Request{Model: "m"})
		failed := wantFailure(t, err, ErrRateLimit)
		wantEqual(t, "retry after", failed.RetryAfter, 10*time.Minute)
		wantEqual(t, "requests", len(api.sent), 1)
		wantEqual(t, "waits", len(clock.waits), 0)
	})

	t.Run("when the wait itself is stopped", func(t *testing.T) {
		api := provider(t, busy)
		stop := func(context.Context, time.Duration) error { return context.Canceled }
		_, err := Retrying(mustProvider(t, OpenAI, "k", "", Options{HTTP: api}),
			RetryPolicy{Attempts: 3, Base: time.Second, Sleep: stop}).Complete(background, Request{Model: "m"})
		wantFailure(t, err, ErrServer)
		wantEqual(t, "requests", len(api.sent), 1)
	})

	t.Run("once part of a reply has been heard", func(t *testing.T) {
		// A stream that delivers text and then breaks off.
		broken := `data: {"type":"message_start","message":{"model":"m","usage":{"input_tokens":1}}}` + "\n\n" +
			`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n" +
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}` + "\n\n"
		api, clock := provider(t, stream(broken)), &noWait{}
		heard := ""
		_, err := Retrying(mustProvider(t, Anthropic, "k", "", Options{HTTP: api}), policy(clock)).
			Complete(background, Request{Model: "m", OnDelta: func(d Delta) { heard += d.Text }})
		wantFailure(t, err, ErrNetwork)
		wantEqual(t, "requests", len(api.sent), 1)
		wantEqual(t, "heard", heard, "Hello")
	})
}

func TestAPolicyOfOneAttemptIsNoRetrying(t *testing.T) {
	p := mustProvider(t, Ollama, "", "", Options{})
	if Retrying(p, RetryPolicy{Attempts: 1}) != p {
		t.Error("a provider that never retries was wrapped anyway")
	}
}
