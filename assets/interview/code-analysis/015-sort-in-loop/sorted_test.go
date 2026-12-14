package sortinloop_test

import (
	"slices"
	"testing"

	"nerzal.github.io/interview/code-analysis/015-sort-in-loop/problem"
	"nerzal.github.io/interview/code-analysis/015-sort-in-loop/solution_end"
	"nerzal.github.io/interview/code-analysis/015-sort-in-loop/solution_insert"
	"nerzal.github.io/interview/code-analysis/015-sort-in-loop/solution_skipdup"
)

// The modulus makes duplicates likely.
func testValues(count int) []int {
	values := make([]int, count)
	for position := range values {
		values[position] = (position * 7919) % 1009
	}
	return values
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 50, 3000} {
		values := testValues(count)
		want := problem.SortedValues(values)
		if !slices.Equal(solution_end.SortedValues(values), want) {
			t.Fatalf("end differs for %d values", count)
		}
		if !slices.Equal(solution_insert.SortedValues(values), want) {
			t.Fatalf("insert differs for %d values", count)
		}
	}
}

// BinarySearch reports found for a duplicate. Skipping on found drops the value.
func TestSkipDuplicateLosesValues(t *testing.T) {
	values := testValues(3000)
	if got, want := len(solution_skipdup.SortedValues(values)), len(values); got >= want {
		t.Fatalf("skipdup kept %d of %d values, expected fewer", got, want)
	}
}

func BenchmarkSort(b *testing.B) {
	values := testValues(5000)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.SortedValues(values)
		}
	})
	b.Run("solution_end", func(b *testing.B) {
		for b.Loop() {
			solution_end.SortedValues(values)
		}
	})
	b.Run("solution_insert", func(b *testing.B) {
		for b.Loop() {
			solution_insert.SortedValues(values)
		}
	})
	b.Run("solution_skipdup", func(b *testing.B) {
		for b.Loop() {
			solution_skipdup.SortedValues(values)
		}
	})
}
