package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateMissesTheInnerPartner(t *testing.T) {
	got := CountPairsWithinBudget([]int{1, 2}, 3)
	if got != 0 {
		t.Fatalf("candidate = %d, want the wrong answer 0", got)
	}
	if got == 1 {
		t.Fatal("candidate must differ from the correct answer")
	}
}
