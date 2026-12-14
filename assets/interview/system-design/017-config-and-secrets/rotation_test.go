// Every number in exercise.json is computed here. If you change one, change both.
package configandsecrets_test

import (
	"os"
	"strings"
	"testing"
	"time"
)

const (
	pods             = 20
	secondsPerPod    = 30
	rotationDays     = 90
	marginHour       = time.Hour
	secondsPerMinute = 60
)

func TestRotationNumbers(t *testing.T) {
	window := pods * secondsPerPod
	checks := []struct {
		name      string
		got, want int
	}{
		{"rollout seconds", window, 600},
		{"rollout minutes", window / secondsPerMinute, 10},
		{"rotation days", rotationDays, 90},
		{"margin seconds", int(marginHour.Seconds()), 3_600},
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
		"600 seconds", "600 Sekunden", "10 minutes", "10 Minuten", "20 pods x 30 s = 600 s", "20 Pods x 30 s = 600 s", "90 days", "90 Tage", "1 hour", "1 Stunde",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
