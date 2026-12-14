package executiontrace_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"runtime/trace"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/006-execution-trace/problem"
)

const (
	requests   = 2000
	processors = 4
)

var (
	outputDirectory = flag.String("profiles", "", "write trace-derived profiles and metrics into this directory (used by go generate)")
	variant         = flag.String("variant", "unbounded", "unbounded or bounded")
	runLabel        = flag.String("run", "1", "label of this run; the metrics of several runs are kept side by side")
)

func TestServeFinishes(t *testing.T) {
	problem.Serve(100)
	problem.ServeBounded(100)
}

func BenchmarkServe(b *testing.B) {
	for b.Loop() {
		problem.Serve(requests)
	}
}

func BenchmarkServeBounded(b *testing.B) {
	for b.Loop() {
		problem.ServeBounded(requests)
	}
}

// TestGenerate runs with GOMAXPROCS=4 so that 2,000 runnable goroutines queue up on every machine.
func TestGenerate(t *testing.T) {
	if *outputDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	serve := problem.Serve
	if *variant == "bounded" {
		serve = problem.ServeBounded
	} else {
		startTrace(t)
	}
	start := time.Now()
	serve(requests)
	wall := time.Since(start)
	if *variant != "bounded" {
		trace.Stop()
		deriveProfiles(t)
	}
	writeMetrics(t, wall)
}

func startTrace(t *testing.T) {
	t.Helper()
	file, err := os.Create(filepath.Join(*outputDirectory, "trace.out"))
	if err != nil {
		t.Fatal(err)
	}
	traceFile = file
	if err := trace.Start(file); err != nil {
		t.Fatal(err)
	}
}

var traceFile *os.File

// deriveProfiles asks go tool trace for the pprof views that need no browser.
func deriveProfiles(t *testing.T) {
	t.Helper()
	traceFile.Close()
	for _, kind := range []string{"sched", "sync", "syscall"} {
		output, err := exec.Command("go", "tool", "trace", "-pprof="+kind, traceFile.Name()).Output()
		if err != nil {
			t.Fatalf("go tool trace -pprof=%s: %v", kind, err)
		}
		if err := os.WriteFile(filepath.Join(*outputDirectory, kind+".pprof"), output, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

type summary struct {
	Variant                string  `json:"variant"`
	Requests               int     `json:"requests"`
	GOMAXPROCS             int     `json:"gomaxprocs"`
	WallMilliseconds       float64 `json:"wallMilliseconds"`
	GCCycles               uint64  `json:"gcCycles"`
	GCCPUPercent           float64 `json:"gcCPUPercent"`
	SchedLatencyP50Millis  float64 `json:"schedLatencyP50Milliseconds"`
	SchedLatencyP99Millis  float64 `json:"schedLatencyP99Milliseconds"`
	GCPauseP99Milliseconds float64 `json:"gcPauseP99Milliseconds"`
}

// gcCPUPercent is 0 when no GC cycle has finished: the runtime refreshes the cpu/classes metrics at the end of a cycle.
func gcCPUPercent(gcSeconds, totalSeconds float64) float64 {
	if totalSeconds == 0 {
		return 0
	}
	return roundTo(gcSeconds/totalSeconds*100, 2)
}

func roundTo(value float64, decimals int) float64 {
	scale := math.Pow(10, float64(decimals))
	return math.Round(value*scale) / scale
}

func writeMetrics(t *testing.T, wall time.Duration) {
	t.Helper()
	samples := []metrics.Sample{
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/cpu/classes/total:cpu-seconds"},
		{Name: "/sched/latencies:seconds"},
		{Name: "/sched/pauses/total/gc:seconds"},
	}
	metrics.Read(samples)
	result := summary{
		Variant: *variant, Requests: requests, GOMAXPROCS: processors,
		WallMilliseconds:       roundTo(float64(wall.Microseconds())/1000, 1),
		GCCycles:               samples[0].Value.Uint64(),
		GCCPUPercent:           gcCPUPercent(samples[1].Value.Float64(), samples[2].Value.Float64()),
		SchedLatencyP50Millis:  quantileMilliseconds(samples[3].Value.Float64Histogram(), 0.50),
		SchedLatencyP99Millis:  quantileMilliseconds(samples[3].Value.Float64Histogram(), 0.99),
		GCPauseP99Milliseconds: quantileMilliseconds(samples[4].Value.Float64Histogram(), 0.99),
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*outputDirectory, "metrics-"+*variant+"-"+*runLabel+".json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// quantileMilliseconds returns the upper bound of the bucket in which the quantile falls; histograms only know buckets.
func quantileMilliseconds(histogram *metrics.Float64Histogram, quantile float64) float64 {
	var total uint64
	for _, count := range histogram.Counts {
		total += count
	}
	var seen uint64
	for index, count := range histogram.Counts {
		seen += count
		if float64(seen) >= quantile*float64(total) {
			bound := histogram.Buckets[index+1]
			if math.IsInf(bound, 1) {
				bound = histogram.Buckets[index]
			}
			return roundTo(bound*1000, 4)
		}
	}
	return 0
}
