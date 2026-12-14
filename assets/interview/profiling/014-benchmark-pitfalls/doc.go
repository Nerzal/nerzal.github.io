// Package benchmarkpitfalls measures the same functions with correct and with misleading benchmark code.
// bench.txt (default benchtime) and bench-1x.txt (-benchtime=1x) are generated: run `go generate` in this folder.
// By hand: go test -run='^$' -bench=. -benchmem -count=1 .   and the same with -benchtime=1x.
// ns/op differs per machine; the unused-result version being about 100 times faster than the b.Loop version held in every run.
package benchmarkpitfalls

//go:generate go run ./gen
