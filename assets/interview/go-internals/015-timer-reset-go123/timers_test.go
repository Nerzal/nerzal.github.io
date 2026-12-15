package timers_test

import (
	"testing"
	"testing/synctest"
	"time"

	timers "nerzal.github.io/interview/go-internals/015-timer-reset-go123/problem"
)

func TestResetLeavesNoStaleValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		length, active, stale := timers.StaleValueAfterReset()
		if length != 0 || !active || stale {
			t.Fatalf("length %d active %v stale %v", length, active, stale)
		}
	})
}

func TestTimerChannelIsSynchronous(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		if len(timer.C) != 0 || cap(timer.C) != 0 {
			t.Fatalf("len %d cap %d", len(timer.C), cap(timer.C))
		}
	})
}

// The old drain idiom `if !t.Stop() { <-t.C }` would block here: the value was received already and nothing is left to drain.
func TestNothingLeftToDrainAfterReceive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timer := time.NewTimer(time.Second)
		<-timer.C
		if timer.Stop() {
			t.Fatal("Stop reported an active timer after the receive")
		}
		select {
		case <-timer.C:
			t.Fatal("a value was left in the channel")
		default:
		}
	})
}

func TestFakeClockStartsAt2000(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got := time.Now().UTC(); !got.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("time.Now() = %v", got)
		}
		before := time.Now()
		time.Sleep(time.Hour)
		if time.Since(before) != time.Hour {
			t.Fatal("the fake clock did not advance by exactly one hour")
		}
	})
}
