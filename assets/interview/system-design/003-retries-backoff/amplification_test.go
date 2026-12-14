// Every number in exercise.json is computed here. If you change one, change both.
package retriesbackoff_test

import (
	"os"
	"strings"
	"testing"
	"time"
)

const (
	layers           = 3
	attemptsPerLayer = 3
	baseDelay        = 100 * time.Millisecond
	delayCap         = 5 * time.Second
	retriesForSum    = 5
	baseRate         = 1_000
	budgetPercent    = 10
	clients          = 10_000
)

func power(base, exponent int) int {
	result := 1
	for range exponent {
		result *= base
	}
	return result
}

func delay(retry int) time.Duration {
	return min(delayCap, baseDelay<<retry)
}

func TestRetryNumbers(t *testing.T) {
	var total time.Duration
	for retry := range retriesForSum {
		total += delay(retry)
	}
	checks := []struct {
		name      string
		got, want int
	}{
		{"amplification", power(attemptsPerLayer, layers), 27},
		{"four layers", power(attemptsPerLayer, layers+1), 81},
		{"additive mistake", layers * attemptsPerLayer, 9},
		{"max wait ms", int(total.Milliseconds()), 3_100},
		{"mean wait ms with full jitter", int(total.Milliseconds()) / 2, 1_550},
		{"cap reached ms", int(delay(10).Milliseconds()), 5_000},
		{"budget rate", baseRate + baseRate*budgetPercent/100, 1_100},
		{"unbudgeted rate", baseRate * attemptsPerLayer, 3_000},
		{"outage load", baseRate * power(attemptsPerLayer, layers), 27_000},
		{"jitter per ms", clients / int(baseDelay.Milliseconds()), 100},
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
		"27 calls", "27 Aufrufe", "81", "9 calls", "9 Aufrufe", "3,100 ms", "3.100 ms", "1,550 ms", "1.550 ms", "1,100 requests", "1.100 Anfragen",
		"3,000 requests", "3.000 Anfragen", "27,000", "27.000", "10,000", "10.000", "100 requests per millisecond", "100 Anfragen pro Millisekunde", "5 s",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
