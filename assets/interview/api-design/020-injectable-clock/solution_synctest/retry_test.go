package db_test

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	db "nerzal.github.io/interview/api-design/020-injectable-clock/solution_synctest"
)

// The library is unchanged. Inside a bubble time.Sleep uses a fake clock, so three backoffs
// (100ms, 200ms, 400ms plus jitter below 100ms, 200ms, 400ms) finish instantly in real time.
func TestRetriesWithFakeTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attempts, boom := 0, errors.New("boom")
		start := time.Now()
		err := db.New().Do(func() error { attempts++; return boom })
		elapsed := time.Since(start)
		if !errors.Is(err, boom) || attempts != 4 {
			t.Fatalf("want 4 attempts and the last error, got %d, %v", attempts, err)
		}
		if elapsed < 700*time.Millisecond || elapsed >= 1400*time.Millisecond {
			t.Fatalf("fake elapsed %v outside [700ms, 1400ms)", elapsed)
		}
	})
}
