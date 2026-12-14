// Every number in exercise.json is computed here. If you change one, change both.
package observability_test

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	operations       = 6
	statuses         = 3
	nodes            = 10
	tables           = 500
	bucketsWithInf   = 12
	histogramSeries  = bucketsWithInf + 2 // plus sum and count
	instances        = 50
	seriesBudget     = 5_000
	rowsPerSecond    = 1_000_000
	batchRows        = 100_000
	logLineBytes     = 200
	fastMillis       = 10
	slowMillis       = 1_000
	fastRequests     = 98
	slowRequests     = 2
	bytesPerMegabyte = 1_000_000
)

func TestObservabilityNumbers(t *testing.T) {
	combinations := operations * statuses * nodes
	series := combinations * histogramSeries
	withTable := series * tables
	batchesPerSecond := rowsPerSecond / batchRows
	requests := fastRequests + slowRequests
	meanTenths := (fastRequests*fastMillis + slowRequests*slowMillis) * 10 / requests
	sorted := slices.Repeat([]int{fastMillis}, fastRequests)
	sorted = append(sorted, slices.Repeat([]int{slowMillis}, slowRequests)...)
	checks := []struct {
		name      string
		got, want int
	}{
		{"histogram series", histogramSeries, 14},
		{"combinations", combinations, 180},
		{"series per process", series, 2_520},
		{"without node", operations * statuses * histogramSeries, 252},
		{"added instead of multiplied", (operations + statuses + nodes) * histogramSeries, 266},
		{"fleet series", series * instances, 126_000},
		{"with table label", withTable, 1_260_000},
		{"over budget factor", withTable / seriesBudget, 252},
		{"mean x10 ms", meanTenths, 298},
		{"p99 nearest rank ms", sorted[(99*requests+99)/100-1], 1_000},
		{"spans per second", batchesPerSecond, 10},
		{"log MB/s per row", rowsPerSecond * logLineBytes / bytesPerMegabyte, 200},
		{"log KB/s per batch", batchesPerSecond * logLineBytes / 1_000, 2},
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
		"2,520", "2.520", "180", "252", "266", "126,000", "126.000", "1,260,000", "1.260.000", "5,000", "5.000", "29.8 ms", "29,8 ms", "1,000 ms", "1.000 ms",
		"10 spans", "10 Spans", "200 MB/s", "2 KB/s", "14 series", "14 Serien",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
