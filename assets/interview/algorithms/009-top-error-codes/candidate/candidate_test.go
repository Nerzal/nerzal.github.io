package candidate

import (
	"slices"
	"testing"
)

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateReturnsTheWeakestCodeFirst(t *testing.T) {
	got := TopCodes([]string{"E1", "E2", "E2", "E3", "E3", "E3"}, 3)
	if want := []string{"E1", "E2", "E3"}; !slices.Equal(got, want) {
		t.Fatalf("candidate = %v, want the wrong answer %v (correct is [E3 E2 E1])", got, want)
	}
}
