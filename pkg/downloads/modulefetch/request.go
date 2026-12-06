package modulefetch

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/pkg/errors"
)

const (
	maxAttempts    = 3
	initialBackoff = 1 * time.Second
)

// get issues a GET and retries what may pass: connection errors, HTTP 429
// and 5xx, with a doubling pause. A 404 is a *NotFoundError, the one answer
// that proves nothing is published at the URL; any other 4xx and a cancelled
// context return at once.
func (f *Fetcher) get(ctx context.Context, url string) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			backoff := initialBackoff * time.Duration(1<<uint(attempt-1))
			f.logf("Download attempt %d/%d for %s (retrying in %s)", attempt+1, maxAttempts, url, backoff)
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("download cancelled: %w", ctx.Err())
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, errors.Wrap(err, "failed to create HTTP request")
		}
		req.Header.Set("User-Agent", f.UserAgent)

		resp, err := f.Client.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, fmt.Errorf("download cancelled: %w", ctx.Err())
			}
			continue
		}
		if resp.StatusCode == http.StatusOK {
			return resp, nil
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			return nil, &NotFoundError{URL: url}
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = errors.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
			continue
		}
		return nil, errors.Errorf("download failed with HTTP %d: %s (url: %s)", resp.StatusCode, resp.Status, url)
	}
	return nil, errors.Wrapf(lastErr, "download failed after %d attempts for %s", maxAttempts, url)
}
