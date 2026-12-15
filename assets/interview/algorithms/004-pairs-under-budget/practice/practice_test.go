//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name   string `json:"name"`
	Prices []int  `json:"prices"`
	Budget int    `json:"budget"`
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

func TestCountPairsWithinBudget(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			got := CountPairsWithinBudget(current.Prices, current.Budget)
			if got != current.Want {
				t.Errorf("CountPairsWithinBudget(%v, %v) = %d, want %d", current.Prices, current.Budget, got, current.Want)
			}
		})
	}
}
