package deferrecover_test

import "testing"

func helperRecover() any { return recover() }

// recover only works when the deferred function itself calls it, not a helper it calls.
func TestRecoverInHelperReturnsNil(t *testing.T) {
	var fromHelper, fromOuter any
	func() {
		defer func() { fromOuter = recover() }()
		defer func() { fromHelper = helperRecover() }()
		panic("boom")
	}()
	if fromHelper != nil || fromOuter != "boom" {
		t.Fatalf("helper %v outer %v", fromHelper, fromOuter)
	}
}

func TestDeferredCallsRunLastInFirstOut(t *testing.T) {
	var order []int
	func() {
		for position := range 3 {
			defer func() { order = append(order, position) }()
		}
	}()
	if len(order) != 3 || order[0] != 2 || order[1] != 1 || order[2] != 0 {
		t.Fatalf("order %v", order)
	}
}
