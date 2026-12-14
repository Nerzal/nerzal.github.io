// Every number in exercise.json is computed here. If you change one, change both.
package exactlyonceish_test

import (
	"os"
	"strings"
	"testing"
)

const (
	rowsPerSecond      = 1_000_000
	batchRows          = 100_000
	secondsPerDay      = 86_400
	secondsPerHour     = 3_600
	ambiguousPerMille  = 1 // 0.1 percent
	tokenBytes         = 16
	commitIntervalSecs = 5
	bytesPerKilobyte   = 1_000
)

func TestDedupNumbers(t *testing.T) {
	insertsPerSecond := rowsPerSecond / batchRows
	insertsPerDay := insertsPerSecond * secondsPerDay
	ambiguous := insertsPerDay * ambiguousPerMille / 1_000
	tokensPerHour := insertsPerSecond * secondsPerHour
	checks := []struct {
		name      string
		got, want int
	}{
		{"inserts/s", insertsPerSecond, 10},
		{"inserts/day", insertsPerDay, 864_000},
		{"ambiguous batches/day", ambiguous, 864},
		{"duplicate rows/day", ambiguous * batchRows, 86_400_000},
		{"rows/day", rowsPerSecond * secondsPerDay, 86_400_000_000},
		{"tokens per hour", tokensPerHour, 36_000},
		{"token memory bytes", tokensPerHour * tokenBytes, 576_000},
		{"token memory KB", tokensPerHour * tokenBytes / bytesPerKilobyte, 576},
		{"replay rows", commitIntervalSecs * rowsPerSecond, 5_000_000},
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
		"864,000", "864.000", "864 ambiguous", "864 unklare", "86,400,000", "86.400.000", "86.4 million", "86,4 Millionen", "86.4 billion", "86,4 Milliarden",
		"36,000", "36.000", "576 KB", "5,000,000", "5.000.000", "0.1 percent", "0,1 Prozent", "100,000 rows", "100.000 Zeilen",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
