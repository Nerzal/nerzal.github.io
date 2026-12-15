package pool_test

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"nerzal.github.io/interview/go-internals/018-bounded-worker-pool/pool"
)

// Submits five jobs that wait for release and reports how many Submit calls returned while every job still blocks.
func returnedBeforeAnyJobFinishes(workers, queue int) int {
	var returned atomic.Int32
	release := make(chan struct{})
	workerPool := pool.New(workers, queue)
	go func() {
		for range 5 {
			workerPool.Submit(func() { <-release })
			returned.Add(1)
		}
	}()
	synctest.Wait()
	count := int(returned.Load())
	close(release)
	synctest.Wait()
	workerPool.Close()
	return count
}

func TestAcceptedJobsEqualWorkersPlusQueue(t *testing.T) {
	for _, testCase := range []struct{ workers, queue, want int }{{2, 0, 2}, {2, 3, 5}, {1, 1, 2}} {
		synctest.Test(t, func(t *testing.T) {
			if got := returnedBeforeAnyJobFinishes(testCase.workers, testCase.queue); got != testCase.want {
				t.Fatalf("workers %d queue %d: %d submits returned, want %d", testCase.workers, testCase.queue, got, testCase.want)
			}
		})
	}
}

func TestSubmitAfterClosePanics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		workerPool := pool.New(1, 0)
		workerPool.Close()
		defer func() {
			if reason := recover(); reason == nil || reason.(error).Error() != "send on closed channel" {
				t.Fatalf("recovered %v", reason)
			}
		}()
		workerPool.Submit(func() {})
	})
}

// One goroutine per job has no bound: all 100 are running at once.
func TestGoroutinePerJobIsUnbounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running atomic.Int32
		release := make(chan struct{})
		for range 100 {
			go func() {
				running.Add(1)
				<-release
			}()
		}
		synctest.Wait()
		if running.Load() != 100 {
			t.Fatalf("running = %d", running.Load())
		}
		close(release)
	})
}
