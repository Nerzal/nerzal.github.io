//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name   string `json:"name"`
	Values []int  `json:"values"`
	Target int    `json:"target"`
	Want   int    `json:"want"`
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

func TestCountStretches(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := CountStretches(current.Values, current.Target)
			if got != current.Want {
				t.Errorf("CountStretches(%v, %d) = %d, want %d", current.Values, current.Target, got, current.Want)
			}
		})
	}
}
