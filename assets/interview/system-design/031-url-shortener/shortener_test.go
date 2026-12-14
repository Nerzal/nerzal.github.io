// Every number in exercise.json is computed here. If you change one, change both.
package urlshortener_test

import (
	"os"
	"strings"
	"testing"
)

const (
	newLinksPerMonth = 100_000_000
	monthsPerYear    = 12
	retentionYears   = 5
	recordBytes      = 500
	readsPerWrite    = 100
	secondsPerMonth  = 30 * 24 * 3600
	base             = 62
	rangeSize        = 1_000
	bytesPerTerabyte = 1_000_000_000_000
)

func power(value, exponent int) int {
	result := 1
	for range exponent {
		result *= value
	}
	return result
}

func TestShortenerNumbers(t *testing.T) {
	links := newLinksPerMonth * monthsPerYear * retentionYears
	writesPerSecond := (newLinksPerMonth/secondsPerMonth + 5) / 10 * 10
	fullTableClashPercent := links * 100 / power(base, 6)
	checks := []struct {
		name      string
		got, want int
	}{
		{"links", links, 6_000_000_000},
		{"codes with 6 chars", power(base, 6), 56_800_235_584},
		{"codes with 5 chars", power(base, 5), 916_132_832},
		{"storage terabytes", links * recordBytes / bytesPerTerabyte, 3},
		{"writes per second rounded to tens", writesPerSecond, 40},
		{"reads per second", writesPerSecond * readsPerWrite, 4_000},
		{"clash percent at full table", fullTableClashPercent, 10},
		{"base64 growth percent", (4 - 3) * 100 / 3, 33},
		{"links per allocator call", rangeSize, 1_000},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	if power(base, 5) >= links || power(base, 6) < links {
		t.Error("6 characters must be the shortest length that holds all links")
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"6 billion", "6 Milliarden", "56,800,235,584", "56.800.235.584", "916,132,832", "3 TB", "4,000", "4.000",
		"about 10 percent", "etwa 10 Prozent", "33 percent", "33 Prozent", "1,000 IDs", "1.000 IDs",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
