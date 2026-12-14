// Package reportprofile holds the benchmarks whose profiles feed the exercise.
// cpu.pprof, mem.pprof, flame.json and the two *-top.json tables are generated: run `go generate` in this folder.
// `go test -cpuprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; delete it, it is not part of the exercise.
package reportprofile

//go:generate go test -run=^$ -bench=^BenchmarkProblem$ -benchtime=3s -cpuprofile=cpu.pprof -memprofile=mem.pprof .
//go:generate go run ../../cmd/pprof2flame -in cpu.pprof -out flame.json -root problem.FormatUserReport -levers regexp.MustCompile,runtime.concatstring2 -command "go test -run=^$ -bench=^BenchmarkProblem$ -benchtime=3s -cpuprofile=cpu.pprof -memprofile=mem.pprof"
//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out alloc-space-top.json -sample alloc_space -root problem.FormatUserReport -levers regexp.MustCompile
//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out alloc-objects-top.json -sample alloc_objects -root problem.FormatUserReport -levers regexp.MustCompile
// Needs Graphviz (dot) on PATH for the SVG.
//go:generate go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=40 -focus=FormatUserReport cpu.pprof
