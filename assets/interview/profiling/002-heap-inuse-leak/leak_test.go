package heapinuseleak_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/profiling/002-heap-inuse-leak/problem"
)

func serve(handle func(string) int, requests int) {
	for index := range requests {
		handle(fmt.Sprintf("user-%d", index))
	}
}

// The three TestServe* functions exist to be profiled: see doc.go.
func TestServeRequestsEarly(t *testing.T) {
	problem.Reset() // not in t.Cleanup: the heap profile must still see the cache
	serve(problem.HandleRequest, 1000)
	if problem.CachedSessions() != 1000 {
		t.Fatalf("the unbounded cache keeps every session, got %d", problem.CachedSessions())
	}
}

func TestServeRequests(t *testing.T) {
	problem.Reset() // not in t.Cleanup: the heap profile must still see the cache
	serve(problem.HandleRequest, 5000)
	if problem.CachedSessions() != 5000 {
		t.Fatalf("the unbounded cache keeps every session, got %d", problem.CachedSessions())
	}
}

func TestServeRequestsBounded(t *testing.T) {
	problem.ResetBounded()
	serve(problem.HandleRequestBounded, 5000)
	if problem.CachedSessionsBounded() != 500 {
		t.Fatalf("the bounded cache must stay at 500, got %d", problem.CachedSessionsBounded())
	}
}
