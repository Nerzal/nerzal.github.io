// Package benchstat holds three benchmarks with an old and a new version each, to practise reading benchstat.
// bench.txt (10 samples per benchmark), benchstat.txt, bench-count3.txt (the first 3 samples) and benchstat-count3.txt are generated: run `go generate` in this folder.
// Generating needs network access once, because benchstat is fetched with `go run golang.org/x/perf/cmd/benchstat@<pinned version>`.
// By hand: go test -run='^$' -bench=. -benchmem -count=10 . > bench.txt, then go run golang.org/x/perf/cmd/benchstat@latest -col /version bench.txt
// Absolute numbers depend on the machine. Which rows are significant is what the exercise relies on.
package benchstat

//go:generate go test -run=^TestGenerate$ -count=1 . -args -generate
