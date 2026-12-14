package channelbatching_test

import (
	"sync/atomic"
	"testing"

	"nerzal.github.io/interview/code-analysis/028-channel-batching/problem"
	"nerzal.github.io/interview/code-analysis/028-channel-batching/solution_batch"
	"nerzal.github.io/interview/code-analysis/028-channel-batching/solution_unbounded"
)

type runFunc func(count int, onProduce, onFirstConsume func()) int

var variants = map[string]runFunc{
	"problem":            problem.Run,
	"solution_batch":     solution_batch.Run,
	"solution_unbounded": solution_unbounded.Run,
}

func TestResultsMatch(t *testing.T) {
	for _, count := range []int{0, 1, 255, 256, 257, 10000} {
		want := problem.Run(count, nil, nil)
		for name, run := range variants {
			if got := run(count, nil, nil); got != want {
				t.Fatalf("%s with %d items: got %d want %d", name, count, got, want)
			}
		}
	}
}

// Items already produced when the consumer sees its first item: the latency of the pipeline in items.
func producedAtFirstConsume(run runFunc, count int) int64 {
	var produced, atFirst atomic.Int64
	run(count, func() { produced.Add(1) }, func() { atFirst.Store(produced.Load()) })
	return atFirst.Load()
}

func TestUnboundedBatchDelaysTheFirstItem(t *testing.T) {
	const count = 100000
	if got := producedAtFirstConsume(solution_unbounded.Run, count); got != count {
		t.Fatalf("unbounded: %d items produced before the first one is consumed, want all %d", got, count)
	}
	// 4 queued batches plus the one being filled and the one in flight at most.
	got := producedAtFirstConsume(solution_batch.Run, count)
	t.Logf("items produced before the first item is consumed: problem %d, batch %d, unbounded %d", producedAtFirstConsume(problem.Run, count), got, count)
	if got > 8*256 {
		t.Fatalf("batch: %d items produced before the first one is consumed", got)
	}
}

func BenchmarkRun(b *testing.B) {
	const count = 100000
	for name, run := range variants {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				run(count, nil, nil)
			}
		})
	}
}
