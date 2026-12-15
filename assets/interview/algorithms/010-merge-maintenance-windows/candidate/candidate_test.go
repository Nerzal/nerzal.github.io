package candidate

import (
	"slices"
	"testing"
)

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateShrinksAWindowThatContainsAnother(t *testing.T) {
	got := MergeWindows([][2]int{{0, 50}, {10, 20}})
	if want := [][2]int{{0, 20}}; !slices.Equal(got, want) {
		t.Fatalf("candidate = %v, want the wrong answer %v (correct is [[0 50]])", got, want)
	}
}
