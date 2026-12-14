// Package pgo holds a hot loop with an interface call and an oversized helper, to measure what profile-guided optimisation does.
// default.pgo (a CPU profile of BenchmarkTotal and BenchmarkTotalArea built without PGO), bench-nopgo-<n>.txt, bench-pgo-<n>.txt and benchstat-<n>.txt (n = 1..3, three independent repetitions),
// inlining-nopgo.txt and inlining-pgo.txt are generated: run `go generate` in this folder (needs network once for benchstat).
// Each bench-*-<n>.txt alternates five rounds of old and new so that thermal drift affects both equally.
// By hand: go test -run='^$' -bench=. -benchmem -count=10 -pgo=off .   and the same with -pgo=default.pgo,
// then go run golang.org/x/perf/cmd/benchstat@latest bench-nopgo-1.txt bench-pgo-1.txt
// The compiler decisions: go build -pgo=default.pgo -gcflags=-m=1 ./problem
// Go uses default.pgo automatically only for a main package (go build -pgo=auto); tests need the explicit -pgo=default.pgo.
package pgo

//go:generate go test -run=^TestGenerate$ -count=1 . -args -generate
