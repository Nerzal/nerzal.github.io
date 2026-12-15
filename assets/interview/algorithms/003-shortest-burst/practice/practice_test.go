//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name      string `json:"name"`
	PerSecond []int  `json:"perSecond"`
	Threshold int    `json:"threshold"`
	Want      int    `json:"want"`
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

func TestShortestBurst(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := ShortestBurst(current.PerSecond, current.Threshold)
			if got != current.Want {
				t.Errorf("ShortestBurst(%v, %v) = %d, want %d", current.PerSecond, current.Threshold, got, current.Want)
			}
		})
	}
}
