// Every number in exercise.json is computed here. If you change one, change both.
package onlineschemamigration_test

import (
	"os"
	"strings"
	"testing"
)

const (
	rows            = 120_000_000
	batchRows       = 10_000
	batchMillis     = 250
	millisPerSecond = 1_000
	secondsPerMin   = 60
	instances       = 10
	replaceSeconds  = 30
	writesPerSecond = 400
)

func TestMigrationNumbers(t *testing.T) {
	batches := rows / batchRows
	backfillSeconds := batches * batchMillis / millisPerSecond
	mixedSeconds := instances * replaceSeconds
	checks := []struct {
		name      string
		got, want int
	}{
		{"batches", batches, 12_000},
		{"backfill seconds", backfillSeconds, 3_000},
		{"backfill minutes", backfillSeconds / secondsPerMin, 50},
		{"mixed version seconds", mixedSeconds, 300},
		{"rows written by old instances", mixedSeconds * writesPerSecond, 120_000},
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
		"120,000,000", "120.000.000", "12,000", "12.000", "10,000 rows", "10.000 Zeilen", "50 minutes", "50 Minuten",
		"300 seconds", "300 Sekunden", "120,000 rows", "120.000 Zeilen", "400 writes per second", "400 Schreibvorgängen pro Sekunde",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
