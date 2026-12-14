// Every number in exercise.json is computed here. If you change one, change both.
package distributedratelimiter_test

import (
	"os"
	"strings"
	"testing"
)

const (
	limitPerSecond   = 1_000
	instances        = 20
	reachedInstances = 4
	totalRPS         = 40_000
	batchTokens      = 25
	fixedWindows     = 2
)

func TestRateLimiterNumbers(t *testing.T) {
	perInstance := limitPerSecond / instances
	checks := []struct {
		name      string
		got, want int
	}{
		{"static share", perInstance, 50},
		{"allowed on reached instances", reachedInstances * perInstance, 200},
		{"allowed percent", reachedInstances * perInstance * 100 / limitPerSecond, 20},
		{"store calls per second with batches", limitPerSecond / batchTokens, 40},
		{"stranded tokens", instances * batchTokens, 500},
		{"stranded milliseconds of limit", instances * batchTokens * 1_000 / limitPerSecond, 500},
		{"window boundary burst", fixedWindows * limitPerSecond, 2_000},
		{"keys moved when one instance dies, percent", 100 / instances, 5},
		{"central checks per second", totalRPS, 40_000},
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
		"200 requests per second", "200 Anfragen pro Sekunde", "40,000", "40.000", "1,000 / 25 = 40", "1.000 / 25 = 40",
		"20 x 25 = 500", "2,000 requests", "2.000 Anfragen", "5 percent", "5 Prozent", "50 per instance", "50 pro Instanz",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
