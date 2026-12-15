//go:build practice

// Package practice is your attempt. Run: go test -tags practice ./algorithms/016-retry-backoff/practice
package practice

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
	return 0, false
}
