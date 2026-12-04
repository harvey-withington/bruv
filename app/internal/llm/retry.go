package llm

import (
	"context"
	"strings"
	"time"
)

// Two kinds of retry live here. RetryDelay is the long one: how many
// minutes a scheduled run waits before it tries again. Retrying is the
// short one: a provider that tries a failed call again within a turn.
// BRUV 1.0 had only the first, and a chat there never retried.

const (
	defaultRetryBackoffMins = 5
	rateLimitFloor          = 15 * time.Minute
	rateLimitCeiling        = 2 * time.Hour
)

// RetryDelay is how long to wait before retry number retryCount (from 1)
// of a run that failed with err.
//
// A failure of any other kind waits backoffMins × retryCount: plain, and
// the user's to set. A rate limit ignores that and waits as long as the
// provider asked; when it didn't say, 15 minutes, doubling with each
// retry up to 2 hours. A tenth is added to either, so runs that were
// limited together don't all come back at the same instant.
func RetryDelay(err error, backoffMins, retryCount int) time.Duration {
	if failure := AsError(err); failure != nil {
		return retryDelay(IsRateLimit(err), failure.RetryAfter, backoffMins, retryCount)
	}
	if err == nil {
		return retryDelay(false, 0, backoffMins, retryCount)
	}
	return RetryDelayForText(err.Error(), backoffMins, retryCount)
}

// RetryDelayForText is RetryDelay for a failure that survives only as
// its text: a run's recorded error.
func RetryDelayForText(text string, backoffMins, retryCount int) time.Duration {
	return retryDelay(isRateLimitText(text), retryAfterInText(text), backoffMins, retryCount)
}

func retryDelay(rateLimited bool, hint time.Duration, backoffMins, retryCount int) time.Duration {
	if !rateLimited {
		if backoffMins <= 0 {
			backoffMins = defaultRetryBackoffMins
		}
		return time.Duration(backoffMins*max(retryCount, 1)) * time.Minute
	}
	if hint <= 0 {
		hint = rateLimitFloor
		for i := 1; i < retryCount && hint < rateLimitCeiling; i++ {
			hint *= 2
		}
		hint = min(hint, rateLimitCeiling)
	}
	return hint + hint/10
}

// isRateLimitText reports whether an error's text reads as a rate limit:
// what Error.Error writes, or a provider's own words passed along.
func isRateLimitText(text string) bool {
	lower := strings.ToLower(text)
	for _, sign := range []string{"rate limit", "http 429", "(429)", "too many requests"} {
		if strings.Contains(lower, sign) {
			return true
		}
	}
	return false
}

// retryAfterInText reads the "retry after 2m0s" Error.Error writes.
func retryAfterInText(text string) time.Duration {
	const marker = "retry after "
	at := strings.Index(strings.ToLower(text), marker)
	if at < 0 {
		return 0
	}
	tail := text[at+len(marker):]
	end := strings.IndexAny(tail, "),")
	if end < 0 {
		return 0
	}
	wait, err := time.ParseDuration(strings.TrimSpace(tail[:end]))
	if err != nil {
		return 0
	}
	return max(wait, 0)
}

// RetryPolicy says how a call is retried within a turn.
type RetryPolicy struct {
	// Attempts is how many times a call is made in all; 1 or less never
	// retries.
	Attempts int
	// Base is the wait before the first retry; it doubles with each.
	Base time.Duration
	// Max is the longest wait worth making. A provider that asks for
	// longer is not waited for: the failure is returned.
	Max time.Duration
	// Sleep waits, or returns early with the context's error; nil is the
	// real thing. Tests set one that doesn't wait.
	Sleep func(ctx context.Context, wait time.Duration) error
}

// DefaultRetryPolicy rides out a blip without making anyone wait long.
var DefaultRetryPolicy = RetryPolicy{Attempts: 3, Base: 2 * time.Second, Max: 30 * time.Second}

// Retrying is a provider that makes a failed call again when the failure
// may pass: a rate limit, an overloaded or failing provider, a network
// that dropped. It never retries a call that has already delivered part
// of a reply, which a listener would then hear twice.
func Retrying(provider Provider, policy RetryPolicy) Provider {
	if policy.Attempts <= 1 {
		return provider
	}
	if policy.Sleep == nil {
		policy.Sleep = sleep
	}
	return &retrying{Provider: provider, policy: policy}
}

type retrying struct {
	Provider
	policy RetryPolicy
}

func (r *retrying) Complete(ctx context.Context, req Request) (*Response, error) {
	delivered := false
	attempt := req
	attempt.OnDelta = func(delta Delta) {
		delivered = true
		if req.OnDelta != nil {
			req.OnDelta(delta)
		}
	}
	wait := r.policy.Base
	for made := 1; ; made++ {
		resp, err := r.Provider.Complete(ctx, attempt)
		failure := AsError(err)
		if err == nil || failure == nil || !failure.Retryable() || delivered || made >= r.policy.Attempts {
			return resp, err
		}
		pause := max(wait, failure.RetryAfter)
		if r.policy.Max > 0 && pause > r.policy.Max {
			return resp, err
		}
		if sleepErr := r.policy.Sleep(ctx, pause); sleepErr != nil {
			return resp, err
		}
		wait *= 2
	}
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
