// Every number in exercise.json is computed here. If you change one, change both.
package cachestampede_test

import (
	"os"
	"strings"
	"testing"
)

const (
	requestsPerSecond = 5_000
	recomputeMillis   = 200
	millisPerSecond   = 1_000
	keys              = 10_000
	ttlSeconds        = 60
	jitterPercent     = 10
)

func TestStampedeNumbers(t *testing.T) {
	jitterWindow := ttlSeconds * 2 * jitterPercent / 100
	checks := []struct {
		name      string
		got, want int
	}{
		{"queries during one recompute", requestsPerSecond * recomputeMillis / millisPerSecond, 1_000},
		{"queries per second without protection", requestsPerSecond, 5_000},
		{"jitter window seconds", jitterWindow, 12},
		{"expiries per second with jitter", keys / jitterWindow, 833},
		{"shortest ttl", ttlSeconds - ttlSeconds*jitterPercent/100, 54},
		{"longest ttl", ttlSeconds + ttlSeconds*jitterPercent/100, 66},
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
		"5,000", "5.000", "1,000 queries", "1.000 Abfragen", "200 ms", "10,000 keys", "10.000 gemeinsam", "54", "66", "12 seconds", "12 Sekunden", "833",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
