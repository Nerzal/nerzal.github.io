package escape

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllocationsPerCall(t *testing.T) {
	for name, testCase := range map[string]struct {
		run  func()
		want float64
	}{
		"sum":     {func() { _ = sum() }, 0},
		"keep":    {keep, 1},
		"inlined": {func() { _ = inlined() }, 0},
	} {
		if got := testing.AllocsPerRun(100, testCase.run); got != testCase.want {
			t.Errorf("%s: %v allocations per call, want %v", name, got, testCase.want)
		}
	}
}

// The variable of newPoint is moved to the heap, once in its own body and once in keep where it is inlined. sum and inlined report none.
func TestCompilerReportsOnlyNewPointLocal(t *testing.T) {
	command := exec.Command("go", "build", "-gcflags=-m", "-o", filepath.Join(t.TempDir(), "unused"), ".")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	moved := 0
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, "moved to heap") {
			moved++
			if !strings.Contains(line, "moved to heap: local") || !(strings.Contains(line, "escape.go:13:") || strings.Contains(line, "escape.go:18:")) {
				t.Errorf("unexpected line %q", line)
			}
		}
	}
	if moved != 2 {
		t.Fatalf("%d moved to heap lines in:\n%s", moved, output)
	}
}
