package registry_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/viardex/viardex-go-libs/registry"
)

type testItem interface {
	Name() string
}

type namedEntry struct {
	name string
}

func (n namedEntry) Name() string { return n.name }

func TestRegistry_OperationsAndFallback(t *testing.T) {
	reg := registry.New("  Primary ", func(item testItem) string { return item.Name() })
	if reg.DefaultID() != "primary" {
		t.Fatalf("DefaultID = %q, want primary", reg.DefaultID())
	}

	// Nil interfaces and empty names are ignored safely.
	reg.Register(nil)
	reg.Register(namedEntry{name: "   "})
	if _, ok := reg.Lookup("primary"); ok {
		t.Fatal("expected empty registry lookup to miss")
	}

	reg.Register(namedEntry{name: "Alpha"})
	reg.RegisterByName("  BETA  ", namedEntry{name: "beta"})

	if got, ok := reg.Lookup(" alpha "); !ok || got.Name() != "Alpha" {
		t.Fatalf("Lookup(alpha) = (%v, %v)", got, ok)
	}
	if _, ok := reg.Lookup("missing"); ok {
		t.Fatal("expected Lookup(missing) to return false")
	}

	// Resolve falls back to any registered item when defaultID is absent.
	if got, ok := reg.Resolve("missing"); !ok || (got.Name() != "Alpha" && got.Name() != "beta") {
		t.Fatalf("Resolve(missing) fallback = (%v, %v)", got, ok)
	}

	// Once defaultID is registered, Resolve prefers defaultID over arbitrary items.
	reg.Register(namedEntry{name: "PRIMARY"})
	if got, ok := reg.Resolve("missing"); !ok || got.Name() != "PRIMARY" {
		t.Fatalf("Resolve(missing) default fallback = (%v, %v)", got, ok)
	}
	if got, ok := reg.Lookup(""); !ok || got.Name() != "PRIMARY" {
		t.Fatalf("Lookup('') = (%v, %v)", got, ok)
	}

	names := reg.Names()
	want := []string{"alpha", "beta", "primary"}
	if len(names) != len(want) {
		t.Fatalf("Names() = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("Names()[%d] = %q, want %q", i, names[i], want[i])
		}
	}
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	reg := registry.New("", func(item namedEntry) string { return item.Name() })

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("item-%d", idx%8)
			reg.Register(namedEntry{name: key})
			_, _ = reg.Lookup(key)
			_, _ = reg.Resolve("unknown")
			_ = reg.Names()
		}(i)
	}
	wg.Wait()
}
