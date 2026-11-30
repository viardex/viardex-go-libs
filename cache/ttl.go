// Package cache provides TTL and bounded expirable LRU loaders deduplicated via singleflight.
package cache

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// TTLLoader caches a loaded value with a fixed TTL and deduplicates
// concurrent refreshes via singleflight.
type TTLLoader[T any] struct {
	ttl time.Duration
	sf  singleflight.Group

	mu     sync.RWMutex
	value  T
	loaded bool
	at     time.Time
	now    func() time.Time
}

// NewTTLLoader creates a TTLLoader whose cached entries expire after ttl.
func NewTTLLoader[T any](ttl time.Duration) *TTLLoader[T] {
	return &TTLLoader[T]{
		ttl: ttl,
		now: func() time.Time { return time.Now().UTC() },
	}
}

func (l *TTLLoader[T]) nowFn() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now().UTC()
}

// GetOrLoad returns a fresh cached value or invokes load once across concurrent
// callers. On load failure, any prior cached value is preserved untouched.
func (l *TTLLoader[T]) GetOrLoad(ctx context.Context, load func(context.Context) (T, error)) (T, error) {
	if val, ok := l.Peek(); ok {
		return val, nil
	}
	raw, err, _ := l.sf.Do("load", func() (any, error) {
		if val, ok := l.Peek(); ok {
			return val, nil
		}
		val, err := load(ctx)
		if err != nil {
			var zero T
			return zero, err
		}
		l.Set(val)
		return val, nil
	})
	if err != nil {
		var zero T
		return zero, err
	}
	val, _ := raw.(T)
	return val, nil
}

// Refresh bypasses TTL freshness checks, coalescing concurrent refreshes via
// singleflight and updating the cached value on success.
func (l *TTLLoader[T]) Refresh(ctx context.Context, load func(context.Context) (T, error)) (T, error) {
	raw, err, _ := l.sf.Do("refresh", func() (any, error) {
		val, err := load(ctx)
		if err != nil {
			var zero T
			return zero, err
		}
		l.Set(val)
		return val, nil
	})
	if err != nil {
		var zero T
		return zero, err
	}
	val, _ := raw.(T)
	return val, nil
}

// Peek returns the cached value when it is populated and within the TTL window.
func (l *TTLLoader[T]) Peek() (T, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if !l.loaded || l.nowFn().Sub(l.at) >= l.ttl {
		var zero T
		return zero, false
	}
	return l.value, true
}

// PeekStale returns the most recently stored value regardless of TTL expiration.
func (l *TTLLoader[T]) PeekStale() (T, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if !l.loaded {
		var zero T
		return zero, false
	}
	return l.value, true
}

// Set stores val and resets the TTL timestamp to now.
func (l *TTLLoader[T]) Set(val T) {
	l.mu.Lock()
	l.value = val
	l.loaded = true
	l.at = l.nowFn()
	l.mu.Unlock()
}

// Invalidate clears the cached value and loaded state.
func (l *TTLLoader[T]) Invalidate() {
	l.mu.Lock()
	var zero T
	l.value = zero
	l.loaded = false
	l.at = time.Time{}
	l.mu.Unlock()
}
