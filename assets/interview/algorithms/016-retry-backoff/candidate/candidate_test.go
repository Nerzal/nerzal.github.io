package candidate

import "testing"

// The exercise asks the reader to find this bug, so the test pins that it is real.
func TestCandidateRetriesOnceTooOften(t *testing.T) {
	policy := Policy{MaxAttempts: 3, BaseMillis: 100, MaxMillis: 10000, Retryable: []string{"timeout"}}
	wait, retry := NextWait(policy, 3, "timeout")
	if !retry || wait != 400 {
		t.Fatalf("candidate = (%d, %t), want the wrong answer (400, true): a fourth attempt", wait, retry)
	}
}
