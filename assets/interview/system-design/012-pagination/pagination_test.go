// Every number in exercise.json is computed here. If you change one, change both.
package pagination_test

import (
	"os"
	"strings"
	"testing"
)

const (
	tableRows = 1_000_000
	pageSize  = 1_000
	pages     = tableRows / pageSize
)

// offsetRowsRead is what the database reads for a full export: page n reads n x pageSize rows.
func offsetRowsRead() int {
	total := 0
	for page := 1; page <= pages; page++ {
		total += page * pageSize
	}
	return total
}

func TestPaginationNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"pages", pages, 1_000},
		{"offset total rows read", offsetRowsRead(), 500_500_000},
		{"offset times table size", offsetRowsRead() / tableRows, 500},
		{"keyset total rows read", pages * pageSize, 1_000_000},
		{"last offset page reads", pages * pageSize, 1_000_000},
		{"average page", offsetRowsRead() / pages, 500_500},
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
		"500,500,000", "500.500.000", "1,000,000", "1.000.000", "1,000 rows", "1.000 Zeilen", "500 times", "500-Fache",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
