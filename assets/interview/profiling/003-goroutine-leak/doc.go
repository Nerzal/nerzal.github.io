// Package goroutineleak holds a lookup that leaks one goroutine per timeout, and a fixed variant.
// goroutine.pprof, goroutines-debug1.txt, goroutines-debug2.txt, counts.json and the top table are generated: run `go generate` in this folder.
// -trimpath keeps machine-specific paths out of the text files; debug=2 output still contains goroutine ids and addresses that change on every run.
package goroutineleak

//go:generate go test -trimpath -run=. -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in goroutine.pprof -out goroutine-top.json -sample goroutine -scale count
