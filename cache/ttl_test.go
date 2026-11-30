package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTTLLoader_HitExpiryAndRefresh(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	var mu sync.Mutex
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	loader := NewTTLLoader[string](30 * time.Second)
	loader.now = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}

	var calls atomic.Int32
	loadFn := func(_ context.Context) (string, error) {
		n := calls.Add(1)
		return "v" + string(rune('0'+n)), nil
	}

	v1, err := loader.GetOrLoad(context.Background(), loadFn)
	if err != nil || v1 != "v1" || calls.Load() != 1 {
		t.Fatalf("first load: got (%q, %v) calls=%d", v1, err, calls.Load())
	}

	advance(10 * time.Second)
	v2, err := loader.GetOrLoad(context.Background(), loadFn)
	if err != nil || v2 != "v1" || calls.Load() != 1 {
		t.Fatalf("cache hit: got (%q, %v) calls=%d", v2, err, calls.Load())
	}

	advance(25 * time.Second) // total 35s > 30s TTL
	if _, ok := loader.Peek(); ok {
		t.Fatal("expected Peek to return false after TTL expiry")
	}
	if stale, ok := loader.PeekStale(); !ok || stale != "v1" {
		t.Fatalf("expected PeekStale to return v1, got (%q, %v)", stale, ok)
	}

	v3, err := loader.GetOrLoad(context.Background(), loadFn)
	if err != nil || v3 != "v2" || calls.Load() != 2 {
		t.Fatalf("reload after expiry: got (%q, %v) calls=%d", v3, err, calls.Load())
	}

	// Refresh forces upstream call even within TTL.
	v4, err := loader.Refresh(context.Background(), loadFn)
	if err != nil || v4 != "v3" || calls.Load() != 3 {
		t.Fatalf("refresh: got (%q, %v) calls=%d", v4, err, calls.Load())
	}

	// Error must not overwrite previously cached value.
	advance(60 * time.Second)
	if _, err := loader.GetOrLoad(context.Background(), func(context.Context) (string, error) {
		return "", errors.New("upstream down")
	}); err == nil {
		t.Fatal("expected error from failing loader")
	}
	if stale, ok := loader.PeekStale(); !ok || stale != "v3" {
		t.Fatalf("expected prior value v3 preserved after failed load, got (%q, %v)", stale, ok)
	}

	loader.Set("manual")
	if v, ok := loader.Peek(); !ok || v != "manual" {
		t.Fatalf("expected Set value manual, got (%q, %v)", v, ok)
	}
	loader.Invalidate()
	if _, ok := loader.PeekStale(); ok {
		t.Fatal("expected PeekStale false after Invalidate")
	}
}

func TestTTLLoader_SingleflightDeduplication(t *testing.T) {
	loader := NewTTLLoader[int](30 * time.Second)
	var calls atomic.Int32
	gate := make(chan struct{})

	const callers = 12
	var wg sync.WaitGroup
	results := make([]int, callers)
	errs := make([]error, callers)

	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = loader.GetOrLoad(context.Background(), func(context.Context) (int, error) {
				calls.Add(1)
				<-gate
				return 42, nil
			})
		}(i)
	}

	time.Sleep(15 * time.Millisecond)
	close(gate)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("expected singleflight to coalesce %d callers into 1 load, got %d", callers, calls.Load())
	}
	for i := 0; i < callers; i++ {
		if errs[i] != nil || results[i] != 42 {
			t.Fatalf("caller %d got (%d, %v), want (42, nil)", i, results[i], errs[i])
		}
	}
}
