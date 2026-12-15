package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateMissesStretchesThatStartAtTheFirstValue(t *testing.T) {
	if got := CountStretches([]int{3}, 3); got != 0 {
		t.Fatalf("candidate = %d, want the wrong answer 0 (correct is 1)", got)
	}
}
