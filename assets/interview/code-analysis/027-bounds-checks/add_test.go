package boundschecks_test

import (
	"slices"
	"testing"

	"nerzal.github.io/interview/code-analysis/027-bounds-checks/problem"
	"nerzal.github.io/interview/code-analysis/027-bounds-checks/solution_hint"
	"nerzal.github.io/interview/code-analysis/027-bounds-checks/solution_min"
	"nerzal.github.io/interview/code-analysis/027-bounds-checks/solution_reslice"
)

type addFunc func(dst, a, b []int64)

var variants = map[string]addFunc{
	"problem":          problem.Add,
	"solution_hint":    solution_hint.Add,
	"solution_reslice": solution_reslice.Add,
	"solution_min":     solution_min.Add,
}

func sequence(length int, offset int64) []int64 {
	result := make([]int64, length)
	for index := range result {
		result[index] = int64(index) + offset
	}
	return result
}

func TestOutputIsIdentical(t *testing.T) {
	a, b := sequence(100, 0), sequence(100, 7)
	want := make([]int64, 100)
	problem.Add(want, a, b)
	for name, add := range variants {
		got := make([]int64, 100)
		add(got, a, b)
		if !slices.Equal(got, want) {
			t.Fatalf("%s differs", name)
		}
	}
}

func panics(add addFunc, dst, a, b []int64) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	add(dst, a, b)
	return false
}

// A shorter input is a caller bug and must not go unnoticed.
func TestShortInputPanics(t *testing.T) {
	dst, a, b := make([]int64, 10), sequence(10, 0), sequence(9, 0)
	for name, add := range variants {
		if got := panics(add, dst, a, b); got != (name != "solution_min") {
			t.Fatalf("%s: panicked=%v", name, got)
		}
	}
}

func BenchmarkAdd(b *testing.B) {
	const length = 1024
	left, right := sequence(length, 0), sequence(length, 7)
	for name, add := range variants {
		b.Run(name, func(b *testing.B) {
			dst := make([]int64, length)
			for b.Loop() {
				add(dst, left, right)
			}
		})
	}
}
