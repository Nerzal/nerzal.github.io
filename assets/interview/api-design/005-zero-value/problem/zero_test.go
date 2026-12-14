//go:build exercise

package problem

import "testing"

func TestZeroValueAndNilPanic(t *testing.T) {
	panics := func(run func()) (panicked bool) {
		defer func() { panicked = recover() != nil }()
		run()
		return false
	}
	var zero Counter
	if !panics(func() { zero.Inc("a") }) {
		t.Error("zero value Counter should panic on Inc (write to nil map)")
	}
	if !panics(func() { Handle(Options{}) }) {
		t.Error("Handle without Metrics should panic (nil receiver reaches c.mutex)")
	}
}
