package allocobjects_test

import (
	"runtime"
	"testing"

	"nerzal.github.io/interview/profiling/016-alloc-objects/problem"
)

// TestWorkload exists to be profiled: see doc.go.
func TestWorkload(t *testing.T) {
	problem.Buffers()
	problem.Tokens()
}

// measure runs work in the b.Loop and reports finished GC cycles per call.
func measure(b *testing.B, work func()) {
	b.ReportAllocs()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for b.Loop() {
		work()
	}
	runtime.ReadMemStats(&after)
	b.ReportMetric(float64(after.NumGC-before.NumGC)/float64(b.N), "gc/op")
}

func BenchmarkBuffers(b *testing.B) { measure(b, problem.Buffers) }

func BenchmarkTokens(b *testing.B) { measure(b, problem.Tokens) }
