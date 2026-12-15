package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateNeedsMoreThanTheThreshold(t *testing.T) {
	got := ShortestBurst([]int{5, 1, 1, 6}, 7)
	if got != 3 {
		t.Fatalf("candidate = %d, want the wrong answer 3", got)
	}
	if got == 2 {
		t.Fatal("candidate must differ from the correct answer")
	}
}
