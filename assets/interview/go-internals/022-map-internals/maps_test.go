package maps_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

// The runtime detection is best effort, so the program gets several attempts before the test gives up.
func TestConcurrentWritesAreFatalEvenForDisjointKeys(t *testing.T) {
	if runtime.NumCPU() < 2 {
		t.Skip("needs at least two CPUs for overlapping writes")
	}
	for range 10 {
		result := goexec.Run(t, ".", "./predict", 0)
		if strings.Contains(result.Stderr, "fatal error: concurrent map writes") {
			if result.ExitCode != 2 || strings.Contains(result.Stderr, "panic:") {
				t.Fatalf("exit %d, stderr %q", result.ExitCode, result.Stderr)
			}
			return
		}
	}
	t.Fatal("no fatal error in 10 runs")
}

func TestIterationOrderIsRandomized(t *testing.T) {
	entries := map[int]bool{}
	for key := range 8 {
		entries[key] = true
	}
	orders := map[string]bool{}
	for range 200 {
		var order strings.Builder
		for key := range entries {
			order.WriteString(strconv.Itoa(key))
		}
		orders[order.String()] = true
	}
	if len(orders) < 2 {
		t.Fatalf("only %d distinct iteration order(s) in 200 ranges", len(orders))
	}
}
