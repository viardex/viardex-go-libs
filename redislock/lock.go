// Package redislock implements Redis-backed distributed leases with owner-verified extend and release.
package redislock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrLockNotAcquired indicates an exclusive distributed lock could not be acquired.
var ErrLockNotAcquired = errors.New("redislock: lock not acquired")

// ErrLockerNotConfigured indicates the locker or lock handle has no backing Redis client.
var ErrLockerNotConfigured = errors.New("redislock: redis lock client is not configured")

const (
	releaseLockLua = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
	extendLockLua  = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("pexpire", KEYS[1], ARGV[2]) else return 0 end`
)

// Client captures the minimal Redis primitives required for owner-safe locks.
type Client interface {
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.BoolCmd
	Eval(ctx context.Context, script string, keys []string, args ...any) *redis.Cmd
}

// Locker constructs namespaced owner-verified distributed locks backed by Redis.
type Locker struct {
	client Client
	prefix string
}

// New returns a Locker whose keys are namespaced under prefix.
func New(client Client, prefix string) *Locker {
	cleanPrefix := strings.TrimRight(strings.TrimSpace(prefix), ":")
	if cleanPrefix == "" {
		cleanPrefix = "viardex:lock"
	}
	return &Locker{client: client, prefix: cleanPrefix}
}

// NewLock instantiates an unacquired Lock handle for key and ttl.
func (l *Locker) NewLock(key string, ttl time.Duration) *Lock {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	fullKey := l.prefix + ":" + strings.TrimSpace(key)
	return &Lock{
		client: l.client,
		key:    fullKey,
		token:  generateLockToken(),
		ttl:    ttl,
	}
}

// WithLock tries to acquire key for ttl, runs fn if acquired, and releases with a bounded context.
func (l *Locker) WithLock(ctx context.Context, key string, ttl time.Duration, fn func(context.Context) error) (bool, error) {
	if l == nil || l.client == nil {
		return false, ErrLockerNotConfigured
	}
	lock := l.NewLock(key, ttl)
	acquired, err := lock.TryAcquire(ctx)
	if err != nil || !acquired {
		return acquired, err
	}
	defer releaseLockBestEffort(lock)
	if fn == nil {
		return true, nil
	}
	return true, fn(ctx)
}

// Lock represents an exclusive Redis lease owned by a unique random token.
type Lock struct {
	client Client
	key    string
	token  string
	ttl    time.Duration
}

// Key returns the namespaced Redis key backing this lock.
func (d *Lock) Key() string { return d.key }

// Token returns the unique owner token used to guard extend/release operations.
func (d *Lock) Token() string { return d.token }

// TryAcquire attempts a non-blocking atomic acquisition via Redis SET NX PX.
func (d *Lock) TryAcquire(ctx context.Context) (bool, error) {
	if d == nil || d.client == nil {
		return false, ErrLockerNotConfigured
	}
	return d.client.SetNX(ctx, d.key, d.token, d.ttl).Result()
}

// AcquireWithWait polls TryAcquire every retryInterval until acquired, maxWait elapses, or ctx cancels.
func (d *Lock) AcquireWithWait(ctx context.Context, maxWait, retryInterval time.Duration) (bool, error) {
	if maxWait <= 0 {
		return d.TryAcquire(ctx)
	}
	if retryInterval <= 0 {
		retryInterval = 50 * time.Millisecond
	}
	deadline := time.Now().Add(maxWait)
	for {
		acquired, err := d.TryAcquire(ctx)
		if err != nil || acquired {
			return acquired, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false, nil
		}
		sleep := retryInterval
		if remaining < sleep {
			sleep = remaining
		}
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}
	}
}

// Extend refreshes the lock TTL only if this handle still owns the key.
func (d *Lock) Extend(ctx context.Context, ttl time.Duration) (bool, error) {
	if d == nil || d.client == nil {
		return false, ErrLockerNotConfigured
	}
	if ttl <= 0 {
		ttl = d.ttl
	}
	res, err := d.client.Eval(ctx, extendLockLua, []string{d.key}, d.token, ttl.Milliseconds()).Int64()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// Release deletes the lock key only if its stored value matches this handle's owner token.
func (d *Lock) Release(ctx context.Context) (bool, error) {
	if d == nil || d.client == nil {
		return false, ErrLockerNotConfigured
	}
	res, err := d.client.Eval(ctx, releaseLockLua, []string{d.key}, d.token).Int64()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

func releaseLockBestEffort(lock *Lock) {
	if lock == nil {
		return
	}
	rctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = lock.Release(rctx)
}

func generateLockToken() string {
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}
