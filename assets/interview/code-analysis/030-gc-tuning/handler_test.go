package gctuning_test

import (
	"runtime"
	"runtime/metrics"
	"sync"
	"testing"
	"time"

	"nerzal.github.io/interview/code-analysis/030-gc-tuning/problem"
	"nerzal.github.io/interview/code-analysis/030-gc-tuning/solution_alloc"
	"nerzal.github.io/interview/code-analysis/030-gc-tuning/solution_gogc"
	"nerzal.github.io/interview/code-analysis/030-gc-tuning/solution_gogcoff"
	"nerzal.github.io/interview/code-analysis/030-gc-tuning/solution_memlimit"
)

type node struct {
	next  *node
	value [7]int64
}

const liveNodes = 2_000_000 // about 128 MB of pointer-containing data the collector must scan

var liveSet = sync.OnceValue(func() []*node {
	nodes := make([]*node, liveNodes)
	for index := range nodes {
		nodes[index] = &node{value: [7]int64{int64(index)}}
		if index > 0 {
			nodes[index].next = nodes[index-1]
		}
	}
	return nodes
})

func TestHandlersAgree(t *testing.T) {
	for _, id := range []int{0, 7, 99, 123456789, 2147483000} {
		if problem.Handle(id) != solution_alloc.Handle(id) {
			t.Fatalf("id %d: lengths differ", id)
		}
	}
}

func numGC() uint32 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.NumGC
}

func allocateGarbage(megabytes int) {
	for range megabytes {
		sink = make([]byte, 1<<20)
	}
}

var sink []byte

// GOGC=off never collects, however much garbage is produced, so the heap only grows.
func TestGCOffNeverCollects(t *testing.T) {
	defer solution_gogcoff.Configure()()
	var start, end runtime.MemStats
	runtime.ReadMemStats(&start)
	allocateGarbage(512)
	runtime.ReadMemStats(&end)
	t.Logf("GOGC=off: %d collections, heap objects grew by %d MB", end.NumGC-start.NumGC, (end.HeapAlloc-start.HeapAlloc)>>20)
	if end.NumGC != start.NumGC {
		t.Fatalf("%d collections ran with GOGC=off", end.NumGC-start.NumGC)
	}
	if end.HeapAlloc-start.HeapAlloc < 400<<20 {
		t.Fatal("expected the garbage to stay on the heap")
	}
}

// A soft memory limit brings the collector back once the heap nears the limit.
func TestMemoryLimitCollects(t *testing.T) {
	liveSet()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	defer solution_memlimit.Configure(int64(stats.HeapAlloc) + 64<<20)()
	before := numGC()
	allocateGarbage(512)
	if numGC() == before {
		t.Fatal("no collection ran although the heap passed the limit")
	}
	runtime.KeepAlive(liveSet())
}

// peakHeap samples the live and garbage heap objects until stop is closed and reports the maximum.
func peakHeap(stop <-chan struct{}) <-chan float64 {
	result := make(chan float64, 1)
	go func() {
		sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		var peak uint64
		for {
			select {
			case <-stop:
				result <- float64(peak) / (1 << 20)
				return
			case <-ticker.C:
				metrics.Read(sample)
				peak = max(peak, sample[0].Value.Uint64())
			}
		}
	}()
	return result
}

func run(b *testing.B, handle func(int) int) {
	live := liveSet()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	stop := make(chan struct{})
	peak := peakHeap(stop)
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		id := 0
		for pb.Next() {
			handle(id)
			id++
		}
	})
	b.StopTimer()
	close(stop)
	runtime.ReadMemStats(&after)
	b.ReportMetric(float64(after.NumGC-before.NumGC)*1e6/float64(b.N), "gc/Mreq")
	b.ReportMetric(<-peak, "peakheap-MB")
	runtime.KeepAlive(live)
}

func BenchmarkHandle(b *testing.B) {
	b.Run("problem", func(b *testing.B) { run(b, problem.Handle) })
	b.Run("solution_alloc", func(b *testing.B) { run(b, solution_alloc.Handle) })
	b.Run("solution_gogc", func(b *testing.B) {
		defer solution_gogc.Configure()()
		run(b, problem.Handle)
	})
	b.Run("solution_memlimit", func(b *testing.B) {
		liveSet()
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		defer solution_memlimit.Configure(int64(stats.HeapAlloc) * 4)()
		run(b, problem.Handle)
	})
}
