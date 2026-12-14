// Every number in exercise.json is computed here. If you change one, change both.
package backfillatscale_test

import (
	"os"
	"strings"
	"testing"
)

const (
	days            = 90
	rowsPerDay      = 200_000_000
	capacity        = 100_000
	headroomPercent = 20
	liveRows        = 60_000
	dedicatedRate   = 50_000
	checkpointRows  = 1_000_000
	secondsPerHour  = 3_600
	targetHours     = 168
	nightHours      = 8
	nightSpareRows  = 60_000
)

func TestBackfillNumbers(t *testing.T) {
	total := days * rowsPerDay
	spare := capacity*(100-headroomPercent)/100 - liveRows
	liveSeconds := total / spare
	dedicatedSeconds := total / dedicatedRate
	checks := []struct {
		name      string
		got, want int
	}{
		{"total rows", total, 18_000_000_000},
		{"spare rows per second", spare, 20_000},
		{"live cluster seconds", liveSeconds, 900_000},
		{"live cluster hours", liveSeconds / secondsPerHour, 250},
		{"miss in hours", liveSeconds/secondsPerHour - targetHours, 82},
		{"dedicated seconds", dedicatedSeconds, 360_000},
		{"dedicated hours", dedicatedSeconds / secondsPerHour, 100},
		{"hours to spare", targetHours - dedicatedSeconds/secondsPerHour, 68},
		{"chunk seconds on live", rowsPerDay / spare, 10_000},
		{"checkpoint seconds on live", checkpointRows / spare, 50},
		{"rows per night", nightHours * secondsPerHour * nightSpareRows, 1_728_000_000},
		{"nights tenths", total * 10 / (nightHours * secondsPerHour * nightSpareRows), 104},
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
		"18,000,000,000", "18.000.000.000", "20,000 rows per second", "20.000 Zeilen pro Sekunde", "900,000 seconds", "900.000 Sekunden",
		"250 hours", "250 Stunden", "360,000 seconds", "360.000 Sekunden", "100 hours", "100 Stunden", "82 hours", "82 Stunden",
		"68 hours", "68 Stunden", "50 seconds", "50 Sekunden", "10,000-second", "10.000 Sekunden", "1,728,000,000", "1.728.000.000", "10.4", "10,4",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
