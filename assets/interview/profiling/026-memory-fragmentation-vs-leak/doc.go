// Package retention allocates a 100 MiB working set, then a 600 MiB burst of 1 MiB buffers, and compares what the runtime's metrics, the heap profile and the operating system report afterwards.
// Scenarios: retained (the burst is dropped), leak (the burst stays reachable through a global) and limited (dropped, then debug.SetMemoryLimit(300 MiB)).
// run-<scenario>-<n>.json holds the snapshots of three independent runs; heap-<scenario>.pprof is the heap profile taken after the burst was dropped and a GC ran (from the last run).
// "residentMiB" is the working set on Windows and the resident set size (/proc/self/statm) on Linux; the runtime metrics are described at https://pkg.go.dev/runtime/metrics.
// The released/resident numbers depend on how the operating system accounts for decommitted pages; the order of the phases is what the exercise relies on.
package retention

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=retained -run=1
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=retained -run=2
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=retained -run=3
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=leak -run=1
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=leak -run=2
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=leak -run=3
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=limited -run=1
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=limited -run=2
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -scenario=limited -run=3
//go:generate go run ../../cmd/pprof2flame -in heap-retained.pprof -out inuse-retained-top.json -sample inuse_space -scale mb -levers problem.NewBuffers
//go:generate go run ../../cmd/pprof2flame -in heap-leak.pprof -out inuse-leak-top.json -sample inuse_space -scale mb -levers problem.NewBuffers
