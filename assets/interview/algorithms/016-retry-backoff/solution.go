// Package retrybackoff is the reference solution for exercise 016: exponential backoff with a cap, without jitter.
package retrybackoff

import "slices"

// Policy describes when and how long to wait before the next try.
type Policy struct {
	// MaxAttempts is the total number of tries, the first one included.
	MaxAttempts int
	// BaseMillis is the wait after the first failure. It must be at least 1.
	BaseMillis int
	// MaxMillis caps every wait.
	MaxMillis int
	// Retryable lists the error kinds that are worth another try.
	Retryable []string
}

// NextWait decides what happens after attempt number attempt (counting from 1) failed with the given error kind.
// It returns the wait in milliseconds and whether to try again. When retry is false the wait is 0.
func NextWait(policy Policy, attempt int, kind string) (waitMillis int, retry bool) {
	if attempt >= policy.MaxAttempts || !slices.Contains(policy.Retryable, kind) {
		return 0, false
	}
	return backoff(policy, attempt), true
}

func backoff(policy Policy, attempt int) int {
	wait := policy.BaseMillis
	// Stop doubling at the cap, so a large attempt number cannot overflow.
	for step := 1; step < attempt && wait < policy.MaxMillis; step++ {
		wait *= 2
	}
	return min(wait, policy.MaxMillis)
}
