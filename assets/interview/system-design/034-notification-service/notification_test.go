// Every number in exercise.json is computed here. If you change one, change both.
package notificationservice_test

import (
	"os"
	"strings"
	"testing"
)

const (
	campaignRecipients = 12_000_000
	campaignSeconds    = 600
	sendsPerWorker     = 500
	retryAttempts      = 5
)

func TestNotificationNumbers(t *testing.T) {
	sendsPerSecond := campaignRecipients / campaignSeconds
	backoffTotal, wait := 0, 1
	for range retryAttempts {
		backoffTotal += wait
		wait *= 2
	}
	checks := []struct {
		name      string
		got, want int
	}{
		{"sends per second", sendsPerSecond, 20_000},
		{"workers", sendsPerSecond / sendsPerWorker, 40},
		{"backoff total seconds", backoffTotal, 31},
		{"minutes with 4 workers", campaignRecipients / (4 * sendsPerWorker) / 60, 100},
		{"minutes with 20 workers", campaignRecipients / (20 * sendsPerWorker) / 60, 20},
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
		"20,000", "20.000", "40 workers", "40 Worker", "31 seconds", "31 Sekunden", "100 minutes", "100 Minuten", "20 minutes", "20 Minuten",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
