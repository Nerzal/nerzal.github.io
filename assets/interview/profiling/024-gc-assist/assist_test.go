package gcassist_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"runtime/pprof"
	"slices"
	"sync"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/024-gc-assist/problem"
)

const (
	workers           = 16
	requestsPerWorker = 3000
	processors        = 4
	liveNodes         = 3_000_000
)

var (
	profilesDirectory = flag.String("profiles", "", "write profiles and run-<variant>.json into this directory (used by go generate)")
	variant           = flag.String("variant", "baseline", "baseline, pooled, gogc400 or memlimit")
)

func TestHandlersAgree(t *testing.T) {
	if problem.HandleAllocating(7) != problem.HandlePooled(7) {
		t.Fatal("handlers compute different checksums")
	}
}

func BenchmarkAllocating(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		problem.HandleAllocating(1)
	}
}

func BenchmarkPooled(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		problem.HandlePooled(1)
	}
}

// serve returns the duration of every request.
func serve(handle func(int) uint32) []time.Duration {
	durations := make([][]time.Duration, workers)
	var group sync.WaitGroup
	for worker := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			own := make([]time.Duration, 0, requestsPerWorker)
			for request := range requestsPerWorker {
				start := preciseNanoseconds()
				handle(worker*requestsPerWorker + request)
				own = append(own, time.Duration(preciseNanoseconds()-start))
			}
			durations[worker] = own
		}()
	}
	group.Wait()
	return slices.Concat(durations...)
}

type run struct {
	WallMilliseconds float64 `json:"wallMilliseconds"`
	P50Microseconds  float64 `json:"requestP50Microseconds"`
	P99Microseconds  float64 `json:"requestP99Microseconds"`
	GCCycles         uint64  `json:"gcCycles"`
	AssistCPUSeconds float64 `json:"gcAssistCPUSeconds"`
	TotalMemoryMiB   float64 `json:"totalMemoryMiB"`
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	handle := problem.HandleAllocating
	switch *variant {
	case "pooled":
		handle = problem.HandlePooled
	case "gogc400":
		debug.SetGCPercent(400)
	case "memlimit":
		debug.SetGCPercent(-1)
		debug.SetMemoryLimit(512 << 20)
	}
	live := problem.NewLiveHeap(liveNodes)
	defer runtime.KeepAlive(live)

	var runs []run
	for index := range 3 {
		profiling := index == 2
		if profiling {
			file, _ := os.Create(filepath.Join(*profilesDirectory, "cpu-"+*variant+".pprof"))
			defer file.Close()
			pprof.StartCPUProfile(file)
		}
		runs = append(runs, measure(handle))
		if profiling {
			pprof.StopCPUProfile()
		}
	}
	encoded, _ := json.MarshalIndent(map[string]any{"variant": *variant, "workers": workers, "requestsEach": requestsPerWorker, "gomaxprocs": processors, "liveHeapNodes": live.Len(), "runs": runs}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "run-"+*variant+".json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func measure(handle func(int) uint32) run {
	samples := []metrics.Sample{{Name: "/gc/cycles/total:gc-cycles"}, {Name: "/cpu/classes/gc/mark/assist:cpu-seconds"}, {Name: "/memory/classes/total:bytes"}}
	metrics.Read(samples)
	cyclesBefore, assistBefore := samples[0].Value.Uint64(), samples[1].Value.Float64()
	start := time.Now()
	durations := serve(handle)
	wall := time.Since(start)
	metrics.Read(samples)
	slices.Sort(durations)
	return run{
		WallMilliseconds: round(float64(wall.Microseconds()) / 1000),
		P50Microseconds:  float64(durations[len(durations)/2].Microseconds()),
		P99Microseconds:  float64(durations[len(durations)*99/100].Microseconds()),
		GCCycles:         samples[0].Value.Uint64() - cyclesBefore,
		AssistCPUSeconds: round(samples[1].Value.Float64() - assistBefore),
		TotalMemoryMiB:   round(float64(samples[2].Value.Uint64()) / (1 << 20)),
	}
}

func round(value float64) float64 { return math.Round(value*100) / 100 }
