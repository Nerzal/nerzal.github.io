// Every number in exercise.json is computed here. If you change one, change both.
package workqueue_test

import (
	"os"
	"strings"
	"testing"
)

const (
	arrivalsPerSecond = 500
	millisPerItem     = 40
	slowMillisPerItem = 80
	headroomConsumers = 30
	shortConsumers    = 15
	backlogSeconds    = 60
	millisPerSecond   = 1_000
)

// capacity is jobs per second that the given consumers finish.
func capacity(consumers, millis int) int { return consumers * millisPerSecond / millis }

// consumersNeeded is rate x time per item, with the time in milliseconds.
func consumersNeeded(rate, millis int) int { return rate * millis / millisPerSecond }

func TestQueueNumbers(t *testing.T) {
	spare := capacity(headroomConsumers, millisPerItem) - arrivalsPerSecond
	growth := arrivalsPerSecond - capacity(shortConsumers, millisPerItem)
	checks := []struct {
		name      string
		got, want int
	}{
		{"consumers needed", consumersNeeded(arrivalsPerSecond, millisPerItem), 20},
		{"jobs per consumer per second", capacity(1, millisPerItem), 25},
		{"capacity with 30", capacity(headroomConsumers, millisPerItem), 750},
		{"spare per second", spare, 250},
		{"capacity with 15", capacity(shortConsumers, millisPerItem), 375},
		{"backlog growth per second", growth, 125},
		{"backlog after a minute", growth * backlogSeconds, 7_500},
		{"drain seconds", growth * backlogSeconds / spare, 30},
		{"consumers at 80 ms", consumersNeeded(arrivalsPerSecond, slowMillisPerItem), 40},
		{"growth at 80 ms with 30", arrivalsPerSecond - capacity(headroomConsumers, slowMillisPerItem), 125},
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
		"20 consumers", "20 Consumer", "750 jobs", "750 Jobs", "250 jobs", "250 Jobs", "375", "125", "7,500", "7.500", "30 seconds", "30 Sekunden", "500 x 0.080 = 40", "500 x 0,080 = 40",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
