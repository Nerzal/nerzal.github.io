// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

import "slices"

// Policy describes when and how long to wait before the next try.
type Policy struct {
	MaxAttempts int
	BaseMillis  int
	MaxMillis   int
	Retryable   []string
}

// NextWait decides what happens after attempt number attempt failed with the given error kind.
func NextWait(policy Policy, attempt int, kind string) (waitMillis int, retry bool) {
	if attempt > policy.MaxAttempts || !slices.Contains(policy.Retryable, kind) {
		return 0, false
	}
	wait := policy.BaseMillis
	for step := 1; step < attempt && wait < policy.MaxMillis; step++ {
		wait *= 2
	}
	return min(wait, policy.MaxMillis), true
}
