package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateCannotLeaveTheFirstColumnOnAWideFloor(t *testing.T) {
	if got := StepsToGoal([]string{"....."}); got != -1 {
		t.Fatalf("candidate = %d, want the wrong answer -1 (correct is 4)", got)
	}
}
