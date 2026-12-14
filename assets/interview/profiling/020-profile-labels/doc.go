// Package profilelabels records a CPU profile of a multi-tenant workload whose samples carry pprof labels.
// cpu.pprof, tags.txt, top.txt and the four tagfocus-*.txt tables are generated: run `go generate` in this folder (it runs gen/main.go).
// `go test -cpuprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
// Per round the work is: acme 6 units (search 4, report 2), globex 3 (2, 1), initech 1 (search 1, applied through HandleUnlabelled).
// The shares in the tables follow from these weights within a few percentage points in every run we made; seconds depend on the machine.
package profilelabels

//go:generate go run ./gen
