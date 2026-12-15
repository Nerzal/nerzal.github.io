//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name string   `json:"name"`
	Grid []string `json:"grid"`
	Want int      `json:"want"`
}

func loadCases(t *testing.T, path string) []testCase {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []testCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestStepsToGoal(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := StepsToGoal(current.Grid)
			if got != current.Want {
				t.Errorf("StepsToGoal(%q) = %d, want %d", current.Grid, got, current.Want)
			}
		})
	}
}
