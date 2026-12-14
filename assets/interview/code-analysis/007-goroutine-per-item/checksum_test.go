package goroutineperitem_test

import (
	"fmt"
	"slices"
	"testing"

	"nerzal.github.io/interview/code-analysis/007-goroutine-per-item/problem"
	"nerzal.github.io/interview/code-analysis/007-goroutine-per-item/solution_buffered"
	"nerzal.github.io/interview/code-analysis/007-goroutine-per-item/solution_loop"
	"nerzal.github.io/interview/code-analysis/007-goroutine-per-item/solution_pool"
)

func testItems(count, size int) [][]byte {
	items := make([][]byte, count)
	for index := range items {
		items[index] = []byte(fmt.Sprintf("%0*d", size, index))
	}
	return items
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 7, 1000} {
		items := testItems(count, 64)
		want := problem.ChecksumAll(items)
		for name, got := range map[string][]uint32{
			"loop":     solution_loop.ChecksumAll(items),
			"pool":     solution_pool.ChecksumAll(items),
			"buffered": solution_buffered.ChecksumAll(items),
		} {
			if !slices.Equal(got, want) {
				t.Fatalf("%s differs for %d items", name, count)
			}
		}
	}
}

func BenchmarkChecksum(b *testing.B) {
	items := testItems(10000, 64)
	for name, run := range map[string]func([][]byte) []uint32{
		"problem":           problem.ChecksumAll,
		"solution_loop":     solution_loop.ChecksumAll,
		"solution_pool":     solution_pool.ChecksumAll,
		"solution_buffered": solution_buffered.ChecksumAll,
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				run(items)
			}
		})
	}
}
