//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type testCase struct {
	Name    string              `json:"name"`
	Needs   map[string][]string `json:"needs"`
	Want    []string            `json:"want"`
	Blocked []string            `json:"blocked"`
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

func TestOrder(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			order, blocked := Order(current.Needs)
			if !slices.Equal(order, current.Want) || !slices.Equal(blocked, current.Blocked) {
				t.Errorf("Order(%v) = %v, %v, want %v, %v", current.Needs, order, blocked, current.Want, current.Blocked)
			}
		})
	}
}
