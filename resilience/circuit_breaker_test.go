package resilience

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreakerTripsAndRecovers(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name: "test", MinRequests: 2, FailureRatio: 0.5,
		MaxRequests: 1, Timeout: 10 * time.Millisecond,
	})
	failure := errors.New("upstream unavailable")
	for range 2 {
		if err := cb.ExecuteVoid(func() error { return failure }); !errors.Is(err, failure) {
			t.Fatalf("expected upstream error, got %v", err)
		}
	}
	if cb.State() != StateOpen {
		t.Fatalf("expected open breaker, got %s", cb.State())
	}
	if err := cb.ExecuteVoid(func() error { return nil }); !errors.Is(err, ErrOpenState) {
		t.Fatalf("expected open-state rejection, got %v", err)
	}
	time.Sleep(15 * time.Millisecond)
	if err := cb.ExecuteVoid(func() error { return nil }); err != nil {
		t.Fatalf("half-open probe failed: %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected closed breaker after successful probe, got %s", cb.State())
	}
}

func TestRetryPolicyOnlyRetriesSafeMethods(t *testing.T) {
	for _, tc := range []struct {
		method string
		want   bool
	}{{"GET", true}, {"HEAD", true}, {"OPTIONS", true}, {"POST", false}, {"PUT", false}, {"DELETE", false}} {
		t.Run(tc.method, func(t *testing.T) {
			req, err := NewRequestWithContext(t.Context(), tc.method, "https://provider.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			shouldRetry, err := retryPolicy(req.Context(), nil, errors.New("network error"))
			if err != nil || shouldRetry != tc.want {
				t.Fatalf("retry policy = (%v, %v), want (%v, nil)", shouldRetry, err, tc.want)
			}
		})
	}
}

func TestFullJitterBackoffIsCapped(t *testing.T) {
	minWait, maxWait := 100*time.Millisecond, time.Second
	for attempt := 0; attempt < 20; attempt++ {
		delay := fullJitterBackoff(minWait, maxWait, attempt, nil)
		if delay < 0 || delay > maxWait {
			t.Fatalf("backoff %s is outside [0,%s]", delay, maxWait)
		}
	}
}
