// Every number in exercise.json is computed here. If you change one, change both.
package tabledesign_test

import (
	"os"
	"strings"
	"testing"
)

const (
	eventsPerSecond   = 100_000
	eventBytes        = 500
	secondsPerDay     = 86_400
	compressionRatio  = 10 // assumption, to be measured with real data
	retentionDays     = 30
	replicas          = 2
	tenants           = 1_000
	servicesPerTenant = 50
	minutesPerDay     = 24 * 60
	bytesPerGigabyte  = 1_000_000_000
	bytesPerMegabyte  = 1_000_000
	quarterHourSecs   = 15 * 60
	optimisticRatio   = 100
)

func TestStorageNumbers(t *testing.T) {
	bytesPerSecond := eventsPerSecond * eventBytes
	rawDay := bytesPerSecond * secondsPerDay
	compressedDay := rawDay / compressionRatio
	retained := compressedDay * retentionDays
	checks := []struct {
		name      string
		got, want int
	}{
		{"MB/s", bytesPerSecond / bytesPerMegabyte, 50},
		{"raw GB/day", rawDay / bytesPerGigabyte, 4_320},
		{"compressed GB/day", compressedDay / bytesPerGigabyte, 432},
		{"retained GB", retained / bytesPerGigabyte, 12_960},
		{"replicated GB", retained * replicas / bytesPerGigabyte, 25_920},
		{"uncompressed 30 days GB", rawDay * retentionDays / bytesPerGigabyte, 129_600},
		{"optimistic 30 days GB", rawDay / optimisticRatio * retentionDays / bytesPerGigabyte, 1_296},
		{"series", tenants * servicesPerTenant, 50_000},
		{"minute partitions", retentionDays * minutesPerDay, 43_200},
		{"quarter hour GB raw", bytesPerSecond * quarterHourSecs / bytesPerGigabyte, 45},
		{"tenant share per mille", 1_000 / tenants, 1},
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
		"50 MB/s", "4.32 TB", "4,32 TB", "432 GB", "12.96 TB", "12,96 TB", "25.92 TB", "25,92 TB", "129.6 TB", "129,6 TB", "1.3 TB", "1,3 TB",
		"50,000", "50.000", "43,200", "43.200", "45 GB", "10:1", "100:1", "0.1 percent", "0,1 Prozent",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
