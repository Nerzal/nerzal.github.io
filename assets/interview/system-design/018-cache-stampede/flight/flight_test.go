package flight_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"nerzal.github.io/interview/system-design/018-cache-stampede/flight"
)

func TestConcurrentCallsShareOneLoad(t *testing.T) {
	// synctest.Wait returns once every caller is blocked, so no sleep-based timing is needed.
	synctest.Test(t, func(t *testing.T) {
		const callers = 200
		var group flight.Group
		var loads atomic.Int32
		release := make(chan struct{})
		var finished sync.WaitGroup
		results := make([]any, callers)

		for index := range callers {
			finished.Go(func() {
				results[index], _ = group.Do("hot", func() (any, error) {
					loads.Add(1)
					<-release
					return "report", nil
				})
			})
		}
		synctest.Wait()
		close(release)
		finished.Wait()

		if got := loads.Load(); got != 1 {
			t.Fatalf("loads = %d, want 1", got)
		}
		for index, result := range results {
			if result != "report" {
				t.Fatalf("caller %d got %v", index, result)
			}
		}
	})
}

func TestNextCallAfterCompletionLoadsAgain(t *testing.T) {
	var group flight.Group
	var loads int
	for range 3 {
		group.Do("key", func() (any, error) { loads++; return nil, nil })
	}
	if loads != 3 {
		t.Fatalf("loads = %d, want 3", loads)
	}
}

func TestErrorIsShared(t *testing.T) {
	var group flight.Group
	want := errors.New("database down")
	_, err := group.Do("key", func() (any, error) { return nil, want })
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func TestPanicDoesNotBlockWaiters(t *testing.T) {
	var group flight.Group
	func() {
		defer func() { _ = recover() }()
		group.Do("key", func() (any, error) { panic("boom") })
	}()
	_, err := group.Do("key", func() (any, error) { return "ok", nil })
	if err != nil {
		t.Fatalf("next call after a panic failed: %v", err)
	}
}
