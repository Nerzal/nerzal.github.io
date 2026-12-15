//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type testCase struct {
	Name  string `json:"name"`
	Loads []int  `json:"loads"`
	Want  []int  `json:"want"`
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

func TestDaysUntilHigher(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := DaysUntilHigher(current.Loads)
			if !slices.Equal(got, current.Want) {
				t.Errorf("DaysUntilHigher(%v) = %v, want %v", current.Loads, got, current.Want)
			}
		})
	}
}
