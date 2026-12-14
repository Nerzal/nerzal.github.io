// Every number in exercise.json is computed here. If you change one, change both.
package ingestionpipeline_test

import (
	"os"
	"strings"
	"testing"
)

const (
	rowsPerSecond     = 1_000_000
	rowBytes          = 200
	batchRows         = 100_000
	queueRows         = 200_000
	workers           = 4
	insertMillis      = 400
	stallSeconds      = 30
	outageSeconds     = 5 * 60
	bitsPerByte       = 8
	bytesPerMegabyte  = 1_000_000
	bytesPerGigabyte  = 1_000_000_000
	millisPerSecond   = 1000
	smallBatchRows    = 1_000
	bytesPerKilobyte  = 1_000
	gigabitsPerSecond = 1_000_000_000
	slowInsertMillis  = 100
)

func TestCapacityNumbers(t *testing.T) {
	bytesPerSecond := rowsPerSecond * rowBytes
	batchBytes := batchRows * rowBytes
	insertsPerSecond := rowsPerSecond / batchRows
	memoryBytes := (queueRows + workers*batchRows) * rowBytes
	checks := []struct {
		name      string
		got, want int
	}{
		{"MB/s", bytesPerSecond / bytesPerMegabyte, 200},
		{"Gbit/s x10", bytesPerSecond * bitsPerByte * 10 / gigabitsPerSecond, 16},
		{"batch MB", batchBytes / bytesPerMegabyte, 20},
		{"inserts/s", insertsPerSecond, 10},
		{"batch fill ms", batchRows * millisPerSecond / rowsPerSecond, 100},
		{"small batch inserts/s", rowsPerSecond / smallBatchRows, 1_000},
		{"small batch KB", smallBatchRows * rowBytes / bytesPerKilobyte, 200},
		{"workers needed", insertsPerSecond * insertMillis / millisPerSecond, workers},
		{"queued rows plus worker batches", queueRows + workers*batchRows, 600_000},
		{"memory MB", memoryBytes / bytesPerMegabyte, 120},
		{"memory covers ms", memoryBytes * millisPerSecond / bytesPerSecond, 600},
		{"stall GB", bytesPerSecond * stallSeconds / bytesPerGigabyte, 6},
		{"outage GB", bytesPerSecond * outageSeconds / bytesPerGigabyte, 60},
		{"per-row goroutines in flight", rowsPerSecond * slowInsertMillis / millisPerSecond, 100_000},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

// The text of the exercise must contain the computed numbers in both languages.
func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"200 MB/s", "1.6 Gbit/s", "1,6 Gbit/s", "20 MB", "10 Inserts", "10 inserts", "100 ms",
		"1,000 inserts/s", "200 KB", "1.000 Inserts/s", "120 MB", "0.6 s", "0,6 s", "600,000 rows", "600.000 Zeilen",
		"6 GB", "30 s", "60 GB", "400 ms", "4 workers", "4 Worker", "100,000 goroutines", "100.000 Goroutinen",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
