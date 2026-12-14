package lockconvoy_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/023-lock-convoy/problem"
)

const (
	goroutines = 16
	operations = 20_000
	processors = 8
)

var (
	profilesDirectory = flag.String("profiles", "", "write profiles and run-<variant>.json into this directory (used by go generate)")
	variant           = flag.String("variant", "locked", "locked, outside or sharded")
)

type putter interface {
	put(key string, payload []byte)
	get(key string) [32]byte
}

type lockedStore struct{ *problem.Store }

func (s lockedStore) put(key string, payload []byte) { s.PutLocked(key, payload) }
func (s lockedStore) get(key string) [32]byte        { return s.Get(key) }

type outsideStore struct{ *problem.Store }

func (s outsideStore) put(key string, payload []byte) { s.PutOutside(key, payload) }
func (s outsideStore) get(key string) [32]byte        { return s.Get(key) }

type shardedStore struct{ *problem.ShardedStore }

func (s shardedStore) put(key string, payload []byte) { s.PutLocked(key, payload) }
func (s shardedStore) get(key string) [32]byte        { return s.Get(key) }

func newStore(name string) putter {
	switch name {
	case "outside":
		return outsideStore{problem.NewStore()}
	case "sharded":
		return shardedStore{problem.NewShardedStore()}
	}
	return lockedStore{problem.NewStore()}
}

var keys = func() []string {
	names := make([]string, 256)
	for index := range names {
		names[index] = fmt.Sprintf("key-%d", index)
	}
	return names
}()

func worker(store putter, id int, hot bool, group *sync.WaitGroup) {
	defer group.Done()
	payload := make([]byte, 4096)
	for operation := range operations {
		payload[0] = byte(operation)
		index := (id*31 + operation) % len(keys)
		if hot {
			index = 0
		}
		store.put(keys[index], payload)
	}
}

func hammer(store putter, hot bool) {
	var group sync.WaitGroup
	for id := range goroutines {
		group.Add(1)
		go worker(store, id, hot, &group)
	}
	group.Wait()
}

func TestVariantsAgree(t *testing.T) {
	payload := make([]byte, 4096)
	results := map[[32]byte]bool{}
	for _, name := range []string{"locked", "outside", "sharded"} {
		store := newStore(name)
		store.put("a", payload)
		results[store.get("a")] = true
	}
	if len(results) != 1 {
		t.Fatal("variants store different checksums")
	}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	runtime.GOMAXPROCS(processors)
	uniform := measure(*variant, false, true)
	hot := measure(*variant, true, false)
	encoded, _ := json.MarshalIndent(map[string]any{"variant": *variant, "goroutines": goroutines, "operationsEach": operations, "gomaxprocs": processors, "uniformKeysWallMilliseconds": uniform, "singleHotKeyWallMilliseconds": hot}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "run-"+*variant+".json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// measure runs three times; the third run writes the profiles when asked to.
func measure(name string, hot, profiles bool) []float64 {
	var wall []float64
	for run := range 3 {
		store := newStore(name)
		profiling := profiles && run == 2
		if profiling {
			runtime.SetMutexProfileFraction(1)
			file, _ := os.Create(filepath.Join(*profilesDirectory, "cpu-"+name+".pprof"))
			defer file.Close()
			pprof.StartCPUProfile(file)
		}
		start := time.Now()
		hammer(store, hot)
		wall = append(wall, round(float64(time.Since(start).Microseconds())/1000))
		if profiling {
			pprof.StopCPUProfile()
			runtime.SetMutexProfileFraction(0)
			file, _ := os.Create(filepath.Join(*profilesDirectory, "mutex-"+name+".pprof"))
			pprof.Lookup("mutex").WriteTo(file, 0)
			file.Close()
		}
	}
	return wall
}

func round(value float64) float64 { return math.Round(value*100) / 100 }
