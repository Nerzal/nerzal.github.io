// Every number in exercise.json is computed here. If you change one, change both.
package ratelimiting_test

import (
	"os"
	"strings"
	"testing"
)

const (
	tenants         = 50
	limitPerTenant  = 20
	burst           = 40
	clusterCapacity = 600
	windowLimit     = limitPerTenant
	seconds         = 10
	millisPerSecond = 1_000
)

func TestRateNumbers(t *testing.T) {
	promised := tenants * limitPerTenant
	checks := []struct {
		name      string
		got, want int
	}{
		{"promised queries/s", promised, 1_000},
		{"over capacity", promised - clusterCapacity, 400},
		{"shed percent", (promised - clusterCapacity) * 100 / promised, 40},
		{"fixed window worst case", 2 * windowLimit, 40},
		{"token bucket in 10 s", burst + limitPerTenant*seconds, 240},
		{"ms per token", millisPerSecond / limitPerTenant, 50},
		{"leaky queue wait ms", burst * millisPerSecond / limitPerTenant, 2_000},
		{"capacity share per tenant", clusterCapacity / tenants, 12},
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
		"1,000 queries", "1.000 Abfragen", "400", "40 percent", "40 Prozent", "40 requests", "40 Anfragen", "240", "50 ms", "2 s", "12 queries", "12 Abfragen", "600",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
