package goroutineleak_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/003-goroutine-leak/problem"
)

const timedOutCalls = 20

var profilesDirectory = flag.String("profiles", "", "write the goroutine profiles into this directory (used by go generate)")

// goroutinesAfterTimeouts runs timedOutCalls lookups that all time out and returns how many goroutines stay behind.
func goroutinesAfterTimeouts(fetch func(string, time.Duration) (string, error)) int {
	before := runtime.NumGoroutine()
	for range timedOutCalls {
		fetch("key", time.Millisecond)
	}
	// slowLookup needs 50 ms; afterwards the leaked goroutines are parked on the send.
	time.Sleep(200 * time.Millisecond)
	return runtime.NumGoroutine() - before
}

func TestFetchBufferedDoesNotLeak(t *testing.T) {
	if left := goroutinesAfterTimeouts(problem.FetchBuffered); left != 0 {
		t.Fatalf("%d goroutines left behind", left)
	}
}

// TestFetchLeaks must run last: it leaves goroutines behind on purpose.
func TestFetchLeaks(t *testing.T) {
	if left := goroutinesAfterTimeouts(problem.Fetch); left != timedOutCalls {
		t.Fatalf("expected %d leaked goroutines, got %d", timedOutCalls, left)
	}
	if *profilesDirectory == "" {
		return
	}
	writeProfile(t, "goroutine.pprof", 0)
	writeProfile(t, "goroutines-debug1.txt", 1)
	writeProfile(t, "goroutines-debug2.txt", 2)
	counts, err := json.MarshalIndent(map[string]int{"leaky": timedOutCalls, "buffered": 0}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "counts.json"), append(counts, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeProfile(t *testing.T, name string, debug int) {
	t.Helper()
	file, err := os.Create(filepath.Join(*profilesDirectory, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := pprof.Lookup("goroutine").WriteTo(file, debug); err != nil {
		t.Fatal(err)
	}
}
