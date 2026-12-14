// Package inliningreport compares three versions of Clamp: the original, a version with a fmt.Sprintf panic and a version that moves the panic out.
// inline-report.txt (the three compiler reports in one file) and bench.txt are generated: run `go generate` in this folder (it runs gen/main.go).
// By hand: go build -gcflags=-m=2 ./problem/after 2>&1 | grep inline    and    go test -run='^$' -bench=. -benchmem .
// The inlining costs (14, 86, 79) are compiler output for Go 1.27.4 and can change with the compiler version; ns/op differs per machine.
package inliningreport

//go:generate go run ./gen
