package oncepanic_test

import (
	"sync"
	"testing"
)

func panicValue(f func()) (reason any) {
	defer func() { reason = recover() }()
	f()
	return nil
}

func TestOnceFuncRepeatsThePanicOnEveryCall(t *testing.T) {
	calls := 0
	setup := sync.OnceFunc(func() {
		calls++
		panic("config missing")
	})
	for range 3 {
		if got := panicValue(setup); got != "config missing" {
			t.Fatalf("recovered %v", got)
		}
	}
	if calls != 1 {
		t.Fatalf("f ran %d times", calls)
	}
}

func TestOnceDoesNotLeaveItsMutexLocked(t *testing.T) {
	var once sync.Once
	_ = panicValue(func() { once.Do(func() { panic("x") }) })
	finished := make(chan struct{})
	go func() {
		once.Do(func() {})
		close(finished)
	}()
	<-finished
}
