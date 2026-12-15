package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateLosesPartialIntervals(t *testing.T) {
	bucket := New(2, 1000, 0)
	bucket.Allow(0)
	bucket.Allow(0)
	bucket.Allow(1500)
	if bucket.Allow(2000) {
		t.Fatal("candidate allowed the call at 2000, want the wrong answer: it dropped the 500 ms that were already counted")
	}
}
