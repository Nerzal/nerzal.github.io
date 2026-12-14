// Every number in exercise.json is computed here. If you change one, change both.
package gracefulshutdown_test

import (
	"os"
	"strings"
	"testing"
	"time"
)

const (
	defaultGrace    = 30 * time.Second // documented Kubernetes default, see the URL in exercise.json
	configuredGrace = 60 * time.Second
	preStopSleep    = 10 * time.Second
	httpDrain       = 20 * time.Second
	flushDeadline   = 5 * time.Second
	queueRows       = 200_000
	workers         = 4
	batchRows       = 100_000
	insert          = 400 * time.Millisecond
	rowBytes        = 200
)

func TestShutdownTimeline(t *testing.T) {
	worstCase := preStopSleep + httpDrain + flushDeadline
	inMemoryRows := queueRows + workers*batchRows
	batches := inMemoryRows / batchRows
	rounds := (batches + workers - 1) / workers
	checks := []struct {
		name      string
		got, want time.Duration
	}{
		{"worst case", worstCase, 35 * time.Second},
		{"missing with default", worstCase - defaultGrace, 5 * time.Second},
		{"margin with configured", configuredGrace - worstCase, 25 * time.Second},
		{"after SIGTERM", httpDrain + flushDeadline, 25 * time.Second},
		{"flush time", time.Duration(rounds) * insert, 800 * time.Millisecond},
		{"rows", time.Duration(inMemoryRows), 600_000},
		{"batches", time.Duration(batches), 6},
		{"rounds", time.Duration(rounds), 2},
		{"memory MB", time.Duration(inMemoryRows * rowBytes / 1_000_000), 120},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
		}
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"35 s", "30 s", "5 s too early", "5 s zu früh", "60 s", "25 s", "10 s", "20 s", "800 ms", "600,000", "600.000", "120 MB", "2 rounds", "2 Runden", "6 batches", "6 Batches",
		"https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
