// Every number in exercise.json is computed here. If you change one, change both.
package searchautocomplete_test

import (
	"os"
	"strings"
	"testing"
)

const (
	searchesPerDay    = 100_000_000
	prefixesPerSearch = 5
	peakFactor        = 3
	secondsPerDay     = 86_400
	hitPercent        = 90
	queries           = 10_000_000
	bytesPerQuery     = 100
	bytesPerGB        = 1_000_000_000
)

func roundToHundreds(value int) int { return (value + 50) / 100 * 100 }

func TestAutocompleteNumbers(t *testing.T) {
	average := searchesPerDay * prefixesPerSearch / secondsPerDay
	peak := roundToHundreds(average * peakFactor)
	checks := []struct {
		name      string
		got, want int
	}{
		{"average per second", roundToHundreds(average), 5_800},
		{"peak per second", peak, 17_400},
		{"store requests at peak", peak * (100 - hitPercent) / 100, 1_740},
		{"corpus GB", queries * bytesPerQuery / bytesPerGB, 1},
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
		"17,400", "17.400", "5,800", "5.800", "1,740", "1.740", "1 GB", "90 percent", "90 Prozent",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
