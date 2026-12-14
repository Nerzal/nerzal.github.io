// Every number in exercise.json is computed here. If you change one, change both.
package healthchecks_test

import (
	"os"
	"strings"
	"testing"
)

const (
	pods              = 20
	connectionsPerPod = 10
	periodSeconds     = 10
	failureThreshold  = 3
	startupSeconds    = 40
)

func TestProbeNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"seconds until restart", periodSeconds * failureThreshold, 30},
		{"reconnect storm", pods * connectionsPerPod, 200},
		{"readiness queries per second", pods / periodSeconds, 2},
		{"startup longer than restart window", startupSeconds - periodSeconds*failureThreshold, 10},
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
		"30 seconds", "30 Sekunden", "20 x 10 = 200", "2 queries per second", "2 Abfragen pro Sekunde", "40 seconds", "40 Sekunden", "20 pods", "20 Pods",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
