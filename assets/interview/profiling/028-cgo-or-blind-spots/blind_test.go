package blindspots_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/028-cgo-or-blind-spots/problem"
)

const (
	callers      = 8
	callsEach    = 100
	downstream   = 2 * time.Millisecond
	childRounds  = 400_000
	processors   = 4
	childEnvName = "BLINDSPOTS_CHILD"
)

var profilesDirectory = flag.String("profiles", "", "write profiles and experiments.json into this directory (used by go generate)")

// TestChildBurn is the child process: it only does work when the parent sets BLINDSPOTS_CHILD.
func TestChildBurn(t *testing.T) {
	if os.Getenv(childEnvName) == "" {
		t.Skip("runs only as the child process of TestGenerate")
	}
	problem.Burn(childRounds)
}

func TestBurnIsDeterministic(t *testing.T) {
	if problem.Burn(10) != problem.Burn(10) {
		t.Fatal("Burn must be deterministic")
	}
}

func millis(value time.Duration) float64 { return math.Round(float64(value.Microseconds())/10) / 100 }

type downstreamRun struct {
	WallMilliseconds   float64 `json:"wallMilliseconds"`
	OwnCPUMilliseconds float64 `json:"ownProcessCPUMilliseconds"`
}

type childRun struct {
	OwnCPUMilliseconds      float64 `json:"parentProcessCPUMilliseconds"`
	ParentWallMilliseconds  float64 `json:"parentWallMilliseconds"`
	ChildUserMilliseconds   float64 `json:"childUserMilliseconds"`
	ChildKernelMilliseconds float64 `json:"childKernelMilliseconds"`
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	var downstreamRuns []downstreamRun
	var childRuns []childRun
	var blockDefaultCount, blockRateOneCount int
	for index := range 3 {
		last := index == 2
		var cpuFile *os.File
		if last {
			cpuFile, _ = os.Create(filepath.Join(*profilesDirectory, "cpu-downstream.pprof"))
			pprof.StartCPUProfile(cpuFile)
		}
		cpuBefore, start := selfCPUMilliseconds(), time.Now()
		problem.CallDownstream(callers, callsEach, downstream)
		downstreamRuns = append(downstreamRuns, downstreamRun{millis(time.Since(start)), selfCPUMilliseconds() - cpuBefore})
		if last {
			pprof.StopCPUProfile()
			cpuFile.Close()
		}
	}
	blockDefaultCount = pprof.Lookup("block").Count()
	runtime.SetBlockProfileRate(1)
	problem.CallDownstream(callers, callsEach, downstream)
	blockRateOneCount = pprof.Lookup("block").Count()
	blockFile, _ := os.Create(filepath.Join(*profilesDirectory, "block-downstream.pprof"))
	pprof.Lookup("block").WriteTo(blockFile, 0)
	blockFile.Close()
	runtime.SetBlockProfileRate(0)

	for index := range 3 {
		last := index == 2
		var cpuFile *os.File
		if last {
			cpuFile, _ = os.Create(filepath.Join(*profilesDirectory, "cpu-child.pprof"))
			pprof.StartCPUProfile(cpuFile)
		}
		command := exec.Command(os.Args[0], "-test.run=^TestChildBurn$")
		command.Env = append(os.Environ(), childEnvName+"=1")
		cpuBefore, start := selfCPUMilliseconds(), time.Now()
		if err := command.Run(); err != nil {
			t.Fatal(err)
		}
		childRuns = append(childRuns, childRun{selfCPUMilliseconds() - cpuBefore, millis(time.Since(start)), millis(command.ProcessState.UserTime()), millis(command.ProcessState.SystemTime())})
		if last {
			pprof.StopCPUProfile()
			cpuFile.Close()
		}
	}
	encoded, _ := json.MarshalIndent(map[string]any{
		"gomaxprocs": processors, "callers": callers, "callsEach": callsEach, "downstreamMilliseconds": 2,
		"downstream": downstreamRuns, "blockProfileEntriesWithDefaultRate": blockDefaultCount, "blockProfileEntriesWithRateOne": blockRateOneCount,
		"childBurnRounds": childRounds, "child": childRuns,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "experiments.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
