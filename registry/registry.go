// Package registry provides a thread-safe generic registry for named drivers and providers.
package registry

import (
	"reflect"
	"sort"
	"strings"
	"sync"
)

// Registry is a generic thread-safe lookup table keyed by normalized lowercase names.
type Registry[T any] struct {
	mu        sync.RWMutex
	items     map[string]T
	defaultID string
	nameOf    func(T) string
}

// New creates a Registry with a normalized fallback defaultID and optional nameOf extractor.
func New[T any](defaultID string, nameOf func(T) string) *Registry[T] {
	return &Registry[T]{
		items:     make(map[string]T),
		defaultID: normalizeKey(defaultID),
		nameOf:    nameOf,
	}
}

// Register adds item using the key extracted by nameOf, ignoring nil interfaces or empty names.
func (r *Registry[T]) Register(item T) {
	if r == nil || r.nameOf == nil || isNilValue(item) {
		return
	}
	name := normalizeKey(r.nameOf(item))
	if name == "" {
		return
	}
	r.mu.Lock()
	r.items[name] = item
	r.mu.Unlock()
}

// RegisterByName adds item explicitly under the normalized name key.
func (r *Registry[T]) RegisterByName(name string, item T) {
	if r == nil || isNilValue(item) {
		return
	}
	key := normalizeKey(name)
	if key == "" {
		return
	}
	r.mu.Lock()
	r.items[key] = item
	r.mu.Unlock()
}

// Lookup returns the item matching normalized name (or defaultID when name is empty).
func (r *Registry[T]) Lookup(name string) (T, bool) {
	var zero T
	if r == nil {
		return zero, false
	}
	key := normalizeKey(name)
	if key == "" {
		key = r.defaultID
	}
	r.mu.RLock()
	item, ok := r.items[key]
	r.mu.RUnlock()
	return item, ok
}

// Resolve returns the exact normalized match, falling back to defaultID or any registered entry.
func (r *Registry[T]) Resolve(name string) (T, bool) {
	var zero T
	if r == nil {
		return zero, false
	}
	key := normalizeKey(name)
	if key == "" {
		key = r.defaultID
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if item, ok := r.items[key]; ok {
		return item, true
	}
	if r.defaultID != "" {
		if item, ok := r.items[r.defaultID]; ok {
			return item, true
		}
	}
	for _, item := range r.items {
		return item, true
	}
	return zero, false
}

// DefaultID returns the configured normalized default key.
func (r *Registry[T]) DefaultID() string {
	if r == nil {
		return ""
	}
	return r.defaultID
}

// Names returns a sorted slice of registered normalized keys.
func (r *Registry[T]) Names() []string {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	out := make([]string, 0, len(r.items))
	for k := range r.items {
		out = append(out, k)
	}
	r.mu.RUnlock()
	sort.Strings(out)
	return out
}

func normalizeKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func isNilValue[T any](v T) bool {
	rv := reflect.ValueOf(&v).Elem()
	switch rv.Kind() {
	case reflect.Interface, reflect.Ptr, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return rv.IsNil()
	default:
		return false
	}
}
