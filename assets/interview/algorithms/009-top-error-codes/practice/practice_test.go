//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type testCase struct {
	Name  string   `json:"name"`
	Codes []string `json:"codes"`
	K     int      `json:"k"`
	Want  []string `json:"want"`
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

func TestTopCodes(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := TopCodes(current.Codes, current.K)
			if !slices.Equal(got, current.Want) {
				t.Errorf("TopCodes(%v, %d) = %v, want %v", current.Codes, current.K, got, current.Want)
			}
		})
	}
}
