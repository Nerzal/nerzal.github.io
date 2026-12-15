// Package tokenbucket is the reference solution for exercise 014: a token bucket with an injected clock.
package tokenbucket

// Bucket allows a burst of up to capacity calls and then one call per refill interval.
type Bucket struct {
	capacity   int
	interval   int
	tokens     int
	lastRefill int
}

// New returns a full bucket. capacity and refillEveryMillis must be at least 1, start is the current time in milliseconds.
func New(capacity, refillEveryMillis, start int) *Bucket {
	return &Bucket{capacity: capacity, interval: refillEveryMillis, tokens: capacity, lastRefill: start}
}

// Allow takes one token if there is one. now is the current time in milliseconds.
func (bucket *Bucket) Allow(now int) bool {
	bucket.refill(now)
	if bucket.tokens == 0 {
		return false
	}
	bucket.tokens--
	return true
}

func (bucket *Bucket) refill(now int) {
	if now <= bucket.lastRefill {
		return
	}
	gained := (now - bucket.lastRefill) / bucket.interval
	bucket.tokens = min(bucket.capacity, bucket.tokens+gained)
	// Move the mark by whole intervals only, so the remainder keeps counting towards the next token.
	bucket.lastRefill += gained * bucket.interval
	if bucket.tokens == bucket.capacity {
		// A full bucket has no partial credit to keep.
		bucket.lastRefill = now
	}
}
