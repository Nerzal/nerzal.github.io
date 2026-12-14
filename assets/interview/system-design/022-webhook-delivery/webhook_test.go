// Every number in exercise.json is computed here. If you change one, change both.
package webhookdelivery_test

import (
	"os"
	"strings"
	"testing"
)

const (
	slowEventsPerSecond = 40
	timeoutSeconds      = 10
	poolWorkers         = 200
	endpointCap         = 4
	secondsPerHour      = 3_600
	baseDelaySeconds    = 30
	retries             = 8
	replayWindowSeconds = 300
)

func TestWebhookNumbers(t *testing.T) {
	var totalBackoff int
	delay := baseDelaySeconds
	for range retries {
		totalBackoff += delay
		delay *= 2
	}
	drainedPerHour := endpointCap * secondsPerHour / timeoutSeconds
	checks := []struct {
		name      string
		got, want int
	}{
		{"workers needed", slowEventsPerSecond * timeoutSeconds, 400},
		{"pool shortfall", slowEventsPerSecond*timeoutSeconds - poolWorkers, 200},
		{"backlog growth per hour", slowEventsPerSecond*secondsPerHour - drainedPerHour, 142_560},
		{"total backoff seconds", totalBackoff, 7_650},
		{"drain tenths per second", endpointCap * 10 / timeoutSeconds, 4},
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
		"400 workers", "400 Worker", "40 events per second", "40 Events pro Sekunde", "0.4 events per second", "0,4 Events pro Sekunde",
		"142,560", "142.560", "7,650 seconds", "7.650 Sekunden", "300 seconds", "300 Sekunden", "pool of 200", "Pool von 200",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
