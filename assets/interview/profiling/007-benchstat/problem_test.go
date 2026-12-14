package benchstat_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"nerzal.github.io/interview/profiling/007-benchstat/problem"
)

// benchstatVersion is pinned so that the committed output stays reproducible.
const benchstatVersion = "golang.org/x/perf/cmd/benchstat@v0.0.0-20261209194708-331cfee220ce"

var generate = flag.Bool("generate", false, "run the benchmarks and benchstat and write bench*.txt (needs network for benchstat; used by go generate)")

func testItems() []string {
	items := make([]string, 200)
	for index := range items {
		items[index] = fmt.Sprintf("item-%03d", index)
	}
	return items
}

func TestVariantsAgree(t *testing.T) {
	items := testItems()
	want := problem.JoinConcat(items)
	if problem.JoinBuilder(items) != want || problem.JoinBuilderGrow(items) != want {
		t.Fatal("all join variants must produce the same string")
	}
}

// Each benchmark has a sub-benchmark per version: benchstat -col /version compares them from a single file.
func BenchmarkJoin(b *testing.B) {
	items := testItems()
	b.Run("version=old", func(b *testing.B) {
		for b.Loop() {
			problem.JoinConcat(items)
		}
	})
	b.Run("version=new", func(b *testing.B) {
		for b.Loop() {
			problem.JoinBuilder(items)
		}
	})
}

// BenchmarkGrow compares two versions that differ only by one Grow call.
func BenchmarkGrow(b *testing.B) {
	items := testItems()
	b.Run("version=old", func(b *testing.B) {
		for b.Loop() {
			problem.JoinBuilder(items)
		}
	})
	b.Run("version=new", func(b *testing.B) {
		for b.Loop() {
			problem.JoinBuilderGrow(items)
		}
	})
}

// BenchmarkChecksum runs the same code under both names: an A/A test that shows what noise alone produces.
func BenchmarkChecksum(b *testing.B) {
	items := testItems()
	for _, version := range []string{"version=old", "version=new"} {
		b.Run(version, func(b *testing.B) {
			for b.Loop() {
				problem.Checksum(items)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	if !*generate {
		t.Skip("run with -generate (go generate does)")
	}
	benchmarks := run(t, "go", "test", "-run=^$", "-bench=.", "-benchmem", "-count=10", ".")
	write(t, "bench.txt", benchmarks)
	write(t, "benchstat.txt", runBenchstat(t, "bench.txt"))
	write(t, "bench-count3.txt", firstSamples(benchmarks, 3))
	write(t, "benchstat-count3.txt", runBenchstat(t, "bench-count3.txt"))
}

func runBenchstat(t *testing.T, file string) []byte {
	t.Helper()
	return run(t, "go", "run", benchstatVersion, "-col", "/version", file)
}

func run(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	command := exec.Command(name, args...)
	var stdout bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return stdout.Bytes()
}

// firstSamples keeps the header lines and the first count result lines of every benchmark.
func firstSamples(raw []byte, count int) []byte {
	var kept bytes.Buffer
	seen := map[string]int{}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		if !bytes.HasPrefix(line, []byte("Benchmark")) {
			kept.Write(line)
			kept.WriteByte('\n')
			continue
		}
		name := string(bytes.Fields(line)[0])
		if seen[name]++; seen[name] <= count {
			kept.Write(line)
			kept.WriteByte('\n')
		}
	}
	return kept.Bytes()
}

func write(t *testing.T, name string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(".", name), content, 0o644); err != nil {
		t.Fatal(err)
	}
}
