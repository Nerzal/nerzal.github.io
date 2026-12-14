package memprofilerate_test

import (
	"testing"

	"nerzal.github.io/interview/profiling/015-memprofilerate/problem"
)

// TestWorkload exists to be profiled: see doc.go.
func TestWorkload(t *testing.T) {
	problem.Big()
	problem.Medium()
	problem.Tiny()
}
