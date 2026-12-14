package blockprofile_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/005-block-profile/problem"
)

var profilesDirectory = flag.String("profiles", "", "write cpu.pprof, block.pprof and wall.json into this directory (used by go generate)")

func TestRunFinishes(t *testing.T) {
	problem.Run(1)
	problem.Run(4)
}

// A wait is added to the block profile when it ends, so goroutines that are blocked right now are invisible there.
func TestBlockProfileRecordsFinishedWaitsOnly(t *testing.T) {
	runtime.SetBlockProfileRate(1)
	defer runtime.SetBlockProfileRate(0)
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-release
	}()
	time.Sleep(50 * time.Millisecond)
	if stacks := pprof.Lookup("block").Count(); stacks != 0 {
		t.Fatalf("a wait that is still running must not be in the profile, got %d stacks", stacks)
	}
	close(release)
	<-done
	if stacks := pprof.Lookup("block").Count(); stacks == 0 {
		t.Fatal("a finished wait must be in the profile")
	}
}

func BenchmarkOneConsumer(b *testing.B) {
	for b.Loop() {
		problem.Run(1)
	}
}

func BenchmarkFourConsumers(b *testing.B) {
	for b.Loop() {
		problem.Run(4)
	}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	profiled := profileOneConsumer(t)
	runtime.SetBlockProfileRate(0)

	wall := map[string][]int64{"profiledRun": {profiled.Milliseconds()}}
	for range 3 {
		wall["oneConsumer"] = append(wall["oneConsumer"], timeRun(1).Milliseconds())
		wall["fourConsumers"] = append(wall["fourConsumers"], timeRun(4).Milliseconds())
	}
	slices.Sort(wall["oneConsumer"])
	slices.Sort(wall["fourConsumers"])
	encoded, err := json.MarshalIndent(wall, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "wall.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// profileOneConsumer records the CPU profile and the block profile (rate 1: every blocking event) of the same run.
func profileOneConsumer(t *testing.T) time.Duration {
	t.Helper()
	cpuFile, err := os.Create(filepath.Join(*profilesDirectory, "cpu.pprof"))
	if err != nil {
		t.Fatal(err)
	}
	defer cpuFile.Close()
	runtime.SetBlockProfileRate(1)
	if err := pprof.StartCPUProfile(cpuFile); err != nil {
		t.Fatal(err)
	}
	elapsed := timeRun(1)
	pprof.StopCPUProfile()

	blockFile, err := os.Create(filepath.Join(*profilesDirectory, "block.pprof"))
	if err != nil {
		t.Fatal(err)
	}
	defer blockFile.Close()
	if err := pprof.Lookup("block").WriteTo(blockFile, 0); err != nil {
		t.Fatal(err)
	}
	return elapsed
}

func timeRun(consumers int) time.Duration {
	start := time.Now()
	problem.Run(consumers)
	return time.Since(start)
}
