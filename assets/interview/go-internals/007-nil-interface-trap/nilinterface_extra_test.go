package nilinterface_test

import "testing"

type notFound struct{}

func (*notFound) Error() string { return "not found" }

func TestMethodOnNilPointerInsideInterfaceStillRuns(t *testing.T) {
	var failure *notFound
	var err error = failure
	if err == nil || err.Error() != "not found" {
		t.Fatalf("err %v", err)
	}
}
