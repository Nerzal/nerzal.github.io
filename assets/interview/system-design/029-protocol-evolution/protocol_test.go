// Every number in exercise.json is computed here. If you change one, change both.
package protocolevolution_test

import (
	"os"
	"strings"
	"testing"
)

const (
	deployments        = 5_000
	legacyDeployments  = 400
	upgradesPerMonth   = 40
	releaseMonths      = 3
	supportedVersions  = 4
	serverVersionsLive = 2
	optionalFeatures   = 6
	headerBytes        = 16
	requestsPerSecond  = 10_000
)

func TestProtocolNumbers(t *testing.T) {
	checks := []struct {
		name      string
		got, want int
	}{
		{"legacy percent", legacyDeployments * 100 / deployments, 8},
		{"months until version 1 is gone", legacyDeployments / upgradesPerMonth, 10},
		{"window months", supportedVersions * releaseMonths, 12},
		{"flag combinations", 1 << optionalFeatures, 64},
		{"flag test runs", optionalFeatures * 2, 12},
		{"client server pairs", supportedVersions * serverVersionsLive, 8},
		{"header bytes per second", headerBytes * requestsPerSecond, 160_000},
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
		"5,000", "5.000", "400 deployments", "400 Deployments", "8 percent", "8 Prozent", "10 months", "10 Monate", "12 months", "12 Monate",
		"2^6 = 64", "12 runs", "12 Läufe", "4 x 2 = 8", "160,000 bytes", "160.000 Bytes",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
