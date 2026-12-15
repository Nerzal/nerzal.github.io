//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name       string `json:"name"`
	Timestamps []int  `json:"timestamps"`
	Start      int    `json:"start"`
	Want       int    `json:"want"`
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

func TestFirstAtLeast(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := FirstAtLeast(current.Timestamps, current.Start)
			if got != current.Want {
				t.Errorf("FirstAtLeast(%v, %v) = %d, want %d", current.Timestamps, current.Start, got, current.Want)
			}
		})
	}
}
