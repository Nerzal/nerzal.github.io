//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name string   `json:"name"`
	IDs  []string `json:"ids"`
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

func TestLongestUniqueRun(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := LongestUniqueRun(current.IDs)
			if got != current.Want {
				t.Errorf("LongestUniqueRun(%v) = %d, want %d", current.IDs, got, current.Want)
			}
		})
	}
}
