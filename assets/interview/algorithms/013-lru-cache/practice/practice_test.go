//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name     string  `json:"name"`
	Capacity int     `json:"capacity"`
	Ops      [][]any `json:"ops"`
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

func TestCache(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			cache := New(current.Capacity)
			for step, operation := range current.Ops {
				key := int(operation[1].(float64))
				if operation[0] == "put" {
					cache.Put(key, int(operation[2].(float64)))
					continue
				}
				got, found := cache.Get(key)
				if operation[2] == nil {
					if found {
						t.Errorf("step %d: Get(%d) = %d, want a miss", step, key, got)
					}
				} else if want := int(operation[2].(float64)); !found || got != want {
					t.Errorf("step %d: Get(%d) = (%d, %t), want %d", step, key, got, found, want)
				}
			}
		})
	}
}
