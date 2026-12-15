package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateForgetsReadsWhenEvicting(t *testing.T) {
	cache := New(2)
	cache.Put(1, 10)
	cache.Put(2, 20)
	cache.Get(1)
	cache.Put(3, 30)
	if _, found := cache.Get(1); found {
		t.Fatal("candidate kept key 1, want the wrong answer: it evicted the key that was just read")
	}
}
