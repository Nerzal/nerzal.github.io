// Package gctrace holds a small service simulation that is run with GODEBUG=gctrace=1.
// gctrace-alloc.txt, gctrace-gogc200.txt and gctrace-reuse.txt are generated: run `go generate` in this folder (it runs gen/main.go).
// By hand (bash): go build -o workload ./run && GODEBUG=gctrace=1 ./workload -mode=alloc 2> gctrace-alloc.txt
// PowerShell: go build -o workload.exe ./run; $env:GODEBUG="gctrace=1"; .\workload.exe -mode=alloc 2> gctrace-alloc.txt
// Pause times and the exact number of cycles move a little between runs; the heap sizes and the ratio of cycles between the three files held in every run.
package gctrace

//go:generate go run ./gen
