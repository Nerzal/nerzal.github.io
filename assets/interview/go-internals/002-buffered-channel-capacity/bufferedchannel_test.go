package bufferedchannel_test

import (
	"strings"
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestPredictedBehavior(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0)
	if result.Stdout != "queued 2 of 2\n" {
		t.Errorf("stdout = %q", result.Stdout)
	}
	if result.ExitCode != 2 {
		t.Errorf("exit code = %d, stderr %q", result.ExitCode, result.Stderr)
	}
	if !strings.Contains(result.Stderr, "fatal error: all goroutines are asleep - deadlock!") {
		t.Errorf("stderr misses %s: %q", "fatal error: all goroutines are asleep - deadlock!", result.Stderr)
	}
}
