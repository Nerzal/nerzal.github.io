// Package goexec builds and runs the small exercise programs as child processes so tests can assert their exact output, panic or fatal error.
package goexec

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
}

// Run builds target in dir and executes the binary with extra environment entries (KEY=value).
// The binary is started directly, so a timeout kills the program itself and not just `go run`.
// A zero timeout means 60 seconds.
func Run(t *testing.T, dir, target string, timeout time.Duration, env ...string) Result {
	t.Helper()
	return RunWithBuildFlags(t, dir, target, nil, timeout, env...)
}

// RunWithBuildFlags is Run with extra `go build` flags such as -race. It skips the test when the toolchain cannot build with them.
func RunWithBuildFlags(t *testing.T, dir, target string, buildFlags []string, timeout time.Duration, env ...string) Result {
	t.Helper()
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	binary := filepath.Join(t.TempDir(), "program")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	arguments := append(append([]string{"build"}, buildFlags...), "-o", binary, target)
	build := exec.Command("go", arguments...)
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		if len(buildFlags) > 0 && strings.Contains(string(output), "cgo") {
			t.Skipf("go build %v unavailable: %s", buildFlags, output)
		}
		t.Fatalf("go build %s: %v\n%s", target, err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(ctx, binary)
	command.Dir = dir
	command.Env = append(command.Environ(), env...)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	result := Result{Stdout: normalize(stdout.String()), Stderr: normalize(stderr.String()), TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded)}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.ExitCode = exit.ExitCode()
	} else if err != nil && !result.TimedOut {
		t.Fatalf("run %s: %v", target, err)
	}
	return result
}

func normalize(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }
