package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestKeyedTTLLoader_HitExpirationEvictionAndCoalescing(t *testing.T) {
	loader := NewKeyedTTLLoader[string, int](2, 60*time.Millisecond)
	ctx := context.Background()

	var loads atomic.Int32
	v, err := loader.GetOrLoad(ctx, "k1", func(context.Context) (int, error) {
		loads.Add(1)
		return 101, nil
	})
	if err != nil || v != 101 {
		t.Fatalf("expected 101, got %d (err=%v)", v, err)
	}

	// Cache hit should not invoke loader again.
	v, err = loader.GetOrLoad(ctx, "k1", func(context.Context) (int, error) {
		loads.Add(1)
		return 999, nil
	})
	if err != nil || v != 101 || loads.Load() != 1 {
		t.Fatalf("expected cached hit 101 with 1 load, got v=%d loads=%d err=%v", v, loads.Load(), err)
	}

	// Bounded LRU eviction: inserting k2 and k3 with size=2 evicts k1.
	_, _ = loader.GetOrLoad(ctx, "k2", func(context.Context) (int, error) { return 202, nil })
	_, _ = loader.GetOrLoad(ctx, "k3", func(context.Context) (int, error) { return 303, nil })
	if _, ok := loader.Get("k1"); ok {
		t.Fatalf("expected k1 to be evicted when size limit 2 was exceeded")
	}

	// TTL expiration removes k2 and k3.
	time.Sleep(85 * time.Millisecond)
	if _, ok := loader.Get("k2"); ok {
		t.Fatalf("expected k2 to expire after TTL")
	}

	// Singleflight coalesces concurrent calls for the same key.
	var concurrentLoads atomic.Int32
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, loadErr := loader.GetOrLoad(ctx, "shared", func(context.Context) (int, error) {
				concurrentLoads.Add(1)
				<-gate
				return 777, nil
			})
			if loadErr != nil || got != 777 {
				t.Errorf("unexpected coalesced result got=%d err=%v", got, loadErr)
			}
		}()
	}
	time.Sleep(15 * time.Millisecond)
	close(gate)
	wg.Wait()
	if concurrentLoads.Load() != 1 {
		t.Fatalf("expected singleflight to coalesce 8 concurrent calls into 1 load, got %d", concurrentLoads.Load())
	}
}
