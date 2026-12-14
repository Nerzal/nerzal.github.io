// Package memprofilerate records the same allocations with the default sampling rate and with every allocation.
// mem-default.pprof, mem-rate1.pprof and the four *.txt tables are generated: run `go generate` in this folder (it runs gen/main.go).
// `go test -memprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
// By hand: go test -run=TestWorkload -memprofile=mem-default.pprof .   and   ... -memprofilerate=1 -memprofile=mem-rate1.pprof .
// With the default rate (runtime.MemProfileRate = 512 KiB) the sampled numbers move a little per run and Tiny usually does not appear.
package memprofilerate

//go:generate go run ./gen
