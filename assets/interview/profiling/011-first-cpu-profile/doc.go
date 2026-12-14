// Package firstcpuprofile profiles Score on a word list.
// cpu.pprof and top.txt are generated: run `go generate` in this folder (it runs gen/main.go, which calls go test and go tool pprof).
// `go test -cpuprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
// Percentages differ a little from run to run; the order of the top functions held in every run we made.
package firstcpuprofile

//go:generate go run ./gen
