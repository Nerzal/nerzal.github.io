// Every number in exercise.json is computed here. If you change one, change both.
package multitenantisolation_test

import (
	"os"
	"strings"
	"testing"
)

const (
	slots           = 64
	tenants         = 32
	heavyQueries    = 200
	querySeconds    = 32
	tenantCap       = 8
	queryMemoryGB   = 4
	memoryGB        = 256
	smallQueryMs    = 500
	millisPerSecond = 1_000
)

// fifoWaitSeconds is the start time of the query that arrives right after the heavy batch.
func fifoWaitSeconds() int {
	position := heavyQueries + 1
	ahead := position - slots
	waves := (ahead + slots - 1) / slots
	return waves * querySeconds
}

func TestIsolationNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"fifo wait seconds", fifoWaitSeconds(), 96},
		{"queries ahead", heavyQueries + 1 - slots, 137},
		{"fair share slots", slots / tenants, 2},
		{"cap share x10 percent", tenantCap * 1000 / slots, 125},
		{"memory at full load GB", slots * queryMemoryGB, memoryGB},
		{"heavy batch under cap seconds", heavyQueries * querySeconds / tenantCap, 800},
		{"waiting versus runtime", fifoWaitSeconds() * millisPerSecond / smallQueryMs, 192},
		{"caps oversubscribe", tenants * tenantCap, 256},
		{"sequential seconds", heavyQueries * querySeconds, 6_400},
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
		"96 seconds", "96 Sekunden", "12.5 percent", "12,5 Prozent", "64 / 32 = 2", "64 x 4 = 256", "800", "6,400", "6.400", "137", "256 GB",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
