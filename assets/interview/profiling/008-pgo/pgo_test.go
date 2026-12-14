package pgo_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"nerzal.github.io/interview/profiling/008-pgo/problem"
)

var shapes = problem.Shapes(1 << 12)

func TestTotalIsStable(t *testing.T) {
	first := problem.Total(shapes)
	if first <= 0 || first != problem.Total(shapes) {
		t.Fatalf("Total must be deterministic and positive, got %v", first)
	}
}

func BenchmarkTotal(b *testing.B) {
	for b.Loop() {
		problem.Total(shapes)
	}
}

func BenchmarkTotalArea(b *testing.B) {
	for b.Loop() {
		problem.TotalArea(shapes)
	}
}

// benchstatVersion is pinned so that the committed output stays reproducible.
const benchstatVersion = "golang.org/x/perf/cmd/benchstat@v0.0.0-20261209194708-331cfee220ce"

var generate = flag.Bool("generate", false, "write default.pgo, bench-*.txt, inlining-*.txt and benchstat.txt (needs network for benchstat; used by go generate)")

func TestGenerate(t *testing.T) {
	if !*generate {
		t.Skip("run with -generate (go generate does)")
	}
	work := t.TempDir()
	// The profile is taken from a build without PGO, as the Go documentation advises for the first iteration.
	run(t, "", "go", "test", "-o", filepath.Join(work, "profile.test"), "-run=^$", "-bench=.", "-benchtime=8s", "-cpuprofile=default.pgo", "-pgo=off", ".")

	// The whole comparison is repeated three times because a single comparison can land on either side of the noise.
	for repetition := 1; repetition <= 3; repetition++ {
		// Old and new alternate in five rounds so that thermal drift hits both the same way.
		var withoutPGO, withPGO []byte
		for range 5 {
			withoutPGO = append(withoutPGO, run(t, "", "go", "test", "-run=^$", "-bench=.", "-benchmem", "-count=2", "-pgo=off", ".")...)
			withPGO = append(withPGO, run(t, "", "go", "test", "-run=^$", "-bench=.", "-benchmem", "-count=2", "-pgo=default.pgo", ".")...)
		}
		suffix := fmt.Sprintf("-%d.txt", repetition)
		write(t, "bench-nopgo"+suffix, withoutPGO)
		write(t, "bench-pgo"+suffix, withPGO)
		write(t, "benchstat"+suffix, run(t, "", "go", "run", benchstatVersion, "bench-nopgo"+suffix, "bench-pgo"+suffix))
	}
	write(t, "inlining-nopgo.txt", compilerDecisions(t, "-pgo=off"))
	write(t, "inlining-pgo.txt", compilerDecisions(t, "-pgo=default.pgo"))
}

// compilerDecisions keeps the -m lines about problem.go that mention inlining or devirtualisation.
func compilerDecisions(t *testing.T, pgoFlag string) []byte {
	t.Helper()
	command := exec.Command("go", "build", pgoFlag, "-gcflags=-m=1", "./problem")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("go build: %v\n%s", err, stderr.String())
	}
	var kept []string
	for _, line := range strings.Split(stderr.String(), "\n") {
		if strings.HasPrefix(line, "problem/problem.go") && (strings.Contains(line, "inlin") || strings.Contains(line, "devirtual")) {
			kept = append(kept, line)
		}
	}
	return []byte(strings.Join(kept, "\n") + "\n")
}

func run(t *testing.T, dir, name string, args ...string) []byte {
	t.Helper()
	command := exec.Command(name, args...)
	command.Dir = dir
	var stdout bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return stdout.Bytes()
}

func write(t *testing.T, name string, content []byte) {
	t.Helper()
	if err := os.WriteFile(name, content, 0o644); err != nil {
		t.Fatal(err)
	}
}
