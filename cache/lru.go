package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"golang.org/x/sync/singleflight"
)

// KeyedTTLLoader is a bounded LRU+TTL cache keyed by K that coalesces concurrent loads per key via singleflight.
type KeyedTTLLoader[K comparable, V any] struct {
	lru *expirable.LRU[K, V]
	sf  singleflight.Group
}

// NewKeyedTTLLoader constructs a bounded cache with at most size entries, each expiring after ttl.
func NewKeyedTTLLoader[K comparable, V any](size int, ttl time.Duration) *KeyedTTLLoader[K, V] {
	return &KeyedTTLLoader[K, V]{
		lru: expirable.NewLRU[K, V](size, nil, ttl),
	}
}

// GetOrLoad returns a cached value for key or executes load once across concurrent callers for the same key.
func (l *KeyedTTLLoader[K, V]) GetOrLoad(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	if val, ok := l.lru.Get(key); ok {
		return val, nil
	}
	sfKey := fmt.Sprint(key)
	raw, err, _ := l.sf.Do(sfKey, func() (any, error) {
		if val, ok := l.lru.Get(key); ok {
			return val, nil
		}
		val, err := load(ctx)
		if err != nil {
			var zero V
			return zero, err
		}
		l.lru.Add(key, val)
		return val, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}
	val, _ := raw.(V)
	return val, nil
}

// Get returns a cached entry if present and unexpired.
func (l *KeyedTTLLoader[K, V]) Get(key K) (V, bool) {
	return l.lru.Get(key)
}

// Set stores or updates a cached entry for key.
func (l *KeyedTTLLoader[K, V]) Set(key K, val V) {
	l.lru.Add(key, val)
}

// Remove deletes a cached entry for key.
func (l *KeyedTTLLoader[K, V]) Remove(key K) {
	l.lru.Remove(key)
}
