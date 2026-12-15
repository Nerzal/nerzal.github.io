//go:build practice

package practice

import (
	"encoding/json"
	"os"
	"testing"
)

type testCase struct {
	Name        string   `json:"name"`
	MaxAttempts int      `json:"maxAttempts"`
	BaseMillis  int      `json:"baseMillis"`
	MaxMillis   int      `json:"maxMillis"`
	Retryable   []string `json:"retryable"`
	Attempt     int      `json:"attempt"`
	Kind        string   `json:"kind"`
	WantWait    int      `json:"wantWait"`
	WantRetry   bool     `json:"wantRetry"`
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

func TestNextWait(t *testing.T) {
	for _, current := range loadCases(t, "../cases.json") {
		t.Run(current.Name, func(t *testing.T) {
			policy := Policy{MaxAttempts: current.MaxAttempts, BaseMillis: current.BaseMillis, MaxMillis: current.MaxMillis, Retryable: current.Retryable}
			wait, retry := NextWait(policy, current.Attempt, current.Kind)
			if wait != current.WantWait || retry != current.WantRetry {
				t.Errorf("NextWait(%+v, %d, %q) = (%d, %t), want (%d, %t)", policy, current.Attempt, current.Kind, wait, retry, current.WantWait, current.WantRetry)
			}
		})
	}
}
