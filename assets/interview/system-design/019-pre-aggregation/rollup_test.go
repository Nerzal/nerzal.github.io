// Every number in exercise.json is computed here. If you change one, change both.
package preaggregation_test

import (
	"os"
	"strings"
	"testing"
)

const (
	eventsPerSecond = 1_000
	secondsPerDay   = 86_400
	days            = 7
	series          = 500
	hoursPerDay     = 24
	minutesPerDay   = 1_440
)

func TestRollupNumbers(t *testing.T) {
	rawPerDay := eventsPerSecond * secondsPerDay
	rawWeek := rawPerDay * days
	hourlyWeek := hoursPerDay * days * series
	minutePerDay := minutesPerDay * series
	checks := []struct {
		name      string
		got, want int
	}{
		{"raw rows per day", rawPerDay, 86_400_000},
		{"raw rows for 7 days", rawWeek, 604_800_000},
		{"hourly rollup rows for 7 days", hourlyWeek, 84_000},
		{"reduction factor", rawWeek / hourlyWeek, 7_200},
		{"minute rollup rows per day", minutePerDay, 720_000},
		{"minute reduction", rawPerDay / minutePerDay, 120},
		{"hours in 7 days", hoursPerDay * days, 168},
		{"events per hour", eventsPerSecond * 3_600, 3_600_000},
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
		"604,800,000", "604.800.000", "84,000", "84.000", "7,200", "7.200", "720,000", "720.000", "86,400,000", "86.400.000", "120 times", "120-mal", "168 x 500",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
