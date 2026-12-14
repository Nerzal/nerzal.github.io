// Every number in exercise.json is computed here. If you change one, change both.
package webcrawler_test

import (
	"math"
	"os"
	"strings"
	"testing"
)

const (
	pagesPerMonth     = 1_000_000_000
	secondsPerMonth   = 30 * 24 * 3600
	fetchMillis       = 500
	pageKilobytes     = 100
	hostPages         = 100_000
	secondsPerHour    = 3_600
	falsePositiveRate = 0.01
	exactHashBytes    = 8
)

func TestCrawlerNumbers(t *testing.T) {
	pagesPerSecond := (pagesPerMonth/secondsPerMonth + 50) / 100 * 100
	bitsPerURL := -math.Log(falsePositiveRate) / (math.Ln2 * math.Ln2)
	filterGB := bitsPerURL * pagesPerMonth / 8 / 1e9
	checks := []struct {
		name      string
		got, want float64
	}{
		{"pages per second rounded to hundreds", float64(pagesPerSecond), 400},
		{"concurrent fetches", float64(pagesPerSecond * fetchMillis / 1000), 200},
		{"terabytes per month", float64(pagesPerMonth * pageKilobytes / 1_000_000_000), 100},
		{"hours for one big host", math.Round(float64(hostPages) / secondsPerHour), 28},
		{"bits per URL at 1 percent", math.Round(bitsPerURL*10) / 10, 9.6},
		{"Bloom filter GB", math.Round(filterGB*10) / 10, 1.2},
		{"exact hash GB", float64(pagesPerMonth * exactHashBytes / 1_000_000_000), 8},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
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
		"400 per s x 0.5 s = 200", "400 pro s x 0,5 s = 200", "100 TB", "28 hours", "28 Stunden", "9.6 bits", "9,6 Bit", "1.2 GB", "1,2 GB", "8 GB", "24 hours", "24 Stunden",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
