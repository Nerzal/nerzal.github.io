//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name  string   `json:"name"`
	Nodes int      `json:"nodes"`
	Links [][2]int `json:"links"`
	Want  int      `json:"want"`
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

func TestCountSegments(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := CountSegments(current.Nodes, current.Links)
			if got != current.Want {
				t.Errorf("CountSegments(%d, %v) = %d, want %d", current.Nodes, current.Links, got, current.Want)
			}
		})
	}
}
