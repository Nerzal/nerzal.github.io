package oncepanic_test

import (
	"testing"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestPredictedBehavior(t *testing.T) {
	result := goexec.Run(t, ".", "./predict", 0)
	if result.Stdout != "setup runs\nrecovered: config missing\ndone\n" {
		t.Errorf("stdout = %q", result.Stdout)
	}
	if result.ExitCode != 0 {
		t.Errorf("exit code = %d, stderr %q", result.ExitCode, result.Stderr)
	}
}
