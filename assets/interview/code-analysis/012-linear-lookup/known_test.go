package linearlookup_test

import (
	"fmt"
	"slices"
	"testing"

	"nerzal.github.io/interview/code-analysis/012-linear-lookup/problem"
	"nerzal.github.io/interview/code-analysis/012-linear-lookup/solution_rebuild"
	"nerzal.github.io/interview/code-analysis/012-linear-lookup/solution_set"
	"nerzal.github.io/interview/code-analysis/012-linear-lookup/solution_sorted"
)

// Every second candidate is known, so hits and misses both occur.
func testNames(count int) (candidates, known []string) {
	for position := range count {
		known = append(known, fmt.Sprintf("table-%d", position*2))
		candidates = append(candidates, fmt.Sprintf("table-%d", position))
	}
	return candidates, known
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 50, 1000} {
		candidates, known := testNames(count)
		want := problem.FilterKnown(candidates, known)
		for name, got := range map[string][]string{
			"set":     solution_set.FilterKnown(candidates, known),
			"sorted":  solution_sorted.FilterKnown(candidates, known),
			"rebuild": solution_rebuild.FilterKnown(candidates, known),
		} {
			if !slices.Equal(got, want) {
				t.Fatalf("%s differs for %d names", name, count)
			}
		}
	}
}

func BenchmarkFilter(b *testing.B) {
	candidates, known := testNames(2000)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.FilterKnown(candidates, known)
		}
	})
	b.Run("solution_set", func(b *testing.B) {
		for b.Loop() {
			solution_set.FilterKnown(candidates, known)
		}
	})
	b.Run("solution_sorted", func(b *testing.B) {
		for b.Loop() {
			solution_sorted.FilterKnown(candidates, known)
		}
	})
	b.Run("solution_rebuild", func(b *testing.B) {
		for b.Loop() {
			solution_rebuild.FilterKnown(candidates, known)
		}
	})
}
