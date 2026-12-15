package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateTreatsCablesAsOneWay(t *testing.T) {
	if got := CountSegments(3, [][2]int{{0, 1}, {2, 1}}); got != 2 {
		t.Fatalf("candidate = %d, want the wrong answer 2 (correct is 1)", got)
	}
}
