// Every number in exercise.json is computed here. If you change one, change both.
package jobscheduler_test

import (
	"os"
	"strings"
	"testing"
)

const (
	leaseSeconds    = 30
	renewSeconds    = 10
	pollSeconds     = 5
	skewSeconds     = 2
	intervalSeconds = 60
	runSeconds      = 90
	pauseSeconds    = 40
)

func TestSchedulerNumbers(t *testing.T) {
	failoverGap := leaseSeconds + skewSeconds + pollSeconds
	checks := []struct {
		name      string
		got, want int
	}{
		{"failover gap seconds", failoverGap, 37},
		{"missed renewals tolerated", leaseSeconds/renewSeconds - 1, 2},
		{"ticks inside the gap", (failoverGap + intervalSeconds - 1) / intervalSeconds, 1},
		{"concurrent runs without guard", (runSeconds + intervalSeconds - 1) / intervalSeconds, 2},
		{"stale leader seconds", pauseSeconds - leaseSeconds, 10},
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
		"37 seconds", "37 Sekunden", "30 + 2 + 5 = 37", "2 missed renewals", "2 verpasste Erneuerungen",
		"40 seconds", "40 Sekunden", "10 seconds after", "10 Sekunden nach", "90 seconds", "90 Sekunden", "60-second", "60-Sekunden",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
