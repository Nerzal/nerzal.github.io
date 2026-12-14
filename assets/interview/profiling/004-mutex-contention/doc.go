// Package mutexcontention holds a counter store behind one mutex, an RWMutex variant and a sharded variant.
// mutex.pprof, mutex-sharded.pprof, bench.json and the *-top.json tables are generated: run `go generate` in this folder.
// The ns/op numbers in bench.json depend on the machine and its core count (see "gomaxprocs" in the file); the order of the variants is what the exercise relies on.
// Plain benchmarks: go test -run='^$' -bench=. -count=5
package mutexcontention

//go:generate go test -trimpath -run=^TestGenerateMutexProfile$ -count=1 . -args -profiles=.
//go:generate go test -trimpath -run=^TestGenerateShardedMutexProfile$ -count=1 . -args -profiles=.
//go:generate go test -trimpath -run=^TestGenerateBenchmarks$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in mutex.pprof -out mutex-delay-top.json -sample delay -scale ms -levers "problem.(*Counters).Increment"
//go:generate go run ../../cmd/pprof2flame -in mutex.pprof -out mutex-contentions-top.json -sample contentions -scale count -levers "problem.(*Counters).Increment"
//go:generate go run ../../cmd/pprof2flame -in mutex-sharded.pprof -out mutex-sharded-delay-top.json -sample delay -scale ms -levers "problem.(*ShardedCounters).Increment"
