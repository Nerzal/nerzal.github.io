// Every number in exercise.json is computed here. If you change one, change both.
package failover_test

import (
	"os"
	"strings"
	"testing"
)

const (
	requestsPerSecond = 900
	nodes             = 3
	healthyMillis     = 80
	timeoutMillis     = 800
	deadlineMillis    = 2_000
	poolSize          = 120
	breakerWindow     = 20
	checkIntervalSecs = 2
	checkFailures     = 3
	hedgePercent      = 5
	millisPerSecond   = 1_000
	attempts          = 3
)

func TestFailoverNumbers(t *testing.T) {
	perNode := requestsPerSecond / nodes
	remaining := deadlineMillis
	var budget []int
	for range attempts {
		attempt := min(timeoutMillis, remaining)
		budget = append(budget, attempt)
		remaining -= attempt
	}
	checks := []struct {
		name      string
		got, want int
	}{
		{"per node", perNode, 300},
		{"stuck connections", perNode * timeoutMillis / millisPerSecond, 240},
		{"healthy connections", perNode * healthyMillis / millisPerSecond, 24},
		{"all traffic charged", requestsPerSecond * timeoutMillis / millisPerSecond, 720},
		{"pool fills after ms", poolSize * millisPerSecond / perNode, 400},
		{"attempt 1", budget[0], 800},
		{"attempt 2", budget[1], 800},
		{"attempt 3", budget[2], 400},
		{"naive worst case", attempts * timeoutMillis, 2_400},
		{"over deadline", attempts*timeoutMillis - deadlineMillis, 400},
		{"breaker reaction ms", breakerWindow * millisPerSecond / perNode, 66},
		{"health check detection s", checkIntervalSecs * checkFailures, 6},
		{"hedge extra rps", requestsPerSecond * hedgePercent / 100, 45},
		{"hedge all rps", requestsPerSecond * 2, 1_800},
		{"survivor load after hedge-all", requestsPerSecond * 2 / (nodes - 1), 900},
		{"survivor share", requestsPerSecond / (nodes - 1), 450},
		{"global error percent", 100 / nodes, 33},
		{"hedge-all survivor factor", 900 / perNode, 3},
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
		"240 connections", "240 Verbindungen", "24 connections", "24 Verbindungen", "720", "120", "0.4 s", "0,4 s", "800 ms + 800 ms + 400 ms", "2,400 ms", "2.400 ms",
		"400 ms", "66 ms", "6 s", "45 extra requests", "45 zusätzliche Anfragen", "1,800", "1.800", "900 per second", "900 pro Sekunde", "33 percent", "33 Prozent",
		"450 queries", "450 Abfragen", "5 percent", "5 Prozent",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
