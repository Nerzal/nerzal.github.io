package contextpropagation_test

import (
	"context"
	"errors"
	"testing"
)

type key struct{}

func TestCauseAndValuesSurviveWithoutCancel(t *testing.T) {
	reason := errors.New("dependency down")
	parent, cancel := context.WithCancelCause(context.WithValue(context.Background(), key{}, "request-42"))
	cancel(reason)
	if parent.Err() != context.Canceled || context.Cause(parent) != reason {
		t.Fatalf("err %v cause %v", parent.Err(), context.Cause(parent))
	}
	detached := context.WithoutCancel(parent)
	if detached.Err() != nil || detached.Value(key{}) != "request-42" {
		t.Fatalf("detached err %v value %v", detached.Err(), detached.Value(key{}))
	}
}

func TestCancelledParentWinsOverLongerTimeout(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(parent, 1<<62)
	defer cancelChild()
	cancelParent()
	<-child.Done()
	if child.Err() != context.Canceled {
		t.Fatalf("child err %v", child.Err())
	}
}
