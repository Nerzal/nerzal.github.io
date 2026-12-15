//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name    string `json:"name"`
	Sizes   []int  `json:"sizes"`
	Batches int    `json:"batches"`
	Want    int    `json:"want"`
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

func TestMinimumCapacity(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := MinimumCapacity(current.Sizes, current.Batches)
			if got != current.Want {
				t.Errorf("MinimumCapacity(%v, %v) = %d, want %d", current.Sizes, current.Batches, got, current.Want)
			}
		})
	}
}
