package gctrace_test

import (
	"testing"

	"nerzal.github.io/interview/profiling/019-gc-trace/problem"
)

func TestResponsesAgree(t *testing.T) {
	cache := problem.NewCache()
	buffer := problem.NewResponseBuffer()
	for request := range 10 {
		if cache.RespondAllocating(request) != cache.RespondReusing(buffer, request) {
			t.Fatalf("request %d: both ways must build the same response", request)
		}
	}
}
