// Package benchmemreading holds three join functions whose go test -benchmem output feeds the exercise.
// bench.txt is generated: run `go generate` in this folder (it runs gen/main.go).
// By hand: go test -run='^$' -bench=. -benchmem -count=1 .
// ns/op differs per machine and run; the order of B/op and allocs/op between the three functions is exact and held in every run.
package benchmemreading

//go:generate go run ./gen
