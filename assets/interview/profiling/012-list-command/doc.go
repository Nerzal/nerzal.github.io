// Package listcommand profiles CountMentions and keeps the line-level view of go tool pprof -list.
// cpu.pprof and list.txt are generated: run `go generate` in this folder (it runs gen/main.go).
// `go test -cpuprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; gen deletes it.
// By hand: go tool pprof -list 'problem.CountMentions' cpu.pprof
// Absolute seconds differ per run; the line that dominates held in every run we made.
package listcommand

//go:generate go run ./gen
