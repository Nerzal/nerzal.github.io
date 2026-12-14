// Every number in exercise.json is computed here. If you change one, change both.
package loadbalancing_test

import (
	"os"
	"strings"
	"testing"
)

const (
	backends     = 4
	cheapMillis  = 10
	heavyMillis  = 370
	cycleRequest = backends
)

// pairs returns the number of unordered pairs of distinct backends.
func pairs(n int) int { return n * (n - 1) / 2 }

func TestBalanceNumbers(t *testing.T) {
	cycleWork := (cycleRequest-1)*cheapMillis + heavyMillis
	evenShare := cycleWork / backends
	checks := []struct {
		name      string
		got, want int
	}{
		{"cycle work ms", cycleWork, 400},
		{"even share ms", evenShare, 100},
		{"backend 4 times share x10", heavyMillis * 10 / evenShare, 37},
		{"cheap backend share percent", cheapMillis * 100 / evenShare, 10},
		{"possible pairs", pairs(backends), 6},
		{"pairs with busiest", backends - 1, 3},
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
		"370 ms", "400 ms", "100 ms", "3.7 times", "3,7-Fache", "6 possible pairs", "6 mögliche Paare", "3 of them", "3 davon",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
