// Package limiter is a minimal token bucket with one bucket per tenant. It takes the time as an argument so tests need no sleeps.
package limiter

import (
	"sync"
	"time"
)

// Bucket holds up to burst tokens and refills one token per interval.
type Bucket struct {
	mu       sync.Mutex
	interval time.Duration
	burst    int
	tokens   int
	last     time.Time
}

// NewBucket starts full, so a quiet tenant may burst.
func NewBucket(ratePerSecond, burst int, now time.Time) *Bucket {
	return &Bucket{interval: time.Second / time.Duration(ratePerSecond), burst: burst, tokens: burst, last: now}
}

// Allow takes one token. When it is empty it returns how long the caller has to wait for the next one.
func (b *Bucket) Allow(now time.Time) (allowed bool, retryAfter time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(now)
	if b.tokens == 0 {
		return false, b.interval - now.Sub(b.last)
	}
	b.tokens--
	return true, 0
}

func (b *Bucket) refill(now time.Time) {
	earned := int(now.Sub(b.last) / b.interval)
	if earned == 0 {
		return
	}
	b.tokens = min(b.burst, b.tokens+earned)
	// Advance by whole intervals only, so the fraction of a token is not lost.
	b.last = b.last.Add(time.Duration(earned) * b.interval)
}

// Tenants isolates every tenant in its own bucket.
type Tenants struct {
	mu            sync.Mutex
	buckets       map[string]*Bucket
	ratePerSecond int
	burst         int
}

// NewTenants creates buckets lazily with the same limits for every tenant.
func NewTenants(ratePerSecond, burst int) *Tenants {
	return &Tenants{buckets: map[string]*Bucket{}, ratePerSecond: ratePerSecond, burst: burst}
}

// Allow charges the tenant's own bucket only.
func (t *Tenants) Allow(tenant string, now time.Time) (bool, time.Duration) {
	return t.bucketFor(tenant, now).Allow(now)
}

func (t *Tenants) bucketFor(tenant string, now time.Time) *Bucket {
	t.mu.Lock()
	defer t.mu.Unlock()
	bucket, found := t.buckets[tenant]
	if !found {
		bucket = NewBucket(t.ratePerSecond, t.burst, now)
		t.buckets[tenant] = bucket
	}
	return bucket
}

// RetryAfterSeconds rounds up, because the Retry-After header carries whole seconds (RFC 9110, section 10.2.3).
func RetryAfterSeconds(wait time.Duration) int {
	return int((wait + time.Second - 1) / time.Second)
}
