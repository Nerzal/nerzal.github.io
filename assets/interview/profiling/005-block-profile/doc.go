// Package blockprofile holds a producer/consumer pipeline whose producers wait for one slow consumer.
// cpu.pprof, block.pprof, wall.json and the *-top.json files are generated: run `go generate` in this folder.
// Both profiles come from the same run. Wall-clock numbers depend on the machine; the exercise quotes shares and orders.
// Plain benchmarks: go test -run='^$' -bench=. -count=5
package blockprofile

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in cpu.pprof -out flame.json -root problem.process -levers problem.process -command "pprof.StartCPUProfile around problem.Run(1)"
//go:generate go run ../../cmd/pprof2flame -in block.pprof -out block-delay-top.json -sample delay -scale ms -levers "problem.Run.func2,sync.(*WaitGroup).Wait"
//go:generate go run ../../cmd/pprof2flame -in block.pprof -out block-contentions-top.json -sample contentions -scale count -levers "problem.Run.func2,sync.(*WaitGroup).Wait"
