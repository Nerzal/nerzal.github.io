//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name              string  `json:"name"`
	Capacity          int     `json:"capacity"`
	RefillEveryMillis int     `json:"refillEveryMillis"`
	Start             int     `json:"start"`
	Calls             [][]any `json:"calls"`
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

func TestBucket(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			bucket := New(current.Capacity, current.RefillEveryMillis, current.Start)
			for step, call := range current.Calls {
				now, want := int(call[0].(float64)), call[1].(bool)
				if got := bucket.Allow(now); got != want {
					t.Errorf("step %d: Allow(%d) = %t, want %t", step, now, got, want)
				}
			}
		})
	}
}
