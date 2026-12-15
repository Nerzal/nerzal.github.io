package gcsettings_test

import (
	"runtime"
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestPredictedBehavior(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0, "GOGC=50", "GOMEMLIMIT=1GiB")
	if result.Stdout != "gogc: 50\nlimit: 1073741824\n" {
		t.Errorf("stdout = %q", result.Stdout)
	}
	if result.ExitCode != 0 {
		t.Errorf("exit code = %d, stderr %q", result.ExitCode, result.Stderr)
	}
}

func TestGOGCOffReportsMinusOne(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0, "GOGC=off")
	if result.Stdout != "gogc: -1\nlimit: 9223372036854775807\n" {
		t.Fatalf("stdout %q", result.Stdout)
	}
}

func TestExplicitGCIncrementsCycleCount(t *testing.T) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.GC()
	runtime.ReadMemStats(&after)
	if after.NumGC <= before.NumGC {
		t.Fatalf("NumGC %d -> %d", before.NumGC, after.NumGC)
	}
}
