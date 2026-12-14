// Package gcassist holds request handlers that allocate about 130 KiB each next to a 3,000,000-node live heap, to compare four ways to cut GC cost.
// For every variant (baseline, pooled, gogc400, memlimit) go generate writes cpu-<variant>.pprof and run-<variant>.json (three runs: wall time, request p50/p99, GC cycles, GC assist CPU, memory); the profile comes from the third run.
// Each variant runs in its own process because the heap state and GC settings are process-wide. GOMAXPROCS is fixed to 4.
// Latency percentiles are exact (all request durations are sorted). The CPU-class metrics are refreshed at the end of a GC cycle, so a variant without cycles reports 0.
// flame-baseline.json and the *-top.json tables are derived with pprof2flame.
package gcassist

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=baseline
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=pooled
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=gogc400
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=memlimit
//go:generate go run ../../cmd/pprof2flame -in cpu-baseline.pprof -out flame-baseline.json -root gcassist_test.serve -levers problem.HandleAllocating,runtime.mallocgc,runtime.gcAssistAlloc -command "pprof.StartCPUProfile around 16 workers x 3,000 problem.HandleAllocating, GOMAXPROCS 4"
//go:generate go run ../../cmd/pprof2flame -in cpu-pooled.pprof -out flame-pooled.json -root gcassist_test.serve -levers problem.HandlePooled
