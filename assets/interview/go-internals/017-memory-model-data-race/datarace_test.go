package datarace_test

import (
	"strings"
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

// The race detector needs cgo and a C compiler, so the test skips where `go build -race` is unavailable.
func TestPlainFlagIsReportedAsRace(t *testing.T) {
	result := goexec.RunWithBuildFlags(t, ".", "./predict", []string{"-race"}, 0)
	if !strings.Contains(result.Stderr, "WARNING: DATA RACE") {
		t.Fatalf("no race report, stderr %q", result.Stderr)
	}
}

func TestAtomicFlagPublishesTheValue(t *testing.T) {
	result := goexec.RunWithBuildFlags(t, ".", "./solution_atomic", []string{"-race"}, 0)
	if result.Stdout != "42\n" || result.ExitCode != 0 || strings.Contains(result.Stderr, "DATA RACE") {
		t.Fatalf("stdout %q exit %d stderr %q", result.Stdout, result.ExitCode, result.Stderr)
	}
}
