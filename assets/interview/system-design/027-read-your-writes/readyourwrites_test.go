// Every number in exercise.json is computed here. If you change one, change both.
package readyourwrites_test

import (
	"os"
	"strings"
	"testing"
)

const (
	writesPerSecond  = 2_000
	readsPerSecond   = 10_000
	applyPerSecond   = 2_500
	stallSeconds     = 10
	leaderSpareReads = 1_000
	recentReadPct    = 8
	staleFallbackPct = 10
	replicas         = 3
)

func TestReadYourWritesNumbers(t *testing.T) {
	backlog := writesPerSecond * stallSeconds
	recentReads := readsPerSecond * recentReadPct / 100
	checks := []struct {
		name      string
		got, want int
	}{
		{"backlog", backlog, 20_000},
		{"catch-up rate", applyPerSecond - writesPerSecond, 500},
		{"catch-up seconds", backlog / (applyPerSecond - writesPerSecond), 40},
		{"window reads per second", recentReads, 800},
		{"window share of spare percent", recentReads * 100 / leaderSpareReads, 80},
		{"token fallback reads", recentReads * staleFallbackPct / 100, 80},
		{"token share of spare percent", recentReads * staleFallbackPct / 100 * 100 / leaderSpareReads, 8},
		{"leader overload factor", readsPerSecond / leaderSpareReads, 10},
		{"reads of one stalled replica", readsPerSecond / replicas, 3_333},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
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
		"40 seconds", "40 Sekunden", "20,000", "20.000", "800 reads per second", "800 pro Sekunde", "80 percent", "80 Prozent",
		"80 per second", "80 pro Sekunde", "3,333", "3.333", "10,000 reads per second", "10.000 Lesezugriffe pro Sekunde", "800 ms", "50 ms", "2,500", "2.500",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
