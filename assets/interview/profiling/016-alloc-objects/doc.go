// Package allocobjects profiles two allocators once by bytes (alloc_space) and once by object count (alloc_objects).
// mem.pprof, space.txt, objects.txt and bench.txt are generated: run `go generate` in this folder (it runs gen/main.go).
// `go test -memprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
// -memprofilerate=1 records every allocation, so the profile counts are exact. bench.txt: ns/op varies per machine, allocs/op and B/op are stable, gc/op moves by a few cycles.
package allocobjects

//go:generate go run ./gen
