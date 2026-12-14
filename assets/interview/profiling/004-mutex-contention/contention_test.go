package mutexcontention_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"testing"

	"nerzal.github.io/interview/profiling/004-mutex-contention/problem"
)

type counterStore interface {
	Increment(key string)
	Get(key string) int
}

var profilesDirectory = flag.String("profiles", "", "write profiles and bench.json into this directory (used by go generate)")

var keys = func() []string {
	names := make([]string, 1024)
	for index := range names {
		names[index] = fmt.Sprintf("key-%d", index)
	}
	return names
}()

// hammer runs a fixed number of goroutines so the result does not depend on GOMAXPROCS.
func hammer(store counterStore, goroutines, operations, readEvery int) {
	var group sync.WaitGroup
	for worker := range goroutines {
		group.Add(1)
		go func() {
			defer group.Done()
			random := rand.New(rand.NewPCG(uint64(worker), 1))
			for operation := range operations {
				key := keys[random.IntN(len(keys))]
				if readEvery > 0 && operation%readEvery == 0 {
					store.Get(key)
				} else {
					store.Increment(key)
				}
			}
		}()
	}
	group.Wait()
}

func TestVariantsCountTheSame(t *testing.T) {
	for name, store := range map[string]counterStore{"mutex": problem.NewCounters(), "rwmutex": problem.NewReadWriteCounters(), "sharded": problem.NewShardedCounters()} {
		hammer(store, 8, 1000, 0)
		total := 0
		for _, key := range keys {
			total += store.Get(key)
		}
		if total != 8000 {
			t.Errorf("%s: got %d increments, want 8000", name, total)
		}
	}
}

func benchmarkVariant(newStore func() counterStore, readEvery int) func(*testing.B) {
	return func(b *testing.B) {
		store := newStore()
		var seed atomic.Uint64
		b.RunParallel(func(pb *testing.PB) {
			random := rand.New(rand.NewPCG(seed.Add(1), 1))
			operation := 0
			for pb.Next() {
				key := keys[random.IntN(len(keys))]
				if readEvery > 0 && operation%readEvery == 0 {
					store.Get(key)
				} else {
					store.Increment(key)
				}
				operation++
			}
		})
	}
}

var variants = []struct {
	name     string
	newStore func() counterStore
}{
	{"mutex", func() counterStore { return problem.NewCounters() }},
	{"rwmutex", func() counterStore { return problem.NewReadWriteCounters() }},
	{"sharded", func() counterStore { return problem.NewShardedCounters() }},
}

func BenchmarkWriteOnly(b *testing.B) {
	for _, variant := range variants {
		b.Run(variant.name, benchmarkVariant(variant.newStore, 0))
	}
}

func BenchmarkReadMostly(b *testing.B) {
	for _, variant := range variants {
		b.Run(variant.name, benchmarkVariant(variant.newStore, 10))
	}
}

// The generate tests run in separate processes: the mutex profile is cumulative for the whole process.
func TestGenerateMutexProfile(t *testing.T) {
	skipUnlessGenerating(t)
	writeMutexProfile(t, "mutex.pprof", problem.NewCounters())
}

func TestGenerateShardedMutexProfile(t *testing.T) {
	skipUnlessGenerating(t)
	writeMutexProfile(t, "mutex-sharded.pprof", problem.NewShardedCounters())
}

func TestGenerateBenchmarks(t *testing.T) {
	skipUnlessGenerating(t)
	writeBenchmarks(t)
}

func skipUnlessGenerating(t *testing.T) {
	t.Helper()
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
}

// writeMutexProfile records every contention event (fraction 1); production would use a sampling fraction such as 100.
func writeMutexProfile(t *testing.T, name string, store counterStore) {
	t.Helper()
	runtime.SetMutexProfileFraction(1)
	defer runtime.SetMutexProfileFraction(0)
	hammer(store, 16, 200_000, 0)
	file, err := os.Create(filepath.Join(*profilesDirectory, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := pprof.Lookup("mutex").WriteTo(file, 0); err != nil {
		t.Fatal(err)
	}
}

// writeBenchmarks runs each benchmark three times and stores ns/op, so the exercise quotes a range, not a single run.
func writeBenchmarks(t *testing.T) {
	t.Helper()
	results := map[string][]int64{}
	for _, scenario := range []struct {
		name      string
		readEvery int
	}{{"write-only", 0}, {"read-mostly", 10}} {
		for _, variant := range variants {
			for range 3 {
				result := testing.Benchmark(benchmarkVariant(variant.newStore, scenario.readEvery))
				results[scenario.name+"/"+variant.name] = append(results[scenario.name+"/"+variant.name], result.NsPerOp())
			}
		}
	}
	results["gomaxprocs"] = []int64{int64(runtime.GOMAXPROCS(0))}
	encoded, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "bench.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
