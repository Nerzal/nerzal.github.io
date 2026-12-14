// Every number in exercise.json is computed here. If you change one, change both.
package resharding_test

import (
	"math"
	"os"
	"strings"
	"testing"
)

const (
	nodes             = 10
	totalGigabytes    = 22_000
	megabytesPerGB    = 1_000
	budgetMBPerSecond = 200
	partitions        = 1_024
	virtualNodes      = 256
	fewVirtualNodes   = 16
	secondsPerHour    = 3_600.0
)

func TestReshardingNumbers(t *testing.T) {
	moduloGigabytes := totalGigabytes * nodes / (nodes + 1)
	ringGigabytes := totalGigabytes / (nodes + 1)
	moduloSeconds := moduloGigabytes * megabytesPerGB / budgetMBPerSecond
	ringSeconds := ringGigabytes * megabytesPerGB / budgetMBPerSecond
	checks := []struct {
		name      string
		got, want int
	}{
		{"modulo moved GB", moduloGigabytes, 20_000},
		{"ring moved GB", ringGigabytes, 2_000},
		{"modulo moved basis points", nodes * 10_000 / (nodes + 1), 9_090},
		{"ring moved basis points", 10_000 / (nodes + 1), 909},
		{"modulo seconds", moduloSeconds, 100_000},
		{"ring seconds", ringSeconds, 10_000},
		{"partitions moved", partitions / (nodes + 1), 93},
		{"ring entries", (nodes + 1) * virtualNodes, 2_816},
		{"GB sent per node", ringGigabytes / nodes, 200},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	hours := []struct {
		name      string
		got, want float64
	}{
		{"modulo hours", float64(moduloSeconds) / secondsPerHour, 27.8},
		{"ring hours", float64(ringSeconds) / secondsPerHour, 2.8},
		{"deviation 256 vnodes percent", 100 / math.Sqrt(virtualNodes), 6},
		{"deviation 16 vnodes percent", 100 / math.Sqrt(fewVirtualNodes), 25},
	}
	for _, check := range hours {
		if math.Abs(check.got-check.want) > 0.25 {
			t.Errorf("%s = %.2f, want about %.1f", check.name, check.got, check.want)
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
		"90.9 percent", "90,9 Prozent", "20,000 GB", "20.000 GB", "2,000 GB", "2.000 GB", "100,000 seconds", "100.000 Sekunden",
		"10,000 seconds", "10.000 Sekunden", "27.8 hours", "27,8 Stunden", "2.8 hours", "2,8 Stunden", "2,816", "2.816",
		"93 of 1,024", "93 von 1.024", "about 25 percent", "etwa 25 Prozent", "about 6 percent", "etwa 6 Prozent",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
