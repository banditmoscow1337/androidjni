package jni

import (
	"sync"
	"sync/atomic"
)

// HandleTable is a concurrency-safe registry mapping positive int64 handles
// (passed as jlong to Kotlin/Java) to Go values of type T.
// Handle 0 is reserved as the invalid/null handle.
type HandleTable[T any] struct {
	mu    sync.RWMutex
	items map[int64]T
	next  atomic.Int64
}

// NewHandleTable creates an empty HandleTable.
func NewHandleTable[T any]() *HandleTable[T] {
	return &HandleTable[T]{
		items: make(map[int64]T),
	}
}

// Add inserts v into the table and returns a unique positive handle.
func (t *HandleTable[T]) Add(v T) int64 {
	id := t.next.Add(1)
	t.mu.Lock()
	t.items[id] = v
	t.mu.Unlock()
	return id
}

// Get looks up handle and returns the associated value and true if present.
func (t *HandleTable[T]) Get(handle int64) (T, bool) {
	var zero T
	if handle == 0 {
		return zero, false
	}
	t.mu.RLock()
	v, ok := t.items[handle]
	t.mu.RUnlock()
	return v, ok
}

// Delete removes handle from the table and returns the removed value and true
// if it was present.
func (t *HandleTable[T]) Delete(handle int64) (T, bool) {
	var zero T
	if handle == 0 {
		return zero, false
	}
	t.mu.Lock()
	v, ok := t.items[handle]
	if ok {
		delete(t.items, handle)
	}
	t.mu.Unlock()
	return v, ok
}

// Len returns the number of active handles currently in the table.
func (t *HandleTable[T]) Len() int {
	t.mu.RLock()
	n := len(t.items)
	t.mu.RUnlock()
	return n
}
