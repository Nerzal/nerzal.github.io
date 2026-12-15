package candidate

import (
	"slices"
	"testing"
)

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateCountsAnEqualLoadAsHigher(t *testing.T) {
	got := DaysUntilHigher([]int{5, 5, 7})
	if want := []int{1, 1, 0}; !slices.Equal(got, want) {
		t.Fatalf("candidate = %v, want the wrong answer %v (correct is [2 1 0])", got, want)
	}
}
