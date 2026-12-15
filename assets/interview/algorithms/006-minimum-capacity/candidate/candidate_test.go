package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateAllowsCapacityBelowTheLargestInvoice(t *testing.T) {
	got := MinimumCapacity([]int{1, 10}, 2)
	if got != 1 {
		t.Fatalf("candidate = %d, want the wrong answer 1", got)
	}
	if got == 10 {
		t.Fatal("candidate must differ from the correct answer")
	}
}
