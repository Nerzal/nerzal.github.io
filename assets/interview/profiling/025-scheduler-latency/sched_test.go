package schedulerlatency_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"runtime/trace"
	"slices"
	"sync"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/025-scheduler-latency/problem"
)

const (
	processors = 4
	items      = 4000
	requests   = 1500
)

var (
	profilesDirectory = flag.String("profiles", "", "write profiles and run-<variant>.json into this directory (used by go generate)")
	variant           = flag.String("variant", "unbounded", "idle, unbounded, workers4 or workers2")
	keepTrace         = flag.Bool("keeptrace", false, "keep trace.out next to the profiles")
)

func TestBatchesAgree(t *testing.T) {
	problem.BatchUnbounded(10)
	problem.BatchBounded(10, 2)
}

func batch() {
	switch *variant {
	case "unbounded":
		problem.BatchUnbounded(items)
	case "workers4":
		problem.BatchBounded(items, 4)
	case "workers2":
		problem.BatchBounded(items, 2)
	}
}

// serveRequests returns the latency of each request, measured from its intended arrival time.
// A generator that falls behind starts the late requests at once, so the delay counts as latency instead of shifting the schedule.
func serveRequests() []time.Duration {
	latencies := make([]time.Duration, requests)
	var group sync.WaitGroup
	origin := preciseNanoseconds()
	for request := range requests {
		intended := origin + int64(request+1)*int64(time.Millisecond)
		waitUntil(intended)
		group.Add(1)
		go func() {
			defer group.Done()
			problem.HandleRequest(request)
			latencies[request] = time.Duration(preciseNanoseconds() - intended)
		}()
	}
	group.Wait()
	return latencies
}

// waitUntil sleeps for most of the gap and yields for the last 300 microseconds, because timers are coarse on some systems.
func waitUntil(target int64) {
	for {
		remaining := time.Duration(target - preciseNanoseconds())
		switch {
		case remaining <= 0:
			return
		case remaining > 600*time.Microsecond:
			time.Sleep(remaining - 300*time.Microsecond)
		default:
			runtime.Gosched()
		}
	}
}

type run struct {
	Requests          int     `json:"requests"`
	P50Microseconds   float64 `json:"requestP50Microseconds"`
	P99Microseconds   float64 `json:"requestP99Microseconds"`
	MaxMicroseconds   float64 `json:"requestMaxMicroseconds"`
	SchedP99Millis    float64 `json:"schedLatencyP99Milliseconds"`
	BatchMilliseconds float64 `json:"batchMilliseconds"`
}

func measure() run {
	before := readSchedulerHistogram()
	var batchDone sync.WaitGroup
	var batchTime time.Duration
	if *variant != "idle" {
		batchDone.Add(1)
		go func() {
			defer batchDone.Done()
			start := time.Now()
			batch()
			batchTime = time.Since(start)
		}()
	}
	latencies := serveRequests()
	batchDone.Wait()
	after := readSchedulerHistogram()
	slices.Sort(latencies)
	return run{
		Requests:          requests,
		P50Microseconds:   float64(latencies[requests/2].Microseconds()),
		P99Microseconds:   float64(latencies[requests*99/100].Microseconds()),
		MaxMicroseconds:   float64(latencies[requests-1].Microseconds()),
		SchedP99Millis:    quantileMilliseconds(before, after, 0.99),
		BatchMilliseconds: math.Round(float64(batchTime.Microseconds())/10) / 100,
	}
}

func readSchedulerHistogram() *metrics.Float64Histogram {
	sample := []metrics.Sample{{Name: "/sched/latencies:seconds"}}
	metrics.Read(sample)
	return sample[0].Value.Float64Histogram()
}

// quantileMilliseconds works on the difference of two cumulative histograms and returns the upper bound of the bucket holding the quantile.
func quantileMilliseconds(before, after *metrics.Float64Histogram, quantile float64) float64 {
	counts := make([]uint64, len(after.Counts))
	var total uint64
	for index := range counts {
		counts[index] = after.Counts[index] - before.Counts[index]
		total += counts[index]
	}
	var seen uint64
	for index, count := range counts {
		seen += count
		if float64(seen) >= quantile*float64(total) {
			bound := after.Buckets[index+1]
			if math.IsInf(bound, 1) {
				bound = after.Buckets[index]
			}
			return math.Round(bound*1e7) / 1e4
		}
	}
	return 0
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	var runs []run
	for index := range 3 {
		last := index == 2
		var stop func()
		if last && *variant == "unbounded" {
			stop = startRecording(t)
		}
		runs = append(runs, measure())
		if stop != nil {
			stop()
		}
	}
	encoded, _ := json.MarshalIndent(map[string]any{"variant": *variant, "batchItems": items, "requestsPerRun": requests, "gomaxprocs": processors, "runs": runs}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "run-"+*variant+".json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// startRecording writes the CPU profile and an execution trace, then derives sched.pprof from the trace.
func startRecording(t *testing.T) func() {
	t.Helper()
	cpuFile, _ := os.Create(filepath.Join(*profilesDirectory, "cpu-unbounded.pprof"))
	traceName := filepath.Join(*profilesDirectory, "trace.out")
	traceFile, _ := os.Create(traceName)
	pprof.StartCPUProfile(cpuFile)
	if err := trace.Start(traceFile); err != nil {
		t.Fatal(err)
	}
	return func() {
		trace.Stop()
		pprof.StopCPUProfile()
		cpuFile.Close()
		traceFile.Close()
		output, err := exec.Command("go", "tool", "trace", "-pprof=sched", traceName).Output()
		if err != nil {
			t.Fatalf("go tool trace: %v", err)
		}
		os.WriteFile(filepath.Join(*profilesDirectory, "sched.pprof"), output, 0o644)
		if !*keepTrace {
			os.Remove(traceName)
		}
	}
}
