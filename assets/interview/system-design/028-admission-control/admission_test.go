// Every number in exercise.json is computed here. If you change one, change both.
package admissioncontrol_test

import (
	"math"
	"os"
	"strings"
	"testing"
)

const (
	cores               = 32
	dashboardQPS        = 300
	dashboardCPUMillis  = 40
	heavyQueries        = 10
	heavyCoresEach      = 8
	heavyCPUSeconds     = 20
	heavyLimit          = 2
	queueTimeoutMillis  = 4_000
	millisPerSecond     = 1_000
	heavyWallMillis     = heavyCPUSeconds * millisPerSecond / heavyCoresEach
	globalLimit         = 8
	sampleDivisor       = 10
	estimatedCPUSeconds = 4
)

func TestAdmissionNumbers(t *testing.T) {
	dashboardCores := dashboardQPS * dashboardCPUMillis / millisPerSecond
	heavyDemand := heavyQueries * heavyCoresEach
	share := float64(cores*dashboardCores) / float64(dashboardCores+heavyDemand)
	admitted := 0
	for index := range heavyQueries {
		startMillis := index / heavyLimit * heavyWallMillis
		if startMillis <= queueTimeoutMillis {
			admitted++
		}
	}
	checks := []struct {
		name      string
		got, want int
	}{
		{"dashboard cores", dashboardCores, 12},
		{"heavy demand cores", heavyDemand, 80},
		{"heavy wall millis", heavyWallMillis, 2_500},
		{"heavy cores at limit", heavyLimit * heavyCoresEach, 16},
		{"free cores for dashboards", cores - heavyLimit*heavyCoresEach, 16},
		{"admitted", admitted, 4},
		{"rejected", heavyQueries - admitted, 6},
		{"rejected percent", (heavyQueries - admitted) * 100 / heavyQueries, 60},
		{"queued dashboards in global design", dashboardQPS * heavyWallMillis / millisPerSecond, 750},
		{"sample cpu seconds", heavyCPUSeconds / sampleDivisor, 2},
		{"underestimate factor", heavyCPUSeconds / estimatedCPUSeconds, 5},
		{"last query wait seconds", (heavyQueries/heavyLimit - 1) * heavyWallMillis / millisPerSecond, 10},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	if math.Abs(share-4.17) > 0.01 || math.Abs(float64(dashboardCores)/share-2.9) > 0.05 {
		t.Errorf("share %.2f, slowdown %.2f", share, float64(dashboardCores)/share)
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"4.17 cores", "4,17 Kerne", "80 cores", "80 Kerne", "12 cores", "12 Kerne", "16 cores", "16 Kerne",
		"2.5 seconds", "2,5 Sekunden", "4 run and 6 are rejected", "laufen 4, und 6", "60 percent", "60 Prozent", "750", "10 seconds", "10 Sekunden",
		"2 CPU-seconds", "2 CPU-Sekunden", "5 times", "fünffach",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
