package investigation_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"slices"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/030-end-to-end-investigation/problem"
)

var profilesDirectory = flag.String("profiles", "", "write profiles and json into this directory (used by go generate)")

var orders = problem.NewOrders(30, 200, 10) // 60,000 orders, 6,000 customers

var variants = []struct {
	name string
	run  func([]problem.Order, int) []problem.Ranked
}{
	{"shipped", problem.TopCustomers},
	{"sort-entries", problem.TopCustomersSortEntries},
	{"struct-key", problem.TopCustomersStructKey},
	{"both", problem.TopCustomersBothFixes},
}

func TestVariantsAgree(t *testing.T) {
	want := problem.TopCustomers(orders, 10)
	for _, variant := range variants[1:] {
		if got := variant.run(orders, 10); !reflect.DeepEqual(got, want) {
			t.Errorf("%s returns a different ranking", variant.name)
		}
	}
}

func BenchmarkTopCustomers(b *testing.B) {
	for _, variant := range variants {
		b.Run(variant.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				variant.run(orders, 10)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(4)
	samples := []metrics.Sample{{Name: "/gc/cycles/total:gc-cycles"}, {Name: "/gc/heap/allocs:bytes"}, {Name: "/cpu/classes/gc/total:cpu-seconds"}, {Name: "/cpu/classes/total:cpu-seconds"}}
	metrics.Read(samples)
	cyclesBefore, bytesBefore, gcBefore, totalBefore := samples[0].Value.Uint64(), samples[1].Value.Uint64(), samples[2].Value.Float64(), samples[3].Value.Float64()

	cpuFile, _ := os.Create(filepath.Join(*profilesDirectory, "cpu.pprof"))
	pprof.StartCPUProfile(cpuFile)
	start, calls := time.Now(), 0
	for time.Since(start) < 2*time.Second {
		problem.TopCustomers(orders, 10)
		calls++
	}
	wall := time.Since(start)
	pprof.StopCPUProfile()
	cpuFile.Close()
	runtime.GC()
	allocsFile, _ := os.Create(filepath.Join(*profilesDirectory, "allocs.pprof"))
	pprof.Lookup("allocs").WriteTo(allocsFile, 0)
	allocsFile.Close()

	metrics.Read(samples)
	symptoms := map[string]any{
		"orders": len(orders), "customers": 6000, "calls": calls, "wallMilliseconds": wall.Milliseconds(),
		"millisecondsPerCall":      float64(wall.Microseconds()) / float64(calls) / 1000,
		"gcCyclesPerSecond":        float64(samples[0].Value.Uint64()-cyclesBefore) / wall.Seconds(),
		"allocatedMiBPerCall":      float64(samples[1].Value.Uint64()-bytesBefore) / float64(calls) / (1 << 20),
		"gcCPUPercent":             (samples[2].Value.Float64() - gcBefore) / (samples[3].Value.Float64() - totalBefore) * 100,
		"goroutinesRunningRequest": 1, "mutexProfileFraction": 0,
	}
	writeJSON(t, "symptoms.json", symptoms)

	type result struct {
		NsPerOp              []int64 `json:"nsPerOp"`
		MedianNsPerOp        float64 `json:"medianNsPerOp"`
		BytesPerOp           int64   `json:"bytesPerOp"`
		AllocsPerOp          int64   `json:"allocsPerOp"`
		PValueAgainstShipped float64 `json:"mannWhitneyTwoSidedPAgainstShipped"`
	}
	var shipped []float64
	bench := map[string]any{"gomaxprocs": 4, "runsPerVariant": 10}
	for _, variant := range variants {
		var current result
		for range 10 {
			measured := testing.Benchmark(func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					variant.run(orders, 10)
				}
			})
			current.NsPerOp = append(current.NsPerOp, measured.NsPerOp())
			current.BytesPerOp, current.AllocsPerOp = measured.AllocedBytesPerOp(), measured.AllocsPerOp()
		}
		current.MedianNsPerOp = median(current.NsPerOp)
		values := make([]float64, len(current.NsPerOp))
		for index, value := range current.NsPerOp {
			values[index] = float64(value)
		}
		if variant.name == "shipped" {
			shipped = values
		} else {
			current.PValueAgainstShipped = math.Round(mannWhitneyP(shipped, values)*100000) / 100000
		}
		bench[variant.name] = current
	}
	writeJSON(t, "bench.json", bench)
}

func writeJSON(t *testing.T, name string, value any) {
	t.Helper()
	encoded, _ := json.MarshalIndent(value, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, name), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func median(values []int64) float64 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return float64(sorted[middle])
	}
	return float64(sorted[middle-1]+sorted[middle]) / 2
}

// mannWhitneyP is the exact two-sided p-value of the rank-sum test, found by enumerating every split of the pooled ranks.
func mannWhitneyP(first, second []float64) float64 {
	pooled := append(slices.Clone(first), second...)
	ranks := make([]float64, len(pooled))
	for index, value := range pooled {
		for _, other := range pooled {
			switch {
			case other < value:
				ranks[index]++
			case other == value:
				ranks[index] += 0.5
			}
		}
		ranks[index] += 0.5
	}
	var observed float64
	for _, rank := range ranks[:len(first)] {
		observed += rank
	}
	expected := float64(len(first)) * (float64(len(pooled)) + 1) / 2
	var extreme, total int
	var walk func(start int, chosen int, sum float64)
	walk = func(start, chosen int, sum float64) {
		if chosen == len(first) {
			total++
			if math.Abs(sum-expected) >= math.Abs(observed-expected)-1e-9 {
				extreme++
			}
			return
		}
		for index := start; index < len(pooled); index++ {
			walk(index+1, chosen+1, sum+ranks[index])
		}
	}
	walk(0, 0, 0)
	return float64(extreme) / float64(total)
}
