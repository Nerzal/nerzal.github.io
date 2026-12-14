package interfacedispatch_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/021-interface-dispatch/problem"
	"nerzal.github.io/interview/code-analysis/021-interface-dispatch/solution_batch"
	"nerzal.github.io/interview/code-analysis/021-interface-dispatch/solution_concrete"
	"nerzal.github.io/interview/code-analysis/021-interface-dispatch/solution_generic"
)

func values(count int) []int64 {
	result := make([]int64, count)
	for index := range result {
		result[index] = int64(index%1000 - 300)
	}
	return result
}

func TestSumIsIdentical(t *testing.T) {
	for _, count := range []int{0, 1, 7, 1000} {
		data := values(count)
		want := problem.Sum(problem.NewInt64Column(data))
		if got := solution_concrete.Sum(solution_concrete.NewInt64Column(data)); got != want {
			t.Fatalf("concrete %d: got %d want %d", count, got, want)
		}
		if got := solution_batch.Sum(solution_batch.NewInt64Column(data)); got != want {
			t.Fatalf("batch %d: got %d want %d", count, got, want)
		}
		if got := solution_generic.Sum(solution_generic.NewInt64Column(data)); got != want {
			t.Fatalf("generic %d: got %d want %d", count, got, want)
		}
	}
}

func BenchmarkSum(b *testing.B) {
	data := values(1 << 16)
	b.Run("problem", func(b *testing.B) {
		column := problem.NewInt64Column(data)
		for b.Loop() {
			problem.Sum(column)
		}
	})
	b.Run("solution_concrete", func(b *testing.B) {
		column := solution_concrete.NewInt64Column(data)
		for b.Loop() {
			solution_concrete.Sum(column)
		}
	})
	b.Run("solution_batch", func(b *testing.B) {
		column := solution_batch.NewInt64Column(data)
		for b.Loop() {
			solution_batch.Sum(column)
		}
	})
	b.Run("solution_generic", func(b *testing.B) {
		column := solution_generic.NewInt64Column(data)
		for b.Loop() {
			solution_generic.Sum(column)
		}
	})
}
