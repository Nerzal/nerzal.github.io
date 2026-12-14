package benchmarkpitfalls_test

import (
	"testing"

	"nerzal.github.io/interview/profiling/014-benchmark-pitfalls/problem"
)

// seed is a variable so that the compiler cannot fold the call away at compile time.
var seed = uint64(len(numbers()))

func numbers() []int {
	values := make([]int, 10_000)
	for index := range values {
		values[index] = (index * 7919) % 10_007
	}
	return values
}

func TestLargest(t *testing.T) {
	if got := problem.Largest([]int{3, 9, 4}); got != 9 {
		t.Fatalf("got %d, want 9", got)
	}
}

// Old style loop, result unused: the compiler may inline Mix and drop the call.
func BenchmarkMixUnused(b *testing.B) {
	for index := 0; index < b.N; index++ {
		problem.Mix(seed)
	}
}

// b.Loop keeps the call and its result alive.
func BenchmarkMixLoop(b *testing.B) {
	for b.Loop() {
		problem.Mix(seed)
	}
}

// Setup inside the loop is measured as well.
func BenchmarkLargestSetupInside(b *testing.B) {
	for b.Loop() {
		values := numbers()
		problem.Largest(values)
	}
}

// Setup before b.Loop is not measured.
func BenchmarkLargestSetupOutside(b *testing.B) {
	values := numbers()
	for b.Loop() {
		problem.Largest(values)
	}
}
