package verify

import (
	"context"
	"errors"
	"net/http"
	"time"

	"google.golang.org/api/googleapi"
)

// quotaRetry bounds retrying a call Google refused for a per-minute read
// quota (HTTP 429). Some APIs allow only a few reads a minute per project
// (the IAM v2 deny-policy API allows five), so a verifier probing while
// other lanes read the same API can be refused for a minute at a time.
type quotaRetry struct {
	// window is how long after the first call a refused call is retried.
	window time.Duration
	// first is the first wait; each next wait doubles, up to max.
	first, max time.Duration
	now        func() time.Time
	sleep      func(ctx context.Context, d time.Duration) error
}

var defaultQuotaRetry = quotaRetry{
	window: 2 * time.Minute,
	first:  5 * time.Second,
	max:    40 * time.Second,
	now:    time.Now,
	sleep:  sleepContext,
}

// retryOnQuota runs call until it succeeds, fails with anything other than
// HTTP 429, or the retry window has passed, and returns the last result.
func retryOnQuota[T any](ctx context.Context, call func() (T, error)) (T, error) {
	return retryOnQuotaWith(ctx, defaultQuotaRetry, call)
}

func retryOnQuotaWith[T any](ctx context.Context, q quotaRetry, call func() (T, error)) (T, error) {
	deadline := q.now().Add(q.window)
	wait := q.first
	for {
		result, err := call()
		if err == nil || !isQuotaRefusal(err) {
			return result, err
		}
		remaining := deadline.Sub(q.now())
		if remaining <= 0 {
			return result, err
		}
		if wait > remaining {
			wait = remaining
		}
		if q.sleep(ctx, wait) != nil {
			return result, err
		}
		if wait *= 2; wait > q.max {
			wait = q.max
		}
	}
}

func isQuotaRefusal(err error) bool {
	var apiErr *googleapi.Error
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusTooManyRequests
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
