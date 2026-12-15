//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type testCase struct {
	Name    string `json:"name"`
	Amounts []int  `json:"amounts"`
	Target  int    `json:"target"`
	Want    []int  `json:"want"`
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

func TestPairWithSum(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			first, second, found := PairWithSum(current.Amounts, current.Target)
			got := []int(nil)
			if found {
				got = []int{first, second}
			}
			if !slices.Equal(got, current.Want) {
				t.Errorf("PairWithSum(%v, %d) = %v, want %v", current.Amounts, current.Target, got, current.Want)
			}
		})
	}
}
