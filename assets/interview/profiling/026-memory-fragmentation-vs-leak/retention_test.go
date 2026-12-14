package retention_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"runtime/pprof"
	"testing"

	"nerzal.github.io/interview/profiling/026-memory-fragmentation-vs-leak/problem"
)

const (
	steadyBuffers = 100
	burstBuffers  = 600
)

var (
	profilesDirectory = flag.String("profiles", "", "write profiles and run-<scenario>-<n>.json into this directory (used by go generate)")
	scenario          = flag.String("scenario", "retained", "retained (burst is dropped), leak (burst is kept) or limited (dropped, then GOMEMLIMIT lowered)")
	runLabel          = flag.String("run", "1", "label of this run; several runs are kept side by side")
)

func TestNewBuffersTouchesEveryBuffer(t *testing.T) {
	buffers := problem.NewBuffers(3)
	if len(buffers) != 3 || buffers[2][0] != 1 {
		t.Fatal("buffers are not filled")
	}
}

// snapshot is the runtime's own accounting next to the operating system's view, all in MiB.
type snapshot struct {
	Phase         string  `json:"phase"`
	HeapObjects   float64 `json:"heapObjectsMiB"`
	HeapFree      float64 `json:"heapFreeMiB"`
	HeapReleased  float64 `json:"heapReleasedMiB"`
	HeapUnused    float64 `json:"heapUnusedMiB"`
	RuntimeTotal  float64 `json:"runtimeTotalMiB"`
	HeapGoal      float64 `json:"heapGoalMiB"`
	ResidentBytes float64 `json:"residentMiB"`
}

func mebibytes(value uint64) float64 { return float64(value*100/(1<<20)) / 100 }

func take(phase string) snapshot {
	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/heap/free:bytes"},
		{Name: "/memory/classes/heap/released:bytes"}, {Name: "/memory/classes/heap/unused:bytes"},
		{Name: "/memory/classes/total:bytes"}, {Name: "/gc/heap/goal:bytes"},
	}
	metrics.Read(samples)
	return snapshot{phase, mebibytes(samples[0].Value.Uint64()), mebibytes(samples[1].Value.Uint64()), mebibytes(samples[2].Value.Uint64()),
		mebibytes(samples[3].Value.Uint64()), mebibytes(samples[4].Value.Uint64()), mebibytes(samples[5].Value.Uint64()), mebibytes(residentBytes())}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	var retainer problem.Retainer
	steady := problem.NewBuffers(steadyBuffers)
	runtime.GC()
	snapshots := []snapshot{take("steady")}

	burst := problem.NewBuffers(burstBuffers)
	snapshots = append(snapshots, take("peak"))
	if *scenario == "leak" {
		retainer.Keep(burst)
	}
	burst = nil
	runtime.GC()
	snapshots = append(snapshots, take("after-gc"))
	writeHeapProfile(t)

	if *scenario == "limited" {
		debug.SetMemoryLimit(300 << 20)
		runtime.GC()
		snapshots = append(snapshots, take("after-limit-gc"))
	}
	debug.FreeOSMemory()
	snapshots = append(snapshots, take("after-free-os-memory"))
	runtime.KeepAlive(steady)
	runtime.KeepAlive(&retainer)

	encoded, _ := json.MarshalIndent(map[string]any{"scenario": *scenario, "steadyMiB": steadyBuffers, "burstMiB": burstBuffers, "goos": runtime.GOOS, "snapshots": snapshots}, "", "  ")
	name := "run-" + *scenario + "-" + *runLabel + ".json"
	if err := os.WriteFile(filepath.Join(*profilesDirectory, name), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeHeapProfile(t *testing.T) {
	t.Helper()
	file, err := os.Create(filepath.Join(*profilesDirectory, "heap-"+*scenario+".pprof"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := pprof.Lookup("heap").WriteTo(file, 0); err != nil {
		t.Fatal(err)
	}
}
