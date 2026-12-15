package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateStopsOneShortOfTheEnd(t *testing.T) {
	got := FirstAtLeast([]int{1, 2, 3}, 10)
	if got != 2 {
		t.Fatalf("candidate = %d, want the wrong answer 2", got)
	}
	if got == 3 {
		t.Fatal("candidate must differ from the correct answer")
	}
}
