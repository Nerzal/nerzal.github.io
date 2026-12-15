package asyncpreemption_test

import (
	"testing"
	"time"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestMainResumesWithAsyncPreemption(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0)
	if result.Stdout != "main resumed\n" || result.ExitCode != 0 || result.TimedOut {
		t.Fatalf("stdout %q exit %d timedOut %v", result.Stdout, result.ExitCode, result.TimedOut)
	}
}

// 3 seconds is far above the 10 ms preemption interval, so a program that has not printed by then is stuck.
func TestHangsWithoutAsyncPreemption(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 3*time.Second, "GODEBUG=asyncpreemptoff=1")
	if !result.TimedOut || result.Stdout != "" {
		t.Fatalf("expected a hang, got stdout %q exit %d timedOut %v", result.Stdout, result.ExitCode, result.TimedOut)
	}
}
