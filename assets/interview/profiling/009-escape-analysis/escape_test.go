package escapeanalysis_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"

	"nerzal.github.io/interview/profiling/009-escape-analysis/problem"
)

var generate = flag.Bool("generate", false, "write escape-analysis*.txt and bench.json (used by go generate)")

var (
	codes       = []int{1003, 1001, 1004, 1001, 1005, 1009, 1002, 1006}
	sinkEvent   *problem.Event
	sinkValue   problem.Event
	sinkBoxed   []any
	sinkUnboxed []int
	sinkCounter func() int
	sinkInt     int
)

func TestFixedVariantsAgree(t *testing.T) {
	if *problem.LastEvent(codes) != problem.LastEventValue(codes) {
		t.Fatal("LastEvent and LastEventValue must return the same event")
	}
	if boxed, unboxed := problem.Boxed(codes), problem.Unboxed(codes); len(boxed) != len(unboxed) || boxed[3] != any(unboxed[3]) {
		t.Fatal("Boxed and Unboxed must hold the same codes")
	}
	next, state := problem.NewCounter(), problem.CounterState{}
	for range 3 {
		if next() != state.Next() {
			t.Fatal("closure counter and CounterState must count the same")
		}
	}
}

// benchmarks lists the slow and the fixed variant of each pattern next to each other.
var benchmarks = []struct {
	name string
	run  func(*testing.B)
}{
	{"LastEvent", func(b *testing.B) {
		for b.Loop() {
			sinkEvent = problem.LastEvent(codes)
		}
	}},
	{"LastEventValue", func(b *testing.B) {
		for b.Loop() {
			sinkValue = problem.LastEventValue(codes)
		}
	}},
	{"Boxed", func(b *testing.B) {
		for b.Loop() {
			sinkBoxed = problem.Boxed(codes)
		}
	}},
	{"Unboxed", func(b *testing.B) {
		for b.Loop() {
			sinkUnboxed = problem.Unboxed(codes)
		}
	}},
	{"NewCounter", func(b *testing.B) {
		for b.Loop() {
			sinkCounter = problem.NewCounter()
			sinkInt = sinkCounter()
		}
	}},
	{"CounterState", func(b *testing.B) {
		for b.Loop() {
			var state problem.CounterState
			sinkInt = state.Next()
		}
	}},
	{"Staging", func(b *testing.B) {
		for b.Loop() {
			sinkInt = problem.Staging()
		}
	}},
	{"StagingReused", func(b *testing.B) {
		buffer := make([]byte, 128<<10)
		for b.Loop() {
			sinkInt = problem.StagingReused(buffer)
		}
	}},
}

func BenchmarkAll(b *testing.B) {
	for _, current := range benchmarks {
		b.Run(current.name, current.run)
	}
}

type measurement struct {
	NanosecondsPerOp []int64 `json:"nsPerOp"`
	BytesPerOp       int64   `json:"bytesPerOp"`
	AllocsPerOp      int64   `json:"allocsPerOp"`
}

func TestGenerate(t *testing.T) {
	if !*generate {
		t.Skip("run with -generate (go generate does)")
	}
	writeCompilerOutput(t, "-m=1", "escape-analysis.txt")
	writeCompilerOutput(t, "-m=2", "escape-analysis-reasons.txt")

	results := map[string]measurement{}
	for _, current := range benchmarks {
		var result measurement
		for range 3 {
			measured := testing.Benchmark(current.run)
			result.NanosecondsPerOp = append(result.NanosecondsPerOp, measured.NsPerOp())
			result.BytesPerOp, result.AllocsPerOp = measured.AllocedBytesPerOp(), measured.AllocsPerOp()
		}
		results[current.name] = result
	}
	encoded, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("bench.json", append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeCompilerOutput keeps the lines about problem/escape.go: that is the file the learner reads.
func writeCompilerOutput(t *testing.T, flagValue, name string) {
	t.Helper()
	command := exec.Command("go", "build", "-a", "-gcflags="+flagValue, "./problem")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("go build: %v\n%s", err, stderr.String())
	}
	var kept []string
	for _, line := range strings.Split(stderr.String(), "\n") {
		if strings.HasPrefix(line, "problem/escape.go") {
			kept = append(kept, line)
		}
	}
	if err := os.WriteFile(name, []byte(strings.Join(kept, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
