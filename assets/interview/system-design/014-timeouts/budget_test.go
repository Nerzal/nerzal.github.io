// Every number in exercise.json is computed here. If you change one, change both.
package timeouts_test

import (
	"os"
	"strings"
	"testing"
	"time"
)

const (
	callerDeadline    = 2_000 * time.Millisecond
	validationSpent   = 300 * time.Millisecond
	responseReserve   = 100 * time.Millisecond
	maxConnections    = 10_000
	readHeaderTimeout = 5 * time.Second
	globalTimeout     = 30 * time.Second
	requestsPerSecond = 1_000
)

func TestTimeoutNumbers(t *testing.T) {
	abandonedSeconds := int((globalTimeout - callerDeadline) / time.Second)
	checks := []struct {
		name      string
		got, want int
	}{
		{"database budget ms", int((callerDeadline - validationSpent - responseReserve).Milliseconds()), 1_600},
		{"attacker connections per second", maxConnections / int(readHeaderTimeout.Seconds()), 2_000},
		{"abandoned seconds", abandonedSeconds, 28},
		{"abandoned requests", abandonedSeconds * requestsPerSecond, 28_000},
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
		"1,600 ms", "1.600 ms", "2,000 new connections", "2.000 neue Verbindungen", "28,000", "28.000", "2,000 - 300 - 100", "pkg.go.dev/net/http",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
