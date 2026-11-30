package idgen

import (
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestNewULID_MonotonicAndValid(t *testing.T) {
	prev := NewULID()
	if !IsValidULID(prev) || len(prev) != 26 {
		t.Fatalf("invalid initial ULID: %q", prev)
	}
	for i := 0; i < 500; i++ {
		next := NewULID()
		if !IsValidULID(next) {
			t.Fatalf("invalid ULID %q", next)
		}
		if next <= prev {
			t.Fatalf("expected strictly increasing monotonic ULID: prev=%s next=%s", prev, next)
		}
		prev = next
	}
}

func TestNewULID_ConcurrentUnique(t *testing.T) {
	const workers = 16
	const perWorker = 200
	results := make(chan string, workers*perWorker)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				results <- NewULID()
			}
		}()
	}
	wg.Wait()
	close(results)

	seen := make(map[string]struct{}, workers*perWorker)
	for id := range results {
		if !IsValidULID(id) {
			t.Fatalf("invalid concurrent ULID: %q", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate ULID generated concurrently: %s", id)
		}
		seen[id] = struct{}{}
	}
}

func TestNewPrefixedULIDAndUUIDMapping(t *testing.T) {
	ref := NewPrefixedULID("sav")
	if len(ref) != 30 || ref[:4] != "SAV_" || !IsValidULID(ref[4:]) {
		t.Fatalf("unexpected prefixed ULID: %q", ref)
	}

	pgID := NewPGULID()
	if !pgID.Valid {
		t.Fatal("expected Valid=true pgtype.UUID")
	}
	u := NewULIDAsUUID()
	if u.String() == "" || u == [16]byte{} || u.Version() != 7 || u.Variant() != uuid.RFC4122 {
		t.Fatalf("expected valid RFC 9562 UUIDv7, got %s (version=%d variant=%v)", u, u.Version(), u.Variant())
	}
	if _, err := ParseULID("not-a-ulid"); err == nil {
		t.Fatal("expected ParseULID error for invalid input")
	}
}
