package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidatePairsAnAmountWithItself(t *testing.T) {
	first, second, found := PairWithSum([]int{3, 5}, 6)
	if !found || first != 0 || second != 0 {
		t.Fatalf("candidate = (%d, %d, %t), want the wrong answer (0, 0, true)", first, second, found)
	}
}
