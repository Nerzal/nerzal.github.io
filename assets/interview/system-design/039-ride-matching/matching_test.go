// Every number in exercise.json is computed here. If you change one, change both.
package ridematching_test

import (
	"os"
	"strings"
	"testing"
)

const (
	drivers          = 1_000_000
	updateSeconds    = 4
	updateBytes      = 100
	cityDrivers      = 100_000
	cityKilometres   = 50
	cells            = cityKilometres * cityKilometres
	searchedCells    = 9
	bytesPerMegabyte = 1_000_000
)

func TestMatchingNumbers(t *testing.T) {
	updatesPerSecond := drivers / updateSeconds
	driversPerCell := cityDrivers / cells
	checks := []struct {
		name      string
		got, want int
	}{
		{"updates per second", updatesPerSecond, 250_000},
		{"ingest MB per second", updatesPerSecond * updateBytes / bytesPerMegabyte, 25},
		{"cells", cells, 2_500},
		{"drivers per cell", driversPerCell, 40},
		{"candidates", driversPerCell * searchedCells, 360},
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
		"250,000", "250.000", "25 MB", "2,500 cells", "2.500 Zellen", "40 drivers per cell", "40 Fahrer pro Zelle", "360 candidates", "360 Kandidaten",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
