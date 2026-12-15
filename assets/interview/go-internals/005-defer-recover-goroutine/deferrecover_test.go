package deferrecover_test

import (
	"strings"
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestPredictedBehavior(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0)
	if result.Stdout != "" {
		t.Errorf("stdout = %q", result.Stdout)
	}
	if result.ExitCode != 2 {
		t.Errorf("exit code = %d, stderr %q", result.ExitCode, result.Stderr)
	}
	if !strings.Contains(result.Stderr, "panic: boom") {
		t.Errorf("stderr misses %s: %q", "panic: boom", result.Stderr)
	}
}
