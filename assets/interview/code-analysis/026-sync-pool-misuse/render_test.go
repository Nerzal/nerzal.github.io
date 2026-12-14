package syncpoolmisuse_test

import (
	"fmt"
	"runtime"
	"testing"

	"nerzal.github.io/interview/code-analysis/026-sync-pool-misuse/problem"
	"nerzal.github.io/interview/code-analysis/026-sync-pool-misuse/solution_limit"
	"nerzal.github.io/interview/code-analysis/026-sync-pool-misuse/solution_plain"
	"nerzal.github.io/interview/code-analysis/026-sync-pool-misuse/solution_slicevalue"
)

func names(count int) []string {
	result := make([]string, count)
	for index := range result {
		result[index] = fmt.Sprintf("customer-%d", index)
	}
	return result
}

func problemRows(count int) []problem.Row {
	result := make([]problem.Row, count)
	for index, name := range names(count) {
		result[index] = problem.Row{ID: int64(index), Name: name}
	}
	return result
}

func limitRows(count int) []solution_limit.Row {
	result := make([]solution_limit.Row, count)
	for index, name := range names(count) {
		result[index] = solution_limit.Row{ID: int64(index), Name: name}
	}
	return result
}

func plainRows(count int) []solution_plain.Row {
	result := make([]solution_plain.Row, count)
	for index, name := range names(count) {
		result[index] = solution_plain.Row{ID: int64(index), Name: name}
	}
	return result
}

func sliceRows(count int) []solution_slicevalue.Row {
	result := make([]solution_slicevalue.Row, count)
	for index, name := range names(count) {
		result[index] = solution_slicevalue.Row{ID: int64(index), Name: name}
	}
	return result
}

func TestOutputIsIdentical(t *testing.T) {
	for _, count := range []int{0, 1, 10, 5000} {
		want := string(problem.Render(problemRows(count)))
		for name, got := range map[string]string{
			"limit":      string(solution_limit.Render(limitRows(count))),
			"plain":      string(solution_plain.Render(plainRows(count))),
			"slicevalue": string(solution_slicevalue.Render(sliceRows(count))),
		} {
			if got != want {
				t.Fatalf("%s with %d rows differs", name, count)
			}
		}
	}
}

// One oversized request must not leave its buffer behind for the next small one.
func TestHugeBufferIsNotRetained(t *testing.T) {
	if raceEnabled {
		t.Skip("sync.Pool drops items at random under the race detector")
	}
	previous := runtime.GOMAXPROCS(1) // one P, so Get sees what this goroutine Put
	defer runtime.GOMAXPROCS(previous)

	problem.Render(problemRows(200000))
	retained := problem.PooledCapacity()
	solution_limit.Render(limitRows(200000))
	limited := solution_limit.PooledCapacity()
	solution_slicevalue.Render(sliceRows(200000))
	sliceLimited := solution_slicevalue.PooledCapacity()
	t.Logf("capacity left in the pool after 200,000 rows: problem %d B, limit %d B, slicevalue %d B", retained, limited, sliceLimited)

	if retained < 1<<20 {
		t.Fatalf("problem keeps only %d bytes, expected the huge buffer", retained)
	}
	if limited > 64<<10 || sliceLimited > 64<<10 {
		t.Fatalf("limit variants keep %d and %d bytes, want at most 64 KiB", limited, sliceLimited)
	}
}

func BenchmarkRender(b *testing.B) {
	for _, count := range []int{10, 1000} {
		b.Run(fmt.Sprintf("rows=%d", count), func(b *testing.B) {
			problemInput, limitInput, plainInput, sliceInput := problemRows(count), limitRows(count), plainRows(count), sliceRows(count)
			b.Run("problem", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					problem.Render(problemInput)
				}
			})
			b.Run("solution_limit", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					solution_limit.Render(limitInput)
				}
			})
			b.Run("solution_plain", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					solution_plain.Render(plainInput)
				}
			})
			b.Run("solution_slicevalue", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					solution_slicevalue.Render(sliceInput)
				}
			})
		})
	}
}
