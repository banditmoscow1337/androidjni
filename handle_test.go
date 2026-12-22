package jni

import (
	"errors"
	"math"
	"sync"
	"testing"
)

func TestHandleTableCRUD(t *testing.T) {
	tbl := NewHandleTable[string]()
	if tbl.Len() != 0 {
		t.Fatalf("expected empty table, got %d", tbl.Len())
	}
	if _, ok := tbl.Get(0); ok {
		t.Fatal("handle 0 must not resolve")
	}
	if _, ok := tbl.Delete(0); ok {
		t.Fatal("delete(0) must return false")
	}

	h1 := tbl.Add("alpha")
	h2 := tbl.Add("beta")
	if h1 <= 0 || h2 <= 0 || h1 == h2 {
		t.Fatalf("invalid handles: %d, %d", h1, h2)
	}
	if tbl.Len() != 2 {
		t.Fatalf("expected len 2, got %d", tbl.Len())
	}

	v, ok := tbl.Get(h1)
	if !ok || v != "alpha" {
		t.Fatalf("Get(%d) = (%q, %v), want (alpha, true)", h1, v, ok)
	}

	v, ok = tbl.Delete(h1)
	if !ok || v != "alpha" {
		t.Fatalf("Delete(%d) = (%q, %v), want (alpha, true)", h1, v, ok)
	}
	if _, ok := tbl.Get(h1); ok {
		t.Fatalf("handle %d still present after delete", h1)
	}
	if tbl.Len() != 1 {
		t.Fatalf("expected len 1, got %d", tbl.Len())
	}
}

func TestHandleTableConcurrent(t *testing.T) {
	tbl := NewHandleTable[int]()
	const workers = 16
	const ops = 200

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			for i := range ops {
				h := tbl.Add(id*ops + i)
				if got, ok := tbl.Get(h); !ok || got != id*ops+i {
					t.Errorf("Get(%d) = (%d, %v), want (%d, true)", h, got, ok, id*ops+i)
				}
				if got, ok := tbl.Delete(h); !ok || got != id*ops+i {
					t.Errorf("Delete(%d) = (%d, %v), want (%d, true)", h, got, ok, id*ops+i)
				}
			}
		}(w)
	}
	wg.Wait()
	if tbl.Len() != 0 {
		t.Fatalf("expected empty table after concurrent ops, got %d", tbl.Len())
	}
}

func TestValueEncodings(t *testing.T) {
	if Bool(false) != 0 || Bool(true) != 1 {
		t.Fatalf("unexpected Bool encodings: %d, %d", Bool(false), Bool(true))
	}
	if Int(-1) != Value(uint32(0xffffffff)) {
		t.Fatalf("unexpected Int(-1): %#x", Int(-1))
	}
	if Long(-1) != Value(^uint64(0)) {
		t.Fatalf("unexpected Long(-1): %#x", Long(-1))
	}
	if Float(3.5) != Value(math.Float32bits(3.5)) {
		t.Fatalf("unexpected Float(3.5): %#x", Float(3.5))
	}
	if Double(3.5) != Value(math.Float64bits(3.5)) {
		t.Fatalf("unexpected Double(3.5): %#x", Double(3.5))
	}
	if Obj(Object(0x1234)) != 0x1234 || Ref(GlobalRef(0x5678)) != 0x5678 {
		t.Fatal("unexpected pointer Value encoding")
	}
}

func TestOnLoadHooksOrderAndError(t *testing.T) {
	onLoadMu.Lock()
	saved := onLoadHooks
	onLoadHooks = nil
	onLoadMu.Unlock()
	defer func() {
		onLoadMu.Lock()
		onLoadHooks = saved
		onLoadMu.Unlock()
	}()

	var order []int
	OnLoad(func(Env) error { order = append(order, 1); return nil })
	OnLoad(func(Env) error { order = append(order, 2); return errors.New("boom") })
	OnLoad(func(Env) error { order = append(order, 3); return nil })

	err := runOnLoadHooks(0)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
	if len(order) != 2 || order[0] != 1 || order[1] != 2 {
		t.Fatalf("unexpected hook execution order: %v", order)
	}
}

func TestJavaErrorMessage(t *testing.T) {
	if got := (&JavaError{Message: "disk full"}).Error(); got != "disk full" {
		t.Fatalf("got %q, want %q", got, "disk full")
	}
	if got := (&JavaError{}).Error(); got == "" {
		t.Fatal("expected fallback message for empty JavaError")
	}
}
