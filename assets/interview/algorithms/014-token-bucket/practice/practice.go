//go:build practice

// Package practice is your attempt. Run: go test -tags practice ./algorithms/014-token-bucket/practice
package practice

// Bucket allows a burst of up to capacity calls and then one call per refill interval.
type Bucket struct{}

// New returns a full bucket. capacity and refillEveryMillis must be at least 1, start is the current time in milliseconds.
func New(capacity, refillEveryMillis, start int) *Bucket {
	return &Bucket{}
}

// Allow takes one token if there is one. now is the current time in milliseconds.
func (bucket *Bucket) Allow(now int) bool {
	return false
}
