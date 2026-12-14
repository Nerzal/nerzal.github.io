package falsesharing_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"nerzal.github.io/interview/code-analysis/024-false-sharing/problem"
	"nerzal.github.io/interview/code-analysis/024-false-sharing/solution_atomic"
	"nerzal.github.io/interview/code-analysis/024-false-sharing/solution_local"
	"nerzal.github.io/interview/code-analysis/024-false-sharing/solution_padded"
)

type adder interface {
	Add(worker int)
	Total() int64
}

func TestTotalsMatch(t *testing.T) {
	const workers, perWorker = 8, 10000
	variants := map[string]adder{
		"problem": problem.New(workers),
		"padded":  solution_padded.New(workers),
		"atomic":  solution_atomic.New(workers),
	}
	for name, counters := range variants {
		var group sync.WaitGroup
		for worker := range workers {
			group.Go(func() {
				for range perWorker {
					counters.Add(worker)
				}
			})
		}
		group.Wait()
		if got := counters.Total(); got != workers*perWorker {
			t.Fatalf("%s: total %d, want %d", name, got, workers*perWorker)
		}
	}

	local := solution_local.New(workers)
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			worker := &solution_local.Worker{}
			for range perWorker {
				worker.Add()
			}
			local.Flush(worker)
		})
	}
	group.Wait()
	if got := local.Total(workers); got != workers*perWorker {
		t.Fatalf("local: total %d, want %d", got, workers*perWorker)
	}
}

// The padding only works while neighbouring counters sit more than one 64-byte line apart.
func TestPaddedSlotsAreOneCacheLineApart(t *testing.T) {
	counters := solution_padded.New(2)
	if distance := solution_padded.SlotDistance(counters); distance != 64 {
		t.Fatalf("slot distance %d bytes, want 64", distance)
	}
}

func BenchmarkCount(b *testing.B) {
	workers := runtime.GOMAXPROCS(0)
	run := func(b *testing.B, counters adder) {
		var next atomic.Int64
		b.RunParallel(func(pb *testing.PB) {
			worker := int(next.Add(1)-1) % workers
			for pb.Next() {
				counters.Add(worker)
			}
		})
	}
	b.Run("problem", func(b *testing.B) { run(b, problem.New(workers)) })
	b.Run("solution_padded", func(b *testing.B) { run(b, solution_padded.New(workers)) })
	b.Run("solution_atomic", func(b *testing.B) { run(b, solution_atomic.New(workers)) })
	b.Run("solution_local", func(b *testing.B) {
		counters := solution_local.New(workers)
		var started atomic.Int64
		b.RunParallel(func(pb *testing.PB) {
			started.Add(1)
			worker := &solution_local.Worker{}
			for pb.Next() {
				worker.Add()
			}
			counters.Flush(worker)
		})
		counters.Total(int(started.Load()))
	})
}
