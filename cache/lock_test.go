package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type memoryRedisEntry struct {
	value     string
	expiresAt time.Time
}

type stubRedisLockClient struct {
	mu   sync.Mutex
	data map[string]memoryRedisEntry
}

func newStubRedisLockClient() *stubRedisLockClient {
	return &stubRedisLockClient{data: make(map[string]memoryRedisEntry)}
}

func (s *stubRedisLockClient) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.BoolCmd {
	cmd := redis.NewBoolCmd(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if existing, ok := s.data[key]; ok && now.Before(existing.expiresAt) {
		cmd.SetVal(false)
		return cmd
	}
	strVal, _ := value.(string)
	s.data[key] = memoryRedisEntry{value: strVal, expiresAt: now.Add(expiration)}
	cmd.SetVal(true)
	return cmd
}

func (s *stubRedisLockClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	cmd := redis.NewCmd(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	key := keys[0]
	token, _ := args[0].(string)
	entry, ok := s.data[key]
	if !ok || time.Now().After(entry.expiresAt) || entry.value != token {
		cmd.SetVal(int64(0))
		return cmd
	}
	if script == releaseLockLua {
		delete(s.data, key)
		cmd.SetVal(int64(1))
		return cmd
	}
	if script == extendLockLua {
		ms, _ := args[1].(int64)
		entry.expiresAt = time.Now().Add(time.Duration(ms) * time.Millisecond)
		s.data[key] = entry
		cmd.SetVal(int64(1))
		return cmd
	}
	cmd.SetVal(int64(0))
	return cmd
}

func TestRedisLocker_AcquireReleaseExtendAndContention(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client := newStubRedisLockClient()
	locker := NewRedisLocker(client, "viardex:test")

	l1 := locker.NewLock("bank-sync", 200*time.Millisecond)
	l2 := locker.NewLock("bank-sync", 200*time.Millisecond)

	ok, err := l1.TryAcquire(ctx)
	if err != nil || !ok {
		t.Fatalf("expected l1 to acquire lock; ok=%v err=%v", ok, err)
	}
	ok2, err := l2.TryAcquire(ctx)
	if err != nil || ok2 {
		t.Fatalf("expected l2 contention to fail; ok=%v err=%v", ok2, err)
	}
	if rel2, _ := l2.Release(ctx); rel2 {
		t.Fatal("expected non-owner release to return false")
	}
	if ext, _ := l1.Extend(ctx, 500*time.Millisecond); !ext {
		t.Fatal("expected owner extend to succeed")
	}
	if rel1, _ := l1.Release(ctx); !rel1 {
		t.Fatal("expected owner release to succeed")
	}
	ok2, _ = l2.TryAcquire(ctx)
	if !ok2 {
		t.Fatal("expected l2 to acquire after l1 released")
	}
}

func TestRedisLocker_AcquireWithWaitAndWithLock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	locker := NewRedisLocker(newStubRedisLockClient(), "")

	ran := false
	acquired, err := locker.WithLock(ctx, "job-1", time.Second, func(context.Context) error {
		ran = true
		return nil
	})
	if err != nil || !acquired || !ran {
		t.Fatalf("expected WithLock to run callback; acquired=%v ran=%v err=%v", acquired, ran, err)
	}

	holder := locker.NewLock("wait-key", time.Second)
	_, _ = holder.TryAcquire(ctx)
	go func() {
		time.Sleep(40 * time.Millisecond)
		_, _ = holder.Release(context.Background())
	}()

	waiter := locker.NewLock("wait-key", time.Second)
	ok, err := waiter.AcquireWithWait(ctx, 300*time.Millisecond, 15*time.Millisecond)
	if err != nil || !ok {
		t.Fatalf("expected waiter to acquire after holder release; ok=%v err=%v", ok, err)
	}
}
