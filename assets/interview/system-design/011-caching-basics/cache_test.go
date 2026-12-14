// Every number in exercise.json is computed here. If you change one, change both.
package cachingbasics_test

import (
	"os"
	"strings"
	"testing"
)

const (
	requestsPerSecond = 2_000
	hitPercent        = 90
	betterHitPercent  = 95
	ttlSeconds        = 60
)

func databaseLoad(hitRatePercent int) int {
	return requestsPerSecond * (100 - hitRatePercent) / 100
}

func TestCacheNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"queries at 90 percent", databaseLoad(hitPercent), 200},
		{"queries at 95 percent", databaseLoad(betterHitPercent), 100},
		{"hits served from memory", requestsPerSecond - databaseLoad(hitPercent), 1_800},
		{"cold start load", databaseLoad(0), 2_000},
		{"one percent slip", requestsPerSecond * 1 / 100, 20},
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
		"2,000", "2.000", "200 queries per second", "200 Abfragen pro Sekunde", "100 per second", "100 pro Sekunde", "1,800", "1.800", "60 second", "60 Sekunden", "90 percent", "90 Prozent",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
