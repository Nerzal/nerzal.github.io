// Every number in exercise.json is computed here. If you change one, change both.
package chatservice_test

import (
	"os"
	"strings"
	"testing"
)

const (
	concurrentUsers   = 50_000_000
	socketsPerGateway = 100_000
	pollSeconds       = 2
	socketKilobytes   = 10
	reconnectSeconds  = 30
	kilobytesPerGB    = 1_000_000
)

func TestChatNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"gateways", concurrentUsers / socketsPerGateway, 500},
		{"poll requests per second", concurrentUsers / pollSeconds, 25_000_000},
		{"gateway memory GB", socketsPerGateway * socketKilobytes / kilobytesPerGB, 1},
		{"reconnects per second", socketsPerGateway / reconnectSeconds, 3_333},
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
		"500 gateways", "500 Gateways", "50,000,000 / 100,000 = 500", "50.000.000 / 100.000 = 500",
		"25,000,000", "25.000.000", "1 GB", "3,333", "3.333",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
