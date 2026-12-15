package leak_test

import (
	"runtime"
	"strings"
	"testing"
	"testing/synctest"

	problem "nerzal.github.io/interview/go-internals/016-goroutine-leak/problem"
	buffered "nerzal.github.io/interview/go-internals/016-goroutine-leak/solution_buffered"
)

func blockedSenders() int {
	buffer := make([]byte, 1<<22)
	return strings.Count(string(buffer[:runtime.Stack(buffer, true)]), "[chan send")
}

func instant(url string) string { return url }

// Every call leaves two of its three senders blocked on the channel nobody reads again.
func TestProblemLeaksTwoGoroutinesPerCall(t *testing.T) {
	const calls = 100
	for range calls {
		problem.FirstResponse([]string{"a", "b", "c"}, instant)
	}
	for attempt := 0; blockedSenders() != 2*calls; attempt++ {
		if attempt > 1_000_000 {
			t.Fatalf("blocked senders = %d, want %d", blockedSenders(), 2*calls)
		}
		runtime.Gosched()
	}
}

// synctest fails a bubble that ends with blocked goroutines, so passing proves that every sender finished.
func TestBufferedSolutionLeavesNothingBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 100 {
			if got := buffered.FirstResponse([]string{"a", "b", "c"}, instant); got == "" {
				t.Fatal("empty answer")
			}
		}
		synctest.Wait()
	})
}
