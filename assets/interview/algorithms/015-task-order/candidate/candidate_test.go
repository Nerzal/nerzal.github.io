package candidate

import (
	"slices"
	"testing"
)

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateReportsCycleForUnlistedDependency(t *testing.T) {
	order, blocked := Order(map[string][]string{"deploy": {"build"}})
	if order != nil || !slices.Equal(blocked, []string{"deploy"}) {
		t.Fatalf("candidate = %v, %v, want the wrong answer: no order and deploy blocked", order, blocked)
	}
}
