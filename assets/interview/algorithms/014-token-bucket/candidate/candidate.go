// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// Bucket allows a burst of up to capacity calls and then one call per refill interval.
type Bucket struct {
	capacity   int
	interval   int
	tokens     int
	lastRefill int
}

// New returns a full bucket.
func New(capacity, refillEveryMillis, start int) *Bucket {
	return &Bucket{capacity: capacity, interval: refillEveryMillis, tokens: capacity, lastRefill: start}
}

// Allow takes one token if there is one.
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
	if gained > 0 || bucket.tokens == bucket.capacity {
		bucket.lastRefill = now
	}
}
