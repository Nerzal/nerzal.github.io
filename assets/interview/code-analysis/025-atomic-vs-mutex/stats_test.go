package atomicvsmutex_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"nerzal.github.io/interview/code-analysis/025-atomic-vs-mutex/problem"
	"nerzal.github.io/interview/code-analysis/025-atomic-vs-mutex/solution_atomic"
	"nerzal.github.io/interview/code-analysis/025-atomic-vs-mutex/solution_atomicpair"
	"nerzal.github.io/interview/code-analysis/025-atomic-vs-mutex/solution_sharded"
)

type hitter interface{ Hit(worker int) }

func newHitters() map[string]func() (hitter, func() int64) {
	return map[string]func() (hitter, func() int64){
		"problem": func() (hitter, func() int64) {
			stats := problem.New()
			return stats, func() int64 { return stats.Snapshot().Hits }
		},
		"solution_atomic": func() (hitter, func() int64) {
			stats := solution_atomic.New()
			return stats, func() int64 { return stats.Snapshot().Hits }
		},
		"solution_sharded": func() (hitter, func() int64) {
			stats := solution_sharded.New()
			return stats, func() int64 { return stats.Snapshot().Hits }
		},
	}
}

func TestNoHitIsLost(t *testing.T) {
	const workers, perWorker = 16, 20000
	for name, create := range newHitters() {
		stats, hits := create()
		var group sync.WaitGroup
		for worker := range workers {
			group.Go(func() {
				for range perWorker {
					stats.Hit(worker)
				}
			})
		}
		group.Wait()
		if got := hits(); got != workers*perWorker {
			t.Fatalf("%s: %d hits, want %d", name, got, workers*perWorker)
		}
	}
}

// A snapshot taken between the two stores shows the new message with the old time.
func TestAtomicPairSnapshotIsTorn(t *testing.T) {
	stats := solution_atomicpair.New()
	stats.RecordError("first", 100)
	var torn solution_atomicpair.Snapshot
	stats.AfterMessageStore = func() { torn = stats.Snapshot() }
	stats.RecordError("second", 200)
	if torn.LastError != "second" || torn.LastErrorAt != 100 {
		t.Fatalf("expected a torn snapshot, got %+v", torn)
	}
}

func TestMutexPairSnapshotIsConsistent(t *testing.T) {
	stats := solution_atomic.New()
	var group sync.WaitGroup
	done := make(chan struct{})
	group.Go(func() {
		for at := int64(1); ; at++ {
			select {
			case <-done:
				return
			default:
				stats.RecordError("error", at)
			}
		}
	})
	for range 20000 {
		snapshot := stats.Snapshot()
		if snapshot.LastError != "" && snapshot.LastError != "error" {
			t.Fatalf("unexpected message %q", snapshot.LastError)
		}
	}
	close(done)
	group.Wait()
}

func BenchmarkHit(b *testing.B) {
	workers := runtime.GOMAXPROCS(0)
	for name, create := range newHitters() {
		b.Run(name, func(b *testing.B) {
			stats, _ := create()
			var next atomic.Int64
			b.RunParallel(func(pb *testing.PB) {
				worker := int(next.Add(1) - 1)
				for pb.Next() {
					stats.Hit(worker % workers)
				}
			})
		})
	}
}
