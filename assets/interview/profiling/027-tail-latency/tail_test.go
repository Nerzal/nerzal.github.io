package taillatency_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"sync"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/027-tail-latency/problem"
)

const (
	workers           = 3
	requestsPerWorker = 40_000
	processors        = 4
	lockStall         = 200 * time.Microsecond
)

var (
	profilesDirectory = flag.String("profiles", "", "write profiles and run-<variant>.json into this directory (used by go generate)")
	variant           = flag.String("variant", "baseline", "baseline, noheavy, nolock or neither")
)

func configFor(name string) problem.Config {
	config := problem.Config{HeavyEvery: 50, LockHold: 2 * time.Millisecond, LockGap: 5 * time.Millisecond}
	if name == "noheavy" || name == "neither" {
		config.HeavyEvery = 0
	}
	if name == "nolock" || name == "neither" {
		config.LockHold = 0
	}
	return config
}

func TestHandleReportsHeavyPath(t *testing.T) {
	service := problem.NewService(problem.Config{HeavyEvery: 2}, preciseNanoseconds)
	if !service.Handle(0).Heavy || service.Handle(1).Heavy {
		t.Fatal("every second request should be heavy")
	}
}

type sample struct {
	latency  time.Duration
	heavy    bool
	lockWait time.Duration
}

func worker(service *problem.Service, id int, out *[]sample, group *sync.WaitGroup) {
	defer group.Done()
	own := make([]sample, 0, requestsPerWorker)
	for request := range requestsPerWorker {
		start := preciseNanoseconds()
		result := service.Handle(id*requestsPerWorker + request)
		own = append(own, sample{time.Duration(preciseNanoseconds() - start), result.Heavy, time.Duration(result.LockWaitNano)})
	}
	*out = own
}

func serve(config problem.Config) []sample {
	service := problem.NewService(config, preciseNanoseconds)
	stop := make(chan struct{})
	var maintenance sync.WaitGroup
	maintenance.Add(1)
	go func() { defer maintenance.Done(); service.Maintain(stop) }()
	results := make([][]sample, workers)
	var group sync.WaitGroup
	for id := range workers {
		group.Add(1)
		go worker(service, id, &results[id], &group)
	}
	group.Wait()
	close(stop)
	maintenance.Wait()
	return slices.Concat(results...)
}

type decomposition struct {
	Requests  int `json:"requests"`
	HeavyOnly int `json:"heavyPathOnly"`
	LockOnly  int `json:"lockStallOnly"`
	Both      int `json:"both"`
	Neither   int `json:"neither"`
}

type run struct {
	MeanMicroseconds float64       `json:"meanMicroseconds"`
	P50              float64       `json:"p50Microseconds"`
	P90              float64       `json:"p90Microseconds"`
	P99              float64       `json:"p99Microseconds"`
	P999             float64       `json:"p999Microseconds"`
	Max              float64       `json:"maxMicroseconds"`
	AtOrAboveP99     decomposition `json:"requestsAtOrAboveP99"`
	AtOrAboveP999    decomposition `json:"requestsAtOrAboveP999"`
}

func microseconds(value time.Duration) float64 {
	return math.Round(float64(value.Nanoseconds())/10) / 100
}

func analyse(samples []sample) run {
	sorted := slices.Clone(samples)
	slices.SortFunc(sorted, func(a, b sample) int { return int(a.latency - b.latency) })
	at := func(quantile float64) time.Duration { return sorted[int(float64(len(sorted)-1)*quantile)].latency }
	var total time.Duration
	for _, current := range sorted {
		total += current.latency
	}
	return run{
		MeanMicroseconds: microseconds(total / time.Duration(len(sorted))),
		P50:              microseconds(at(0.50)), P90: microseconds(at(0.90)), P99: microseconds(at(0.99)), P999: microseconds(at(0.999)), Max: microseconds(at(1)),
		AtOrAboveP99:  decompose(sorted, at(0.99)),
		AtOrAboveP999: decompose(sorted, at(0.999)),
	}
}

func decompose(sorted []sample, threshold time.Duration) decomposition {
	var result decomposition
	for _, current := range sorted {
		if current.latency < threshold {
			continue
		}
		result.Requests++
		stalled := current.lockWait >= lockStall
		switch {
		case current.heavy && stalled:
			result.Both++
		case current.heavy:
			result.HeavyOnly++
		case stalled:
			result.LockOnly++
		default:
			result.Neither++
		}
	}
	return result
}

// histogram counts requests in power-of-two microsecond buckets: bucket "<= 16" holds latencies in (8, 16].
func histogram(samples []sample) map[string]int {
	counts := map[string]int{}
	for _, current := range samples {
		bound := 1
		for float64(bound) < float64(current.latency.Nanoseconds())/1000 {
			bound *= 2
		}
		counts[bucketName(bound)]++
	}
	return counts
}

func bucketName(bound int) string { return fmt.Sprintf("le_%06d", bound) }

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	config := configFor(*variant)
	var runs []run
	for index := range 3 {
		last := index == 2 && *variant == "baseline"
		var cpuFile *os.File
		if last {
			runtime.SetMutexProfileFraction(1)
			cpuFile, _ = os.Create(filepath.Join(*profilesDirectory, "cpu-baseline.pprof"))
			pprof.StartCPUProfile(cpuFile)
		}
		samples := serve(config)
		runs = append(runs, analyse(samples))
		if last {
			pprof.StopCPUProfile()
			cpuFile.Close()
			runtime.SetMutexProfileFraction(0)
			file, _ := os.Create(filepath.Join(*profilesDirectory, "mutex-baseline.pprof"))
			pprof.Lookup("mutex").WriteTo(file, 0)
			file.Close()
			encoded, _ := json.MarshalIndent(histogram(samples), "", "  ")
			os.WriteFile(filepath.Join(*profilesDirectory, "histogram-baseline.json"), append(encoded, '\n'), 0o644)
		}
	}
	encoded, _ := json.MarshalIndent(map[string]any{"variant": *variant, "workers": workers, "requestsPerWorker": requestsPerWorker, "gomaxprocs": processors, "runs": runs}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "run-"+*variant+".json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
