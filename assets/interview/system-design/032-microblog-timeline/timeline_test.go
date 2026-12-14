// Every number in exercise.json is computed here. If you change one, change both.
package microblogtimeline_test

import (
	"os"
	"strings"
	"testing"
)

const (
	users              = 200_000_000
	opensPerDay        = 10
	secondsPerDay      = 86_400
	postsPerSecond     = 5_000
	averageFollowers   = 200
	followedAccounts   = 300
	celebrityFollowers = 50_000_000
	insertsPerSecond   = 100_000
	timelineEntries    = 800
	entryBytes         = 8
	bytesPerTerabyte   = 1_000_000_000_000
)

func TestTimelineNumbers(t *testing.T) {
	opensPerSecond := users * opensPerDay / secondsPerDay
	checks := []struct {
		name      string
		got, want int
	}{
		{"celebrity fan-out seconds", celebrityFollowers / insertsPerSecond, 500},
		{"inserts per second", postsPerSecond * averageFollowers, 1_000_000},
		{"opens per second rounded to thousands", (opensPerSecond + 500) / 1_000 * 1_000, 23_000},
		{"lookups per second in millions", (opensPerSecond*followedAccounts + 500_000) / 1_000_000, 7},
		{"timeline storage in hundredths of a terabyte", users * timelineEntries * entryBytes * 100 / bytesPerTerabyte, 128},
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
		"500 seconds", "500 Sekunden", "1,000,000 inserts", "1.000.000 Inserts", "23,000", "23.000",
		"7 million lookups", "7 Millionen Lookups", "1.28 TB", "1,28 TB", "50,000,000 / 100,000 = 500", "50.000.000 / 100.000 = 500",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
