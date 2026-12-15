package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateKeepsAnOldRepeatInTheWindow(t *testing.T) {
	got := LongestUniqueRun([]string{"a", "b", "b", "a"})
	if got != 3 {
		t.Fatalf("candidate = %d, want the wrong answer 3", got)
	}
	if got == 2 {
		t.Fatal("candidate must differ from the correct answer")
	}
}
