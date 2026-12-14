package timerinloop_test

import (
	"testing"
	"testing/synctest"
	"time"

	"nerzal.github.io/interview/code-analysis/020-timer-in-loop/problem"
	"nerzal.github.io/interview/code-analysis/020-timer-in-loop/solution_noreset"
	"nerzal.github.io/interview/code-analysis/020-timer-in-loop/solution_timer"
)

func filledChannel(count int) chan int {
	events := make(chan int, count)
	for position := range count {
		events <- position
	}
	return events
}

func TestSolutionsMatchProblem(t *testing.T) {
	const count = 1000
	if got := problem.Drain(filledChannel(count), 5*time.Millisecond); got != count {
		t.Fatalf("problem: %d", got)
	}
	if got := solution_timer.Drain(filledChannel(count), 5*time.Millisecond); got != count {
		t.Fatalf("timer: %d", got)
	}
}

// Events arrive every 30 ms, the idle limit is 100 ms. A timer that is never reset fires 100 ms after the start.
// synctest's fake clock makes the 30 ms against 100 ms race deterministic on slow CI runners.
func TestNoResetStopsDespiteTraffic(t *testing.T) {
	synctest.Test(t, noResetStopsDespiteTraffic)
}

func noResetStopsDespiteTraffic(t *testing.T) {
	feed := func() chan int {
		// Buffered, so the feeder can finish after Drain stopped reading; synctest rejects a goroutine left blocked.
		events := make(chan int, 10)
		go func() {
			for position := range 10 {
				time.Sleep(30 * time.Millisecond)
				events <- position
			}
		}()
		return events
	}
	if got := solution_timer.Drain(feed(), 100*time.Millisecond); got != 10 {
		t.Fatalf("timer processed %d of 10 events", got)
	}
	if got := solution_noreset.Drain(feed(), 100*time.Millisecond); got >= 10 {
		t.Fatalf("noreset processed %d events, expected it to stop early", got)
	}
	// Let the second feeder send its last event on the fake clock, so no goroutine outlives the bubble.
	time.Sleep(10 * 30 * time.Millisecond)
}

func BenchmarkDrain(b *testing.B) {
	const count = 10000
	idle := time.Millisecond
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			events := filledChannel(count)
			b.StartTimer()
			problem.Drain(events, idle)
		}
	})
	b.Run("solution_timer", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			events := filledChannel(count)
			b.StartTimer()
			solution_timer.Drain(events, idle)
		}
	})
}
