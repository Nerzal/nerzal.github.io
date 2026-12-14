// Package diffbase compares the heap profiles of one function before and after a fix.
// before.pprof, after.pprof, diff-space.txt and diff-objects.txt are generated: run `go generate` in this folder (it runs gen/main.go).
// before = default build, after = go test -tags fixed. -memprofilerate=1 makes the allocation counts exact and repeatable.
// By hand: go tool pprof -sample_index=alloc_space -top -diff_base=before.pprof after.pprof
// `go test -memprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
package diffbase

//go:generate go run ./gen
