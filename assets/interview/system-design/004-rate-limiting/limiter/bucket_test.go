package limiter_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerzal.github.io/interview/system-design/004-rate-limiting/limiter"
)

const (
	ratePerSecond = 20
	burst         = 40
)

var start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func drain(bucket *limiter.Bucket, now time.Time) int {
	allowed := 0
	for {
		ok, _ := bucket.Allow(now)
		if !ok {
			return allowed
		}
		allowed++
	}
}

func TestBurstThenRefill(t *testing.T) {
	bucket := limiter.NewBucket(ratePerSecond, burst, start)
	if got := drain(bucket, start); got != burst {
		t.Fatalf("burst = %d, want %d", got, burst)
	}
	if got := drain(bucket, start.Add(time.Second)); got != ratePerSecond {
		t.Fatalf("after 1 s = %d, want %d", got, ratePerSecond)
	}
}

func TestRefillIsCappedAtBurst(t *testing.T) {
	bucket := limiter.NewBucket(ratePerSecond, burst, start)
	drain(bucket, start)
	if got := drain(bucket, start.Add(time.Hour)); got != burst {
		t.Fatalf("after one idle hour = %d, want %d", got, burst)
	}
}

func TestRetryAfter(t *testing.T) {
	bucket := limiter.NewBucket(ratePerSecond, burst, start)
	drain(bucket, start)
	_, wait := bucket.Allow(start)
	if wait != 50*time.Millisecond {
		t.Fatalf("wait = %v, want 50ms", wait)
	}
	if got := limiter.RetryAfterSeconds(wait); got != 1 {
		t.Fatalf("Retry-After = %d, want 1", got)
	}
	if ok, _ := bucket.Allow(start.Add(wait)); !ok {
		t.Fatal("a token must be available after the advised wait")
	}
}

func TestTenantsAreIsolated(t *testing.T) {
	tenants := limiter.NewTenants(ratePerSecond, burst)
	for range burst {
		tenants.Allow("noisy", start)
	}
	if ok, _ := tenants.Allow("noisy", start); ok {
		t.Fatal("noisy tenant must be limited")
	}
	if ok, _ := tenants.Allow("quiet", start); !ok {
		t.Fatal("quiet tenant must not be affected")
	}
}

func TestConcurrentCallersNeverExceedBurst(t *testing.T) {
	bucket := limiter.NewBucket(ratePerSecond, burst, start)
	var allowed atomic.Int64
	var group sync.WaitGroup
	for range 200 {
		group.Go(func() {
			if ok, _ := bucket.Allow(start); ok {
				allowed.Add(1)
			}
		})
	}
	group.Wait()
	if allowed.Load() != burst {
		t.Fatalf("allowed = %d, want %d", allowed.Load(), burst)
	}
}
