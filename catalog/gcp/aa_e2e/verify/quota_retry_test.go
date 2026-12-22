package verify

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"google.golang.org/api/googleapi"
)

const quotaMessage = "Quota exceeded for quota metric 'Policy Read Requests' and limit 'Policy Read Requests per minute'"

// fakeClock is a quotaRetry whose sleeps advance its clock and are recorded.
func fakeClock() (quotaRetry, *[]time.Duration) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	elapsed := time.Duration(0)
	var slept []time.Duration
	q := defaultQuotaRetry
	q.now = func() time.Time { return start.Add(elapsed) }
	q.sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		elapsed += d
		return nil
	}
	return q, &slept
}

func quotaErr() error {
	return &googleapi.Error{Code: 429, Message: quotaMessage}
}

func TestRetryOnQuotaSucceedsAfterRefusals(t *testing.T) {
	q, slept := fakeClock()
	calls := 0
	got, err := retryOnQuotaWith(context.Background(), q, func() (string, error) {
		calls++
		if calls <= 2 {
			return "", quotaErr()
		}
		return "policy", nil
	})
	if err != nil || got != "policy" {
		t.Fatalf("got %q, %v; want policy, nil", got, err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
	if want := []time.Duration{5 * time.Second, 10 * time.Second}; !reflect.DeepEqual(*slept, want) {
		t.Fatalf("slept %v, want %v", *slept, want)
	}
}

func TestRetryOnQuotaGivesUpAfterWindow(t *testing.T) {
	q, slept := fakeClock()
	calls := 0
	_, err := retryOnQuotaWith(context.Background(), q, func() (string, error) {
		calls++
		return "", quotaErr()
	})
	if err == nil || !strings.Contains(err.Error(), quotaMessage) {
		t.Fatalf("err = %v, want the quota refusal", err)
	}
	var total time.Duration
	for _, d := range *slept {
		total += d
		if d > q.max {
			t.Fatalf("waited %s, above the cap %s", d, q.max)
		}
	}
	if total != q.window {
		t.Fatalf("waited %s in all, want the whole window %s", total, q.window)
	}
	if calls != len(*slept)+1 {
		t.Fatalf("calls = %d after %d waits, want one call after each wait and one before", calls, len(*slept))
	}
}

func TestRetryOnQuotaReturnsOtherErrorsAtOnce(t *testing.T) {
	q, slept := fakeClock()
	calls := 0
	_, err := retryOnQuotaWith(context.Background(), q, func() (string, error) {
		calls++
		return "", &googleapi.Error{Code: 404, Message: "not found"}
	})
	var apiErr *googleapi.Error
	if !errors.As(err, &apiErr) || apiErr.Code != 404 {
		t.Fatalf("err = %v, want the 404", err)
	}
	if calls != 1 || len(*slept) != 0 {
		t.Fatalf("calls = %d, waits = %d; want one call and no wait", calls, len(*slept))
	}
}
