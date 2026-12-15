//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type testCase struct {
	Name    string   `json:"name"`
	Windows [][2]int `json:"windows"`
	Want    [][2]int `json:"want"`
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

func TestMergeWindows(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := MergeWindows(current.Windows)
			if !slices.Equal(got, current.Want) {
				t.Errorf("MergeWindows(%v) = %v, want %v", current.Windows, got, current.Want)
			}
		})
	}
}
