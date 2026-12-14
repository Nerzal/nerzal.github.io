// Package escapeanalysis holds functions whose values escape to the heap, next to a fixed variant of each.
// escape-analysis.txt (go build -gcflags=-m=1), escape-analysis-reasons.txt (-m=2) and bench.json are generated: run `go generate` in this folder.
// By hand: go build -gcflags=-m=1 ./problem   and   go test -run='^$' -bench=. -benchmem
// Numbers of bytes and allocations per operation are exact; ns/op depends on the machine, so bench.json keeps three runs.
package escapeanalysis

//go:generate go test -run=^TestGenerate$ -count=1 . -args -generate
