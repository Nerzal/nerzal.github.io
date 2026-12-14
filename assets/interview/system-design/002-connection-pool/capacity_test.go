// Every number in exercise.json is computed here. If you change one, change both.
package connectionpool_test

import (
	"os"
	"strings"
	"testing"
)

const (
	requestsPerSecond = 2_500
	holdMillis        = 40
	slowHoldMillis    = 400
	millisPerSecond   = 1_000
	headroomPercent   = 120
	serverLimit       = 1_000
	autoscaledCount   = 20
	spikeSeconds      = 2
	lifetimeSeconds   = 30 * 60
)

func TestCapacityNumbers(t *testing.T) {
	busy := requestsPerSecond * holdMillis / millisPerSecond
	poolSize := busy * headroomPercent / 100
	instances := serverLimit / poolSize
	slowThroughput := poolSize * millisPerSecond / slowHoldMillis
	checks := []struct {
		name      string
		got, want int
	}{
		{"busy connections", busy, 100},
		{"pool size", poolSize, 120},
		{"max instances", instances, 8},
		{"connections used", instances * poolSize, 960},
		{"spare connections", serverLimit - instances*poolSize, 40},
		{"throughput at 400 ms", slowThroughput, 300},
		{"backlog growth per second", requestsPerSecond - slowThroughput, 2_200},
		{"autoscaled connections", autoscaledCount * poolSize, 2_400},
		{"storm connections", requestsPerSecond * spikeSeconds, 5_000},
		{"reconnects per second x100", instances * poolSize * 100 / lifetimeSeconds, 53},
		{"wrong: ms as s", requestsPerSecond * holdMillis, 100_000},
		{"wrong: divided", requestsPerSecond / holdMillis, 62},
		{"requests per connection per second", millisPerSecond / holdMillis, 25},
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
		"100 connections", "100 Verbindungen", "= 120", "8 instances", "8 Instanzen", "960", "300 requests", "300 Anfragen",
		"2,200", "2.200", "2,400", "2.400", "5,000", "5.000", "0.53", "0,53", "100,000", "100.000", "62", "25 requests", "25 Anfragen",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
